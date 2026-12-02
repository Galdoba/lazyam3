#!/usr/bin/env bash
set -euo pipefail

# The executor side of the emulator. It reads each .processing payload, claims the
# script the payload names by moving it out of buffer, and executes from the
# claim. A payload that does not parse is skipped and retried on the next scan,
# so a half-written script is never run. The claim is a directory, because a
# directory is the one thing bash can take atomically: the winner makes it, the
# loser finds it taken and skips, so a script is executed once. A move cannot
# decide the winner, because `mv -n` on a name that already exists reports success
# without moving anything. The claim is always made before the script is run,
# because bash reads a script incrementally.

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

shopt -s nullglob

parse_payload() {
  local file="$1" line stripped name
  [ -f "$file" ] || return 1
  line=$(<"$file")
  [ -n "$line" ] || return 1
  [[ "$line" == \{* && "$line" == *\} ]] || return 1
  stripped=${line//\"/}
  [ $(((${#line} - ${#stripped}) % 2)) -eq 0 ] || return 1
  name=$(sed -n 's/.*"script_name":"\([^"]*\)".*/\1/p' <<<"$line")
  [ -n "$name" ] || return 1
  printf '%s\n' "$name"
}

mkdir -p "$RUNTIME" "$CLAIMS"

scans=0
claims=0
while true; do
  scans=$((scans + 1))
  pending=0
  for payload in "$METADATA"/*.processing; do
    name=$(parse_payload "$payload") || continue
    script="$BUFFER/$name.sh"
    [ -f "$script" ] || continue
    pending=$((pending + 1))
    claim="$CLAIMS/$name"
    if mkdir "$claim" 2>/dev/null; then
      claims=$((claims + 1))
      mv "$script" "$claim/"
      printf '%s\n' "$name" >>"$EXECUTED"
      HARNESS_HANDLER=claim-loop bash "$claim/$name.sh" >>"$RUNTIME/executed.out" 2>&1
    fi
  done
  printf 'scan %d pending=%d claimed=%d\n' "$scans" "$pending" "$claims" >"$REPORT"
  if [ "$pending" -eq 0 ] && [ -f "$STOP_MARK" ]; then
    break
  fi
  if [ -n "${CLAIM_SCANS:-}" ] && [ "$scans" -ge "$CLAIM_SCANS" ]; then
    break
  fi
  sleep "$SCAN_PAUSE"
done
