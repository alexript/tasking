#!/usr/bin/env bash
set -euo pipefail

version="${1:-}"
if [[ ! "$version" =~ ^[A-Za-z0-9][A-Za-z0-9._+-]*$ ]]; then
    echo "Usage: $0 <version>" >&2
    exit 2
fi

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    echo "Release builds must run inside a Git working tree" >&2
    exit 1
fi
if [[ -n "$(git status --porcelain --untracked-files=all)" ]]; then
    echo "Release builds require a clean working tree" >&2
    exit 1
fi
if command -v sha256sum >/dev/null 2>&1; then
    checksum_command=(sha256sum)
elif command -v shasum >/dev/null 2>&1; then
    checksum_command=(shasum -a 256)
else
    echo "sha256sum or shasum is required" >&2
    exit 1
fi

destination="${DIST_DIR:-$root/dist}/$version"
rm -rf "$destination"
mkdir -p "$destination"
cp LICENSE "$destination/LICENSE"

platforms="${PLATFORMS:-linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64}"
ldflags="-s -w -buildid= -X github.com/alexript/tasking/internal/cli.version=$version -X github.com/alexript/tasking/internal/buildinfo.Commit=$(git rev-parse HEAD)"

for platform in $platforms; do
    goos="${platform%/*}"
    goarch="${platform#*/}"
    if [[ "$platform" != */* || -z "$goos" || -z "$goarch" || "$goarch" == */* ]]; then
        echo "Invalid platform: $platform" >&2
        exit 2
    fi
    artifact="tasking_${version}_${goos}_${goarch}"
    if [[ "$goos" == "windows" ]]; then
        artifact="$artifact.exe"
    fi
    echo "Building $artifact"
    CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" GOFLAGS= \
        go build -buildvcs=false -trimpath -ldflags="$ldflags" \
        -o "$destination/$artifact" .
done

(
    cd "$destination"
    "${checksum_command[@]}" LICENSE tasking_* > SHA256SUMS
)
echo "Release artifacts: $destination"
