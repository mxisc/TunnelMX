#!/bin/sh
set -eu
if [ "$#" != 2 ]; then
  echo "Usage: $0 precompiled-agent output-directory" >&2
  exit 2
fi
root=$(cd "$(dirname "$0")/.." && pwd)
test "${LANRELAY_PACKAGE_VERSION:-}" = desktop
"$root/scripts/package-target.sh" >/dev/null
target=$LANRELAY_PACKAGE_TARGET
name=$target
if [ "$name" = linux-arm ]; then name=linux-armv7; fi
mkdir -p "$2"
output=$(cd "$2" && pwd -P)
staging=$(mktemp -d "$output/.lanrelay-stage.XXXXXX")
trap 'rm -rf "$staging"' EXIT
case "$target" in
  windows-*)
    binary=TunnelMX.exe
    printf '%s\r\n' '@echo off' 'cd /d "%~dp0"' 'TunnelMX.exe agent -config agent.json -bootstrap bootstrap.json' >"$staging/start.cmd"
    printf '%s\r\n' '@echo off' 'cd /d "%~dp0"' 'TunnelMX.exe client' >"$staging/client.cmd"
    ;;
  *)
    binary=TunnelMX
    printf '%s\n' '#!/bin/sh' 'cd "$(dirname "$0")" || exit 1' 'exec ./TunnelMX agent -config agent.json -bootstrap bootstrap.json' >"$staging/start.sh"
    printf '%s\n' '#!/bin/sh' 'cd "$(dirname "$0")" || exit 1' 'exec ./TunnelMX client' >"$staging/client.sh"
    chmod 755 "$staging/start.sh" "$staging/client.sh"
    ;;
esac
cp "$1" "$staging/$binary"
chmod 755 "$staging/$binary"
python3 "$root/scripts/package-bootstrap.py" "$staging/bootstrap.json"
(
  cd "$staging"
  zip -q "$staging/package.zip" ./*
)
mv "$staging/package.zip" "$output/TunnelMX-$name.zip"
