#!/bin/sh
# Build a plugin for the current platform or the target specified by GOOS/GOARCH.
set -eu
cd "$(dirname "$0")/.."
os=${GOOS:-$(go env GOOS)}
arch=${GOARCH:-$(go env GOARCH)}
case "$os" in
    linux) ext=so ;;
    darwin) ext=dylib ;;
    windows) ext=dll ;;
    *) echo "Unsupported OS: $os" >&2; exit 1 ;;
esac
dest="bin/${os}_${arch}"
mkdir -p "$dest"
CGO_ENABLED=1 GOOS="$os" GOARCH="$arch" go build -trimpath -buildvcs=false \
    -buildmode=c-shared -ldflags '-s -w -buildid=' -o "$dest/cpa-queue.$ext" .
printf '%s\n' "$dest/cpa-queue.$ext"
