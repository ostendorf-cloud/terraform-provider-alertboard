#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
revision=04a82840e6fb92acaa40c5caebe2cae2d426a5ca
digest=b27b5a2f5169b81e1882f9209bb867b0644c202ef412f1d19f91ee21f206b7b5
curl -fsSL "https://raw.githubusercontent.com/ostendorf-cloud/alert-board/$revision/api/openapi.yaml" -o "$tmp/openapi.yaml"
printf '%s  %s\n' "$digest" "$tmp/openapi.yaml" | shasum -a 256 -c -
oapi-codegen -config oapi-codegen.yaml -o "$tmp/client.gen.go" "$tmp/openapi.yaml"
target=internal/client/client.gen.go
case "$1" in
  check) diff -u "$target" "$tmp/client.gen.go" ;;
  generate) cp "$tmp/client.gen.go" "$target" ;;
  *) exit 2 ;;
esac
