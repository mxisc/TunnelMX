#!/bin/sh
set -eu
if [ "$#" -ne 2 ]; then
  echo "Usage: $0 /path/to/configured-openwrt-sdk amd64|arm64|arm|mips|mipsle" >&2
  exit 2
fi
sdk=$(cd "$1" && pwd)
arch=$2
root=$(cd "$(dirname "$0")/.." && pwd)
case "$arch" in
  amd64|arm64|arm|mips|mipsle) ;;
  *) echo "Unsupported Go architecture: $arch" >&2; exit 2 ;;
esac
if [ ! -f "$sdk/include/package.mk" ] || [ ! -f "$sdk/.config" ]; then
  echo "Use the configured SDK for the exact OpenWrt release and hardware target." >&2
  exit 2
fi
staging="$sdk/package/lanrelay"
if [ -e "$staging" ]; then
  echo "Package path already exists: $staging" >&2
  exit 2
fi
mkdir "$staging"
trap 'rm -rf "$staging"' EXIT
cp -R "$root/packaging/openwrt/." "$staging/"
(
  cd "$root"
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" GOARM="${GOARM:-7}" GOMIPS=softfloat \
    go build -tags openwrt -trimpath -ldflags='-s -w' -o "$staging/files/lanrelay" .
)
# OpenWrt 24.10 builds an ipk. OpenWrt 25.12 and newer build an apk.
make -C "$sdk" package/lanrelay/compile CONFIG_PACKAGE_lanrelay=m V=s
find "$sdk/bin/packages" -type f \( -name 'lanrelay*.ipk' -o -name 'lanrelay*.apk' \)
