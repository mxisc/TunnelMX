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
