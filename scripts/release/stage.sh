#!/bin/sh
# SPDX-License-Identifier: Apache-2.0
set -eu

work=$(mktemp -d ./.shoal-release.XXXXXX)
trap 'rm -rf -- "$work"' EXIT
trap 'exit 1' HUP INT TERM

for platform in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
    os=${platform%/*}
    arch=${platform#*/}
    asset=anomalyd-$os-$arch
    if [ "$os" = windows ]; then
        asset=$asset.exe
    fi

    printf 'Building %s\n' "$asset"
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags='-s -w' -o "$work/$asset" ./cmd/anomalyd
done

(
    cd "$work"
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum anomalyd-* > SHA256SUMS
        sha256sum -c SHA256SUMS
    else
        shasum -a 256 anomalyd-* > SHA256SUMS
        shasum -a 256 -c SHA256SUMS
    fi
)

native=anomalyd-$(go env GOHOSTOS)-$(go env GOHOSTARCH)
if [ "$(go env GOHOSTOS)" = windows ]; then
    native=$native.exe
fi
if [ -f "$work/$native" ]; then
    "$work/$native" --check-config examples/caddy/source.yaml
fi

cp LICENSE NOTICE THIRD_PARTY_NOTICES.md "$work/"
rm -rf dist
mv "$work" dist
