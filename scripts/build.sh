#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
out=${1:-dist}
mkdir -p "$out"
for platform in windows/amd64 windows/arm64 linux/amd64 linux/arm64 linux/arm linux/mips linux/mipsle darwin/amd64 darwin/arm64; do
  os=${platform%/*}
  arch=${platform#*/}
  suffix=
  if [ "$os" = windows ]; then suffix=.exe; fi
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" GOARM=7 GOMIPS=softfloat \
    go build -trimpath -ldflags='-s -w' -o "$out/lanrelay-$os-$arch$suffix" .
done
