#!/bin/sh
# SPDX-License-Identifier: Apache-2.0
set -eu

release=https://github.com/deluxesande/shoal/releases/download/v1.1.0

case "$(uname -s)" in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) printf 'Shoal installer: expected Linux or macOS.\n' >&2; exit 1 ;;
esac
case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    arm64|aarch64) arch=arm64 ;;
    *) printf 'Shoal installer: expected x86-64 or ARM64.\n' >&2; exit 1 ;;
esac
asset=anomalyd-$os-$arch

if [ -e ./anomalyd ] || [ -L ./anomalyd ]; then
    printf 'Shoal installer: ./anomalyd already exists. Move it before installing.\n' >&2
    exit 1
fi

# Download and verify before placing the executable.
work=$(mktemp -d ./.shoal-install.XXXXXX)
trap 'rm -rf "$work"' EXIT
trap 'exit 1' HUP INT TERM
curl -fsSL --proto '=https' --proto-redir '=https' -o "$work/$asset" "$release/$asset"
curl -fsSL --proto '=https' --proto-redir '=https' -o "$work/SHA256SUMS" "$release/SHA256SUMS"
(
    cd "$work"
    awk -v asset="$asset" '$2 == asset { print; count++ } END { if (count != 1) exit 1 }' SHA256SUMS > checksum
    if [ "$os" = darwin ]; then
        shasum -a 256 -c checksum
    else
        sha256sum -c checksum
    fi
)

chmod 755 "$work/$asset"
mv "$work/$asset" ./anomalyd
printf 'Installed ./anomalyd\n'
