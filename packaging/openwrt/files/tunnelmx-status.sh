#!/bin/sh

AGENT_CFG="${LANRELAY_AGENT_CFG:-/etc/lanrelay/agent.json}"
ROUTES_FILE="${LANRELAY_ROUTES_FILE:-/tmp/lanrelay-routes.json}"
INIT_SCRIPT="${LANRELAY_INIT_SCRIPT:-/etc/init.d/lanrelay}"
BIN_PATH="${LANRELAY_BIN:-/usr/bin/lanrelay}"

running=false
if [ -x "$INIT_SCRIPT" ] && "$INIT_SCRIPT" running >/dev/null 2>&1; then
  running=true
elif command -v pidof >/dev/null 2>&1 && pidof lanrelay >/dev/null 2>&1; then
  running=true
fi

version=""
if [ -x "$BIN_PATH" ]; then
  version=$("$BIN_PATH" version 2>/dev/null | head -n 1)
fi

extract_field() {
  file="$1"
  key="$2"
  [ -r "$file" ] || return 0
  sed -n 's/.*"'"$key"'"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$file" | head -n 1
}

json_escape() {
  printf '%s' "$1" | sed 's/\\/\\\\/g; s/"/\\"/g' | tr -d '\r\n'
}

device=$(extract_field "$AGENT_CFG" "device")

routes="[]"
if [ -r "$ROUTES_FILE" ]; then
  raw_routes=$(tr -d '\r\n' < "$ROUTES_FILE" | sed 's/^[[:space:]]*//; s/[[:space:]]*$//')
  case "$raw_routes" in
    \[*\]) routes="$raw_routes" ;;
  esac
fi

printf '{"running":%s,"version":"%s","device":"%s","routes":%s}\n' \
  "$running" \
  "$(json_escape "$version")" \
  "$(json_escape "$device")" \
  "$routes"
