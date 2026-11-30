#!/bin/sh
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
case "${LANRELAY_PACKAGE_VERSION:-}" in
  24.10|25.12) platform=openwrt ;;
  desktop) platform=desktop ;;
  *) echo "Unsupported package type" >&2; exit 2 ;;
esac
target=${LANRELAY_PACKAGE_TARGET:?Package target required}
case "$target" in *[!a-z0-9-]*) echo "Invalid package target" >&2; exit 2 ;; esac
awk -F '|' -v platform="$platform" -v target="$target" '
  $1 == platform && $2 == target {
    print "os=" $4
    print "arch=" $5
    print "arm=" ($6 == "" ? "7" : $6)
    found=1
  }
  END { if (!found) exit 2 }
' "$root/package-targets.tsv"
