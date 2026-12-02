#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

FILTER="yadif,"
THRESHOLD=50
MEASURED_UNIT="interlaced-unit"
MEASURED_FILE="63590.mp4"
CONTROL_UNIT="static-unit"
CONTROL_FILE="63580.mp4"
POOL="$REPO_ROOT/testdata/synthetic"

counts() { measure_counts "$1"; }

[ -f "$HISTORY" ] || fail "no processing history: $HISTORY"

measured_line=$(grep -m1 "$MEASURED_UNIT" "$HISTORY" || true)
control_line=$(grep -m1 "$CONTROL_UNIT" "$HISTORY" || true)
[ -n "$measured_line" ] || fail "no record for the measured unit"
[ -n "$control_line" ] || fail "no record for the control unit"

measured_script="$ARCHIVE/$(record_field "$measured_line" "script_name").sh"
control_script="$ARCHIVE/$(record_field "$control_line" "script_name").sh"
[ -f "$measured_script" ] || fail "the measured unit left no archived script: $measured_script"
[ -f "$control_script" ] || fail "the control unit left no archived script: $control_script"

grep -q "$FILTER" "$measured_script" || fail "the measured unit did not get the forced filter: $measured_script"
if grep -q "$FILTER" "$control_script"; then
  fail "a unit this scenario planted as undecided got the filter: $control_script"
fi

grep -q "$MEASURED_FILE" <<<"$measured_line" || fail "the measured record does not name its file: $measured_line"
score=$(record_field "$measured_line" "interlace_score")
decided=$(record_field "$measured_line" "interlace_decided")
total=$(record_field "$measured_line" "interlace_total")
awk -v s="$score" -v t="$THRESHOLD" 'BEGIN { exit !(s >= t) }' ||
  fail "the measured record scored $score, expected it at or above the $THRESHOLD threshold"
[ "$decided" -gt 0 ] || fail "the measured record carries no decided frames: $measured_line"
[ "$total" -ge "$decided" ] || fail "the measured record decided more frames than it processed: $measured_line"
grep -q '"deinterlace_applied":true' <<<"$measured_line" ||
  fail "the measured record must report the filter as applied: $measured_line"

reason=$(record_field "$control_line" "interlace_reason")
[ -n "$reason" ] || fail "the control record must state why nothing was measured: $control_line"
grep -q '"deinterlace_applied":false' <<<"$control_line" ||
  fail "the control record must report no filter: $control_line"

[ -f "$LOG" ] || fail "no log written by the process, so the log level cannot be asserted: $LOG"
grep 'WARN' "$LOG" | grep -q "$CONTROL_UNIT/$CONTROL_FILE" ||
  fail "no warning naming this scenario's control file"
if grep 'ERROR' "$LOG" | grep -q "$CONTROL_UNIT/$CONTROL_FILE"; then
  fail "a file handled with a degraded outcome must not be logged at error level"
fi

measured_outbase=$(grep -m1 '^OUTBASE="' "$measured_script" | cut -d'"' -f2)
measured_target=$(grep -m1 '^TARGET_DIR="' "$measured_script" | cut -d'"' -f2)
control_outbase=$(grep -m1 '^OUTBASE="' "$control_script" | cut -d'"' -f2)
control_target=$(grep -m1 '^TARGET_DIR="' "$control_script" | cut -d'"' -f2)
[ -f "$measured_target/$measured_outbase.mp4" ] || fail "no render for the measured unit: $measured_target/$measured_outbase.mp4"
[ -f "$control_target/$control_outbase.mp4" ] || fail "no render for the control unit: $control_target/$control_outbase.mp4"

read -r src_tff src_bff src_prog src_und <<<"$(counts "$(measure "$POOL/$MEASURED_UNIT/$MEASURED_FILE")")"
src_decided=$((src_tff + src_bff + src_prog))
[ "$src_decided" -gt 0 ] || fail "the interlaced source cannot be measured on its own"
src_share=$(((src_tff + src_bff) * 100 / src_decided))

read -r out_tff out_bff out_prog out_und <<<"$(counts "$(measure "$measured_target/$measured_outbase.mp4")")"
out_decided=$((out_tff + out_bff + out_prog))
[ "$out_decided" -gt 0 ] || fail "the measured render cannot be re-measured, so the filter's effect cannot be seen"
out_share=$(((out_tff + out_bff) * 100 / out_decided))
[ "$out_share" -lt "$src_share" ] ||
  fail "the render measures $out_share against the source's $src_share, so the filter changed nothing"
[ "$out_share" -lt "$THRESHOLD" ] ||
  fail "the render still measures $out_share, above the $THRESHOLD threshold the filter was decided on"

mkdir -p "$VISUAL"
ffmpeg -hide_banner -loglevel error -y -ss 0.4 -i "$POOL/$MEASURED_UNIT/$MEASURED_FILE" -frames:v 1 "$VISUAL/interlaced_source_frame.png"
ffmpeg -hide_banner -loglevel error -y -ss 0.4 -i "$measured_target/$measured_outbase.mp4" -frames:v 1 "$VISUAL/interlaced_render_frame.png"
cmp -s "$VISUAL/interlaced_source_frame.png" "$VISUAL/interlaced_render_frame.png" &&
  fail "the two frames are identical, so the filter changed nothing in the picture"

read -r ctl_tff ctl_bff ctl_prog ctl_und <<<"$(counts "$(measure "$control_target/$control_outbase.mp4")")"
[ $((ctl_tff + ctl_bff + ctl_prog)) -eq 0 ] ||
  fail "the control render decided frames, the control source must stay undecided: $control_target/$control_outbase.mp4"

echo ""
echo "trail for this scenario's own units"
echo "  source   : $POOL/$MEASURED_UNIT/$MEASURED_FILE  $(ffprobe -hide_banner -loglevel error -select_streams v:0 -show_entries stream=width,height,r_frame_rate -of csv=p=0 "$POOL/$MEASURED_UNIT/$MEASURED_FILE"), field-interleaved, measured $src_share percent of $src_decided decided frames"
echo "  script   : $measured_script, archived as $(basename "$measured_script")"
echo "  filter   : $FILTER"
echo "  rendered : $measured_target/$measured_outbase.mp4, re-measured $out_share percent of $out_decided decided frames"
echo "  frames   : $VISUAL/interlaced_source_frame.png (combed) against $VISUAL/interlaced_render_frame.png (deinterlaced)"
echo "  control  : $control_target/$control_outbase.mp4, still nothing to decide, reason: $reason"
echo "  warning  : $(grep 'WARN' "$LOG" | grep -m1 "$CONTROL_UNIT/$CONTROL_FILE")"
