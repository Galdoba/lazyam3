#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

UNIT="broken-unit"
FILE="99999.mp4"

[ -f "$ERR_STORE" ] || fail "no error store: $ERR_STORE"
[ -f "$HISTORY" ] || fail "no processing history: $HISTORY"

line=$(grep -m1 "$UNIT" "$HISTORY" || true)
[ -n "$line" ] || fail "no record for this scenario's unit: $UNIT"
name=$(record_field "$line" "script_name")
reason=$(record_field "$line" "interlace_reason")
[ -n "$reason" ] || fail "the record must state why nothing was measured: $line"

script="$ARCHIVE/$name.sh"
[ -f "$script" ] || fail "this scenario's unit left no archived script: $script"
target_dir=$(grep -m1 '^TARGET_DIR="' "$script" | cut -d'"' -f2)
outbase=$(grep -m1 '^OUTBASE="' "$script" | cut -d'"' -f2)
in_progress=$(grep -m1 '^IN_PROGRESS="' "$script" | cut -d'"' -f2)
source_file=$(grep -m1 '^SOURCE="' "$script" | cut -d'"' -f2)
metadata_dir=$(grep -m1 '^METADATA_DIR="' "$script" | cut -d'"' -f2)

entry=$(grep "\"script_name\":\"$name\"" "$ERR_STORE" || true)
[ -n "$entry" ] || fail "the error store holds no entry for $name"

copy="$target_dir/${outbase}.#err"
[ -f "$copy" ] || fail "the target holds no error copy: $copy"
first_line=$(head -n1 "$copy")
grep -qF "$first_line" <<<"$entry" ||
  fail "the error store entry does not carry the render's own output: $entry"

ready="$target_dir/${outbase}.ready"
[ -f "$ready" ] || fail "the failed render left no ready marker: $ready"

[ ! -e "$metadata_dir/$name.err" ] || fail "the metadata sidecar was not removed after commit: $metadata_dir/$name.err"
[ ! -e "$metadata_dir/$name.done" ] || fail "the done marker was not removed after commit: $metadata_dir/$name.done"
[ -f "$in_progress/${source_file}.#err" ] || fail "the in-progress error log must remain, a copy never moves: $in_progress/${source_file}.#err"
[ -f "$DONE_DIR/$source_file" ] || fail "the source did not reach the done directory: $DONE_DIR/$source_file"

echo ""
echo "trail for this scenario's own unit $UNIT/$FILE"
echo "  record   : $(basename "$copy") from script $name, reason: $reason"
echo "  script   : $script, archived as $(basename "$script")"
echo "  error    : $first_line"
echo "  copy     : $copy"
echo "  ready    : $ready"
echo "  store    : $(grep "\"script_name\":\"$name\"" "$ERR_STORE" | head -n1)"
