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
set --
if [ "$os/$arch" = darwin/amd64 ]; then
    work=$(mktemp -d)
    trap 'rm -rf "$work"' EXIT
    # Keep overlay paths outside GOMODCACHE for auto-downloaded Go toolchains.
    ln -s "$(go env GOROOT)" "$work/go"
    export GOROOT="$work/go" PATH="$work/go/bin:$PATH" GOTOOLCHAIN=local
    python3 scripts/darwin_amd64.py "$work"
    # Match the Intel CPA binary even when cross-building with a newer SDK.
    export MACOSX_DEPLOYMENT_TARGET="${MACOSX_DEPLOYMENT_TARGET:-15.0}"
    # Go release tools share a cache key even when rebuilt from modified sources.
    export GOCACHE="$work/cache"
    set -- -overlay "$work/overlay.json" -toolexec "sh '$work/tool'"
fi
CGO_ENABLED=1 GOOS="$os" GOARCH="$arch" go build "$@" -trimpath -buildvcs=false \
    -buildmode=c-shared -ldflags '-s -w -buildid=' -o "$dest/cpa-queue.$ext" .
printf '%s\n' "$dest/cpa-queue.$ext"
