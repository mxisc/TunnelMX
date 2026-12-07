#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

VERSION=${1:?Usage: $0 <version> [base-download-url] [output-dir]}
BASE_URL=${2:-https://example.com/releases/$VERSION}
OUT=${3:-dist-release/$VERSION}
PUBKEY=${LANRELAY_UPDATE_PUBLIC_KEY:-}
PRIVKEY=${LANRELAY_UPDATE_SIGNING_KEY:-}

mkdir -p "$OUT"
LDFLAGS="-s -w -X main.appVersion=$VERSION"
if [ -n "$PUBKEY" ]; then
  LDFLAGS="$LDFLAGS -X main.updatePubKey=$PUBKEY"
fi

for platform in \
  windows/amd64 windows/arm64 \
  darwin/amd64 darwin/arm64 \
  linux/amd64 linux/arm64 linux/arm linux/mips linux/mipsle
do
  os=${platform%/*}
  arch=${platform#*/}
  key="$os-$arch"
  if [ "$key" = "linux-arm" ]; then key="linux-armv7"; fi
  suffix=
  if [ "$os" = "windows" ]; then suffix=.exe; fi
  file="lanrelay-$key$suffix"
  tags_flag=
  if [ "$os" = "linux" ]; then tags_flag="-tags openwrt"; fi
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" GOARM=7 GOMIPS=softfloat \
    go build $tags_flag -trimpath -ldflags="$LDFLAGS" -o "$OUT/$file" .
done

python3 - "$VERSION" "$BASE_URL" "$OUT" <<'PY'
import hashlib, json, os, sys
from datetime import datetime, timezone

version, base_url, out_dir = sys.argv[1], sys.argv[2].rstrip("/"), sys.argv[3]
artifacts = {}
for name in sorted(os.listdir(out_dir)):
    if not name.startswith("lanrelay-"):
        continue
    path = os.path.join(out_dir, name)
    if not os.path.isfile(path):
        continue
    key = name.removeprefix("lanrelay-").removesuffix(".exe")
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    artifacts[key] = {
        "url": f"{base_url}/{name}",
        "sha256": h.hexdigest(),
        "size": os.path.getsize(path),
    }

manifest = {
    "version": version,
    "published": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
    "artifacts": artifacts,
}
with open(os.path.join(out_dir, "manifest.json"), "w", encoding="utf-8") as f:
    json.dump(manifest, f, indent=2)
print(f"Wrote {os.path.join(out_dir, 'manifest.json')} ({len(artifacts)} platforms)")
PY

if [ -n "$PRIVKEY" ]; then
  go run . sign-manifest -manifest "$OUT/manifest.json" -out "$OUT/signed-manifest.json"
  echo "Wrote $OUT/signed-manifest.json"
fi
