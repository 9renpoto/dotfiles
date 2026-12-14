#!/bin/sh
set -eu

# Keep macOS awake against idle system sleep while at least one local Rex
# session is active. Display sleep and closed-lid sleep remain governed by
# system power settings.

if [ "$(uname -s)" != "Darwin" ]; then
  exit 0
fi

INTERVAL="${REX_KEEPAWAKE_INTERVAL:-15}"
CAFFEINATE_BIN="${CAFFEINATE_BIN:-/usr/bin/caffeinate}"

caffeinate_pid=""
sleep_pid=""

resolve_rex() {
  if [ -n "${REX_BIN:-}" ]; then
    if [ -x "$REX_BIN" ]; then
      printf '%s\n' "$REX_BIN"
      return 0
    fi
    return 1
  fi
  if command -v rex >/dev/null 2>&1; then
    command -v rex
    return 0
  fi
  for candidate in \
    "/usr/local/bin/rex" \
    "/opt/homebrew/bin/rex" \
    "/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex"; do
    if [ -x "$candidate" ]; then
      printf '%s\n' "$candidate"
      return 0
    fi
  done
  return 1
}

has_active_sessions() {
  if ! rex_bin=$(resolve_rex); then
    return 1
  fi
  # Never auto-start a stopped server; poll existing local sessions only.
  if ! sessions=$("$rex_bin" ls --autostart=false --quiet --timeout 3s 2>/dev/null); then
    return 1
  fi
  case "$sessions" in
    *[![:space:]]*) return 0 ;;
    *) return 1 ;;
  esac
}

stop_pid() {
  target_pid="$1"
  if [ -n "$target_pid" ]; then
    kill "$target_pid" 2>/dev/null || true
    wait "$target_pid" 2>/dev/null || true
  fi
}

start_caffeinate() {
  if [ ! -x "$CAFFEINATE_BIN" ]; then
    return 0
  fi
  if [ -n "$caffeinate_pid" ] && kill -0 "$caffeinate_pid" 2>/dev/null; then
    return 0
  fi
  "$CAFFEINATE_BIN" -i &
  caffeinate_pid=$!
}

stop_caffeinate() {
  stop_pid "$caffeinate_pid"
  caffeinate_pid=""
}

cleanup() {
  stop_pid "$sleep_pid"
  sleep_pid=""
  stop_caffeinate
}

trap cleanup EXIT
trap 'cleanup; exit 0' HUP INT TERM

while :; do
  if has_active_sessions; then
    start_caffeinate
  else
    stop_caffeinate
  fi
  sleep "$INTERVAL" &
  sleep_pid=$!
  wait "$sleep_pid" 2>/dev/null || true
  sleep_pid=""
done
