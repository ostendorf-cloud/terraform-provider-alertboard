#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GNUPGHOME="$tmp/gpg" COSIGN_PASSWORD=''
mkdir -m 700 "$GNUPGHOME"
export TEST_VERSION=0.1.0
tag=v$TEST_VERSION
dir="$tmp/assets"
sums="$dir/terraform-provider-alertboard_${TEST_VERSION}_SHA256SUMS"
export BUILD_DIST="$tmp/dist"
cp .goreleaser.yaml "$tmp/build.yaml"
printf 'dist: "%s"\n' "$BUILD_DIST" >> "$tmp/build.yaml"
goreleaser release --snapshot --config "$tmp/build.yaml"
python scripts/assets.py pack "$tag" "$dir"
(
    cd "$tmp"
    cosign generate-key-pair
    cosign signing-config create > config.json
)
cosign sign-blob -y --signing-config "$tmp/config.json" --key "$tmp/cosign.key" --bundle "$sums.sigstore.json" "$sums"
cosign verify-blob --rekor-threshold=0 --key "$tmp/cosign.pub" --bundle "$sums.sigstore.json" "$sums"
pass=$(openssl rand -hex 20)
gpg_local() {
    gpg --batch --pinentry-mode loopback --passphrase-fd 0 "$@" <<< "$pass"
}
gpg_local --quick-gen-key 'Build test <test@example.invalid>' ed25519 sign 1d
fingerprint=$(gpg --with-colons --list-keys | awk -F: '$1=="fpr"{print $10;exit}')
export ALERTBOARD_GPG_FINGERPRINT=$fingerprint
ALERTBOARD_GPG_PRIVATE_KEY=$(gpg_local --armor --export-secret-keys) ALERTBOARD_GPG_PASSPHRASE=$pass \
    bash scripts/sign.sh sign "$dir" "$tag" "$tmp/public.asc"
verify() {
    bash scripts/sign.sh verify "$dir" "$tag" "$tmp/public.asc" &&
        python scripts/assets.py verify "$tag" "$dir"
}
verify
expect_failure() {
    if verify; then echo "accepted $1" >&2; exit 1; fi
    echo "Rejected $1"
}
ALERTBOARD_GPG_FINGERPRINT=0000000000000000000000000000000000000000 expect_failure 'wrong fingerprint'
mv "$sums.sigstore.json" "$tmp/bundle"
expect_failure 'missing bundle'
mv "$tmp/bundle" "$sums.sigstore.json"
printf x >> "$dir/terraform-provider-alertboard_${TEST_VERSION}_linux_amd64.zip"
expect_failure 'tampered ZIP'
