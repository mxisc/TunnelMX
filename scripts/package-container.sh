#!/bin/sh
set -eu
if [ "$#" != 2 ]; then
  echo "Usage: $0 precompiled-linux-agent output-directory" >&2
  exit 2
fi
root=$(cd "$(dirname "$0")/.." && pwd)
version=${LANRELAY_PACKAGE_VERSION:?OpenWrt version required}
target=${LANRELAY_PACKAGE_TARGET:?OpenWrt target required}
case "$version:$target" in
  24.10:x86-64|25.12:x86-64|24.10:armsr-armv8|25.12:armsr-armv8) ;;
  *) echo "Unsupported OpenWrt target" >&2; exit 2 ;;
esac
case "$version" in 24.10) extension=ipk;; 25.12) extension=apk;; esac
mkdir -p "$2"
output=$(cd "$2" && pwd -P)
staging=$(mktemp -d "$output/.lanrelay-stage.XXXXXX")
trap 'rm -rf "$staging"' EXIT
mkdir -p "$staging/recipe" "$staging/bin"
chmod 755 "$staging" "$staging/recipe"
chmod 777 "$staging/bin"
cp -R "$root/packaging/openwrt/." "$staging/recipe/"
cp "$1" "$staging/recipe/files/lanrelay"
chmod 755 "$staging/recipe/files/lanrelay"
python3 - "$staging/recipe/files/bootstrap.json" <<'PY'
import json
import os
import re
import sys

origin = os.environ.get("LANRELAY_PACKAGE_SERVER", "")
labels = origin.removeprefix("https://").split(".")
if not origin.startswith("https://") or len(origin) > 261 or len(labels) < 2 or not all(
    re.fullmatch(r"[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?", label) for label in labels
) or all(label.isdecimal() for label in labels):
    raise SystemExit("Server must be an HTTPS origin with a DNS hostname and no path or port")
with open(sys.argv[1], "w", encoding="utf-8") as file:
    json.dump({"server": origin}, file)
PY
docker run --rm --platform linux/amd64 \
  --mount "type=bind,source=$staging/recipe,target=/recipe,readonly" \
  --mount "type=bind,source=$staging/bin,target=/builder/bin" \
  "ghcr.io/openwrt/sdk:$target-openwrt-$version" sh -ec '
    test -f /recipe/Makefile
    if [ ! -d scripts ]; then ./setup.sh; fi
    mkdir package/lanrelay
    cp -R /recipe/. package/lanrelay/
    make defconfig
    make package/lanrelay/compile CONFIG_PACKAGE_lanrelay=m V=s
  '
package=$(find "$staging/bin" -type f -name "lanrelay*.$extension")
if [ ! -f "$package" ]; then
  echo "Expected one OpenWrt installation package" >&2
  exit 2
fi
cp "$package" "$2/lanrelay-openwrt-$version-$target.$extension"
