#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail
umask 077
GNUPGHOME=$(mktemp -d)
export GNUPGHOME
trap 'gpgconf --kill gpg-agent || true; rm -rf "$GNUPGHOME"' EXIT
key=${ALERTBOARD_GPG_PRIVATE_KEY:-}
password=${ALERTBOARD_GPG_PASSPHRASE:-}
unset ALERTBOARD_GPG_PRIVATE_KEY ALERTBOARD_GPG_PASSPHRASE
fingerprint=${ALERTBOARD_GPG_FINGERPRINT:?}
fingerprint=${fingerprint^^}
[[ $fingerprint =~ ^[A-F0-9]{40}$ ]]
sums="$2/terraform-provider-alertboard_${3#v}_SHA256SUMS"
gpg_cmd() {
    gpg --batch --no-tty "$@" 2>/dev/null
}
case "$1" in
    sign)
        [[ -n $key && -n $password ]]
        printf '%s' "$key" | gpg_cmd --import
        [[ $(gpg_cmd --with-colons --list-secret-keys | awk -F: '$1=="fpr"{print $10; exit}') == "$fingerprint" ]]
        printf '%s\n' "$password" | gpg_cmd --pinentry-mode loopback --passphrase-fd 0 \
            --local-user "$fingerprint!" --detach-sign "$sums"
        gpg_cmd --armor --export "$fingerprint" > "$4"
        ;;
    verify) gpg_cmd --import "$4" ;;
    *) exit 2 ;;
esac
status=$(gpg_cmd --status-fd 1 --verify "$sums.sig" "$sums")
[[ $(awk '$2=="VALIDSIG"{print $3}' <<< "$status") == "$fingerprint" ]]
