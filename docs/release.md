# Release and install Alert Board

## Before merging

The owner confirms the OpenBao rollout followed by the GitHub rollout in infrastructure and a clean second plan for each. Obtain the public armor and fingerprint independently from the owner. Both are pending confirmation. Compare the full primary fingerprint with `gpg --show-keys --with-fingerprint public.asc`. Keep that verified file and export the trusted value as `ALERTBOARD_GPG_FINGERPRINT`. Stop if either is missing or they differ.

The GitHub organization supplies the variable `GH_APP_RELEASE_CLIENT_ID` and secret `GH_APP_RELEASE_PRIVATE_KEY`. The main-only GitHub environment `release` receives the variable `ALERTBOARD_GPG_FINGERPRINT` and secrets `ALERTBOARD_GPG_PRIVATE_KEY` and `ALERTBOARD_GPG_PASSPHRASE` from infrastructure's OpenBao entry `alertboard_release_gpg`. Only the signing step receives those two secrets.

On main, release-me opens the release PR. The owner checks that it proposes exactly 0.1.0 and approves publication by merging it. The workflow tags the merge, builds a draft, signs its checksums and downloads all eight assets for verification before publishing. Rerun failed jobs in that main run after correcting a transient failure. The assets job can replace partial draft uploads. A verification failure leaves the draft unpublished. Investigate unexpected files or signatures before retrying. Never retag or replace published assets.

For rotation, pause release merges, have the owner rotate the OpenBao entry and apply GitHub settings in that order. Verify the replacement fingerprint independently and register the new public key before resuming. Keep prior public keys for historical verification. On suspected compromise stop releases, revoke the key, notify users and the registry, review affected versions and release a new version with a new trusted key.

## Verify and install before indexing

From a clean checkout of the released tag with mise active, set `PUBLIC_KEY` to the absolute path of the verified armor. Use Bash. The verifier checks the detached signature, the Sigstore bundle against the main release workflow and GitHub issuer, the exact assets, hashes, protocol and ZIP contents. It then tests a fresh install and the resource and data source schemas. GitHub provenance is best effort. Check each available attestation with `gh attestation verify FILE -R ostendorf-cloud/terraform-provider-alertboard` for the ZIPs and sums.

```bash
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gh release download v0.1.0 --dir "$tmp/assets"
bash scripts/verify.sh "$tmp/assets" v0.1.0 "$PUBLIC_KEY"
address=registry.opentofu.org/ostendorf-cloud/alertboard
mkdir -p "$tmp/mirror/$address" "$tmp/example"
cp "$tmp/assets/"*.zip "$tmp/mirror/$address/"
cp examples/provider/provider.tf "$tmp/example/main.tf"
cat > "$tmp/tofurc" <<CONFIG
provider_installation {
  filesystem_mirror {
    path = "$tmp/mirror"
    include = ["$address"]
  }
  direct {
    exclude = ["$address"]
  }
}
CONFIG
(
  cd "$tmp/example"
  unset TF_PLUGIN_CACHE_DIR TF_DATA_DIR
  export TF_CLI_CONFIG_FILE="$tmp/tofurc"
  tofu providers lock -fs-mirror="$tmp/mirror" -platform=linux_amd64 -platform=linux_arm64 \
    -platform=darwin_amd64 -platform=darwin_arm64 "$address"
  tofu init -backend=false
  tofu providers schema -json
)
```

Use the same lock command in the consumer directory and keep its lock file. OpenTofu treats a mirror install as unauthenticated, so verify the signatures before copying the original ZIPs. The temporary configuration and mirror disappear on shell exit.

These are local snapshot sizes in bytes. Published sizes can differ. Download each platform you lock. Budget for the ZIP, a second copy in the temporary mirror and the extracted binary on the host, plus the license and small configuration files.

| Platform | ZIP | Binary |
| --- | ---: | ---: |
| linux_amd64 | 7000825 | 19447968 |
| linux_arm64 | 6327587 | 18153632 |
| darwin_amd64 | 7191324 | 20015648 |
| darwin_arm64 | 6658208 | 18755666 |

Infrastructure's `/opt/tofu-mirror` checks `zh:` hashes. Cold misses in `scripts/provider_mirror.py` and older runners need registry metadata. Early CI would need verified GitHub seeding or a runner rollout, including transfer, storage and cleanup. Wait for indexing for the consumer rollout.

## Registry handoff

After publication repeat verification on the downloaded release. A member with public organization membership submits both forms at [OpenTofu Registry](https://github.com/opentofu/registry).

| Issue title | Fields |
| --- | --- |
| Provider: ostendorf-cloud/alertboard | Provider Repository `ostendorf-cloud/terraform-provider-alertboard` |
| Provider Key: ostendorf-cloud/alertboard | Provider Namespace `ostendorf-cloud`, Provider Name `alertboard`, Provider GPG Key equal to the full verified public armor |

Once indexed, copy the example to a fresh directory with an empty CLI configuration, no cache, lock or mirror. Run `tofu init -backend=false`, compare the reported signing identity with the verified key and confirm version 0.1.0 at the exact address in the lock. Run `tofu providers schema -json` and confirm source, heartbeat and channel each appear as both a resource and a data source.

## License boundary

The provider and its packaged LICENSE use Apache-2.0. Only `internal/provideracceptance/acceptance_test.go` and `internal/provideracceptance/oidcstub_test.go` retain Elastic-2.0 under [the test license](../LICENSE.Elastic-2.0). Both stay outside the binary and release archives.
