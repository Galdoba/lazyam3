#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

FILTER="yadif,"
THRESHOLD=50
UNIT="interlaced-unit"
FILE="63590.mp4"
POOL="$REPO_ROOT/testdata/synthetic"

# Assertions cover only the units this scenario planted, so a unit belonging to
# another scenario does not change what this checker expects.
[ -f "$HISTORY" ] || fail "no processing history: $HISTORY"

own=0
filtered=""
while read -r line; do
  [ -n "$line" ] || continue
  unit=$(basename "$(record_field "$line" "source_dir")")
  [ -d "$POOL/$unit" ] || continue
  own=$((own + 1))
  script="$ARCHIVE/$(record_field "$line" "script_name").sh"
  [ -f "$script" ] || fail "record names a script that is not in the archive: $script"
  if grep -q "$FILTER" "$script"; then
    [ "$unit" = "$UNIT" ] || fail "a unit this scenario planted got the filter: $script"
    filtered="$script"
  fi
done <"$HISTORY"

[ "$own" -gt 1 ] || fail "expected more than one unit of this scenario's pool to have generated a script, got $own"
[ -n "$filtered" ] || fail "the interlaced unit got no script with the filter: $UNIT/$FILE"

line=$(grep -m1 "$UNIT" "$HISTORY" || true)
[ -n "$line" ] || fail "no record for the interlaced unit"
grep -q "$FILE" <<<"$line" || fail "record does not name the file it measured: $line"
grep -q '"deinterlace_applied":true' <<<"$line" || fail "record must report the filter as applied: $line"
share=$(record_field "$line" "interlace_score")
awk -v s="$share" -v t="$THRESHOLD" 'BEGIN { exit !(s >= t) }' ||
  fail "record carries a share of $share, expected it at or above the $THRESHOLD threshold: $line"

grep -q "metadata reloaded" "$LOG" || fail "the continuous process never reloaded the catalog: $LOG"

outbase=$(grep -m1 '^OUTBASE="' "$filtered" | cut -d'"' -f2)
target_dir=$(grep -m1 '^TARGET_DIR="' "$filtered" | cut -d'"' -f2)
source_file=$(grep -m1 '^SOURCE="' "$filtered" | cut -d'"' -f2)
done_dir=$(grep -m1 '^DONE="' "$filtered" | cut -d'"' -f2)
[ -f "$target_dir/$outbase.mp4" ] || fail "no render for the interlaced unit: $target_dir/$outbase.mp4"
[ -f "$target_dir/$outbase.ready" ] || fail "the render left no ready marker: $target_dir/$outbase.ready"
[ -f "$done_dir/$source_file" ] || fail "the source did not reach the done directory: $done_dir/$source_file"

echo ""
echo "trail for the pool unit $(basename "$UNIT")"
echo "  own units  : $own"
echo "  record     : share $share, filter applied, at or above the $THRESHOLD threshold"
echo "  script     : $filtered, archived as $(basename "$filtered")"
echo "  filter     : $FILTER"
echo "  rendered   : $target_dir/$outbase.mp4"
echo "  source     : $done_dir/$source_file"
echo "  hot reload : $(grep -m1 'metadata reloaded' "$LOG")"
