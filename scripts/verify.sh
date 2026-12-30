#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail
sums="$1/terraform-provider-alertboard_${2#v}_SHA256SUMS"
bash scripts/sign.sh verify "$1" "$2" "$3"
cosign verify-blob --bundle "$sums.sigstore.json" \
    --certificate-identity https://github.com/ostendorf-cloud/terraform-provider-alertboard/.github/workflows/release.yaml@refs/heads/main \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com "$sums"
python scripts/assets.py verify "$2" "$1"
