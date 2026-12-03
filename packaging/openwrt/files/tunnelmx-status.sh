#!/bin/sh

AGENT_CFG="${LANRELAY_AGENT_CFG:-/etc/lanrelay/agent.json}"
BOOT_CFG="${LANRELAY_BOOT_CFG:-/etc/lanrelay/bootstrap.json}"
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

server=$(extract_field "$AGENT_CFG" "server")
if [ -z "$server" ]; then
  server=$(extract_field "$BOOT_CFG" "server")
fi
device=$(extract_field "$AGENT_CFG" "device")

printf '{"running":%s,"version":"%s","server":"%s","device":"%s"}\n' \
  "$running" \
  "$(json_escape "$version")" \
  "$(json_escape "$server")" \
  "$(json_escape "$device")"
