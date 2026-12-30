#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail
[[ $TAG =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]
test "$(git rev-parse HEAD)" = "$SHA"
test "$(git rev-parse "refs/tags/$TAG^{commit}")" = "$SHA"
git merge-base --is-ancestor "$SHA" "$GITHUB_SHA"
draft=$(gh release view "$TAG" --json isDraft --jq .isDraft)
[[ $draft == true || $draft == false ]]
echo "draft=$draft" >> "$GITHUB_OUTPUT"
