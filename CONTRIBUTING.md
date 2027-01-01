# Contributing

Install [mise](https://mise.jdx.dev), review the pins and run `mise trust`, `mise install` and `mise exec -- task`. With mise active, use `task build`, `task fmt` and `task check`. The last command includes live acceptance. Use `task clean` to remove build output. Sign commits and sign off with `git commit -s -S`. Use an imperative Conventional Commit subject up to 72 characters.

## Update the client

`task generate` downloads the [Alert Board 0.8.0 schema](https://github.com/ostendorf-cloud/alert-board/blob/4cf01878d8a28c6ba828968940c2e51ef33f7d72/api/openapi.yaml), checks its SHA-256 and runs the pinned oapi-codegen on the operations in `oapi-codegen.yaml`. Review the schema and image together before changing the revision and digest in `scripts/generate.sh`. Commit the regenerated client. `task check:provider-generate` compares a temporary copy byte for byte.

## Test

`task check:provider-test` runs the race detector twice, including the fixture and result parser tests. For `task check:provider-acceptance`, use Linux with Docker or set `ENGINE=podman` on a Linux host with host networking. The harness binds the issuer and API to loopback. It starts a private PostgreSQL instance, migrates as owner, serves with a limited role and signs in to create duplicate names and a temporary manage token. It removes the containers and volumes on exit. All eight top-level TestAcc cases must pass.

`task check:release-build` builds four ZIPs with disposable signing keys and tests an isolated installation. It uses no production credentials or public transparency log. Read the [release guide](docs/release.md) before merging.
