#!/bin/sh
set -eu
if [ "$#" != 2 ]; then
  echo "Usage: $0 precompiled-linux-agent output-directory" >&2
  exit 2
fi
root=$(cd "$(dirname "$0")/.." && pwd)
version=${LANRELAY_PACKAGE_VERSION:?OpenWrt version required}
target=${LANRELAY_PACKAGE_TARGET:?OpenWrt target required}
case "$version" in
  24.10) extension=ipk ;;
  25.12) extension=apk ;;
  *) echo "Unsupported OpenWrt version" >&2; exit 2 ;;
esac
"$root/scripts/package-target.sh" >/dev/null
mkdir -p "$2"
output=$(cd "$2" && pwd -P)
staging=$(mktemp -d "$output/.lanrelay-stage.XXXXXX")
trap 'rm -rf "$staging"' EXIT
mkdir -p "$staging/recipe" "$staging/export"
chmod 755 "$staging" "$staging/recipe"
chmod 777 "$staging/export"
cp -R "$root/packaging/openwrt/." "$staging/recipe/"
cp "$1" "$staging/recipe/files/lanrelay"
chmod 755 "$staging/recipe/files/lanrelay"
python3 "$root/scripts/package-bootstrap.py" "$staging/recipe/files/bootstrap.json"
docker run --rm --platform linux/amd64 \
  --mount "type=bind,source=$staging/recipe,target=/recipe,readonly" \
  --mount "type=bind,source=$staging/export,target=/export" \
  "ghcr.io/openwrt/sdk:$target-openwrt-$version" sh -ec '
    test -f /recipe/Makefile
    if [ ! -d scripts ]; then
      attempt=1
      while [ "$attempt" -le 3 ]; do
        if command -v timeout >/dev/null 2>&1; then
          timeout 300 ./setup.sh && break
        else
          ./setup.sh && break
        fi
        rm -f ./*.tar.* ./*.tar 2>/dev/null || true
        if [ "$attempt" -eq 3 ]; then
          echo "OpenWrt SDK setup failed after 3 attempts" >&2
          exit 1
        fi
        attempt=$((attempt + 1))
        sleep 5
      done
    fi
    mkdir package/lanrelay
    cp -R /recipe/. package/lanrelay/
    make defconfig
    make package/lanrelay/compile CONFIG_PACKAGE_lanrelay=m V=s
    package=$(find bin -type f -name "lanrelay*.$1")
    if [ ! -f "$package" ]; then
      echo "Expected one OpenWrt installation package" >&2
      exit 2
    fi
    cp "$package" "/export/package.$1"
  ' sh "$extension"
cp "$staging/export/package.$extension" "$output/TunnelMX-$target.$extension"
