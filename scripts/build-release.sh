#!/usr/bin/env bash
# Builds prei-collector archives for all supported platforms.
#
# Usage: scripts/build-release.sh <version> [output-dir]
# Example: scripts/build-release.sh 0.1.0 dist
set -euo pipefail

version="${1:?usage: $0 <version> [output-dir]}"
out="${2:-dist}"

targets=(
  windows/amd64
  windows/arm64
  darwin/arm64
  darwin/amd64
  linux/amd64
  linux/arm64
)

rm -rf "$out"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

for t in "${targets[@]}"; do
  os="${t%/*}"
  arch="${t#*/}"
  name="prei-collector"
  [ "$os" = windows ] && name="prei-collector.exe"
  label="$os"
  [ "$os" = darwin ] && label="macos"

  dir="$work/$os-$arch"
  mkdir -p "$dir"
  echo "Building $os/$arch"
  GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X main.version=$version" \
    -o "$dir/$name" ./cmd/prei-collector

  if [ "$os" = windows ]; then
    (cd "$dir" && zip -q -X "$out/prei-collector-$label-$arch.zip" "$name")
  else
    tar -czf "$out/prei-collector-$label-$arch.tar.gz" -C "$dir" "$name"
  fi
done

(cd "$out" && sha256sum prei-collector-* > SHA256SUMS)
echo "Done:"
ls -l "$out"
