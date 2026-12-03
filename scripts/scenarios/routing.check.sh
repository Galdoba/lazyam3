#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# The routing scenario asserts which name a generated script carries: the
# script-side setting, written verbatim and never resolved on the generating
# machine. Which program took the measurement is not asserted here, because this
# scenario plants no second generator binary, so a checker cannot tell the two
# apart from the ground alone. That half of the split is asserted by the commands
# test, which shows startup succeeds while the script-side name is absent here.

UNIT="routing-unit"

generator_name=$(pinned_value "paths.generator" "ffmpeg_binary")
script_name=$(pinned_value "script_generation" "external_ffmpeg_binary")
[ -n "$generator_name" ] || fail "the pinned config names no generator program: $CONFIG"
[ -n "$script_name" ] || fail "the pinned config names no script-side command: $CONFIG"
[ "$generator_name" != "$script_name" ] ||
  fail "one name serves both roles, so the split cannot be seen: $generator_name"

[ -f "$HISTORY" ] || fail "no processing history: $HISTORY"

line=""
while read -r record; do
  [ -n "$record" ] || continue
  [ "$(basename "$(record_field "$record" "source_dir")")" = "$UNIT" ] || continue
  line="$record"
  break
done <"$HISTORY"
[ -n "$line" ] || fail "no record for this scenario's unit: $UNIT"

archived="$ARCHIVE/$(record_field "$line" "script_name").sh"
[ -f "$archived" ] || fail "the record names a script that is not in the archive: $archived"

render_line=$(grep -m1 -- '-n -r 25 -i' "$archived")
[ -n "$render_line" ] || fail "the archived script carries no render command: $archived"
rendered_name=${render_line%% *}
[ "$rendered_name" = "$script_name" ] ||
  fail "the archived script calls $rendered_name, expected the script-side setting: $script_name"

outbase=$(grep -m1 '^OUTBASE="' "$archived" | cut -d'"' -f2)
target_dir=$(grep -m1 '^TARGET_DIR="' "$archived" | cut -d'"' -f2)
[ -f "$target_dir/$outbase.mp4" ] ||
  fail "the script named the setting but rendered nothing: $target_dir/$outbase.mp4"

echo ""
echo "trail for this scenario's own unit"
echo "  unit       : $(basename "$(record_field "$line" "source_dir")")"
echo "  generator  : $generator_name, the program the measurement pass runs on this machine"
echo "  script side: $script_name, carried by the archived script as written"
echo "  render call: $rendered_name, taken from the script's own render command"
echo "  script     : $archived, archived as $(basename "$archived")"
