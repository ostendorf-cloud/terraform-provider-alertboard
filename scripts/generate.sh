#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
revision=4cf01878d8a28c6ba828968940c2e51ef33f7d72
digest=65017b532f0fb92cbca99da8c8e6b8ed5338cbad1b404163dffd0f838bdc975d
curl -fsSL "https://raw.githubusercontent.com/ostendorf-cloud/alert-board/$revision/api/openapi.yaml" -o "$tmp/openapi.yaml"
printf '%s  %s\n' "$digest" "$tmp/openapi.yaml" | shasum -a 256 -c -
oapi-codegen -config oapi-codegen.yaml -o "$tmp/client.gen.go" "$tmp/openapi.yaml"
target=internal/client/client.gen.go
case "$1" in
  check) diff -u "$target" "$tmp/client.gen.go" ;;
  generate) cp "$tmp/client.gen.go" "$target" ;;
  *) exit 2 ;;
esac
