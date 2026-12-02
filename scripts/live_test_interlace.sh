#!/usr/bin/env bash
set -euo pipefail

# Measurement semantics end to end on a real 1920x1080 source. The measured unit is
# the interlaced fixture from the common test pool, the control is a 1920x1080
# field the classifier cannot decide. Both are rendered, and re-measuring the two
# renders shows the filter changed the measured picture and left the control as it
# was. The record committed when the completion signals are consumed tells a
# measured zero apart from no measurement.

source "$(dirname "$0")/test_ground.sh"
SYNTHETIC="$REPO_ROOT/testdata/synthetic"
INCOMING="$TEST_GROUND/incoming"
BUFFER="$TEST_GROUND/buffer"
METADATA="$BUFFER/metadata"
HISTORY="$BUFFER/history.jsonl"
LOG="$TEST_GROUND/lazyam3.log"
FILTER="yadif,"
THRESHOLD=50
MEASURE="idet=intl_thres=1.04:prog_thres=1.5"
MEASURED_UNIT="interlaced-unit"
MEASURED_FILE="63590.mp4"
UNMEASURED_UNIT="static-unit"
UNMEASURED_FILE="63580.mp4"

if ! command -v ffmpeg >/dev/null; then
  echo "SKIP: analysis binary missing, the pipeline cannot start without it"
  exit 0
fi

measure() {
  ffmpeg -hide_banner -loglevel info -nostats -i "$1" -vf "$MEASURE" -an -f null - 2>&1 |
    grep 'Multi frame detection'
}

counts() {
  sed -n 's/.*TFF: \+\([0-9]\+\) BFF: \+\([0-9]\+\) Progressive: \+\([0-9]\+\) Undetermined: \+\([0-9]\+\)/\1 \2 \3 \4/p' <<< "$1"
}

# ── 1. prepare the ground (executor directories plus their files) ─────
prepare_test_ground

# ── 2. the two sources, both at 1920x1080 ─────────────────────────────
echo "=== generating the fixtures ==="
"$REPO_ROOT/scripts/gen_interlaced_fixture.sh"
mkdir -p "$INCOMING/$MEASURED_UNIT" "$INCOMING/$UNMEASURED_UNIT"
cp "$SYNTHETIC/$MEASURED_UNIT/$MEASURED_FILE" "$INCOMING/$MEASURED_UNIT/"
ffmpeg -hide_banner -loglevel error -y -f lavfi -i "color=c=black:s=1920x1080:d=2" \
  -c:v libx264 -pix_fmt yuv420p "$INCOMING/$UNMEASURED_UNIT/$UNMEASURED_FILE"

# ── 3. pass 1: measure, decide, generate scripts ──────────────────────
echo "=== building lazyam3 ==="
go build -o /tmp/lazyam3_bin "$REPO_ROOT/cmd/lazyam3"
echo "=== pass 1: lazyam3 process --once ==="
/tmp/lazyam3_bin process --once

mapfile -t SCRIPTS < <(find "$BUFFER" -maxdepth 1 -name '*.sh' | sort)
[ "${#SCRIPTS[@]}" -eq 2 ] || fail "expected 2 generated scripts, got ${#SCRIPTS[@]}"
[ "$(find "$METADATA" -name '*.processing' | wc -l)" -eq 2 ] ||
  fail "expected 2 processing payloads, got $(find "$METADATA" -name '*.processing' | wc -l)"

# ── 4. assertions: the decision as rendered in the scripts ────────────
echo "=== assertions: the decision as rendered ==="
measured_script=""
unmeasured_script=""
for payload in "$METADATA"/*.processing; do
  src=$(sed 's/.*"source_dir":"\([^"]*\)".*/\1/' "$payload")
  script_name=$(sed 's/.*"script_name":"\([^"]*\)".*/\1/' "$payload")
  case "$src" in
    *"$MEASURED_UNIT") measured_script="$BUFFER/$script_name.sh" ;;
    *"$UNMEASURED_UNIT") unmeasured_script="$BUFFER/$script_name.sh" ;;
    *) fail "payload $payload names an unexpected unit $src" ;;
  esac
done
[ -n "$measured_script" ] || fail "no script generated for the measured unit"
[ -n "$unmeasured_script" ] || fail "no script generated for the unmeasured unit"

grep -q "$FILTER" "$measured_script" || fail "measured unit did not get the forced filter: $measured_script"
if grep -q "$FILTER" "$unmeasured_script"; then
  fail "a unit the classifier could not decide must not get the filter: $unmeasured_script"
fi

# ── 5. executor cycle, then consume the completion signals ────────────
echo "=== executor simulation: run both scripts ==="
measured_outbase=$(grep -m1 '^OUTBASE="' "$measured_script" | cut -d'"' -f2)
measured_target=$(grep -m1 '^TARGET_DIR="' "$measured_script" | cut -d'"' -f2)
unmeasured_outbase=$(grep -m1 '^OUTBASE="' "$unmeasured_script" | cut -d'"' -f2)
unmeasured_target=$(grep -m1 '^TARGET_DIR="' "$unmeasured_script" | cut -d'"' -f2)
measured_archived="$(grep -m1 '^ARCHIVE="' "$measured_script" | cut -d'"' -f2)/$(basename "$measured_script")"
unmeasured_archived="$(grep -m1 '^ARCHIVE="' "$unmeasured_script" | cut -d'"' -f2)/$(basename "$unmeasured_script")"

mkdir -p "$TEST_GROUND/visual"
bash "$measured_script" >"$TEST_GROUND/visual/render.log" 2>&1
bash "$unmeasured_script" >>"$TEST_GROUND/visual/render.log" 2>&1
[ -f "$measured_archived" ] || fail "measured script did not land in the archive directory: $measured_archived"
[ -f "$unmeasured_archived" ] || fail "unmeasured script did not land in the archive directory: $unmeasured_archived"

echo "=== pass 2: consume the completion signals ==="
/tmp/lazyam3_bin process --once

[ -f "$HISTORY" ] || fail "history store not found: $HISTORY"
[ "$(wc -l < "$HISTORY")" -eq 2 ] || fail "expected 2 records, got $(wc -l < "$HISTORY")"

measured_line=$(grep -m1 "$MEASURED_UNIT" "$HISTORY")
unmeasured_line=$(grep -m1 "$UNMEASURED_UNIT" "$HISTORY")
[ -n "$measured_line" ] || fail "no record for the measured render"
[ -n "$unmeasured_line" ] || fail "no record for the unmeasured render"

grep -q "$MEASURED_FILE" <<< "$measured_line" || fail "measured record does not name the file it measured: $measured_line"
score=$(sed 's/.*"interlace_score":\([0-9.]*\).*/\1/' <<< "$measured_line")
decided=$(sed 's/.*"interlace_decided":\([0-9]*\).*/\1/' <<< "$measured_line")
total=$(sed 's/.*"interlace_total":\([0-9]*\).*/\1/' <<< "$measured_line")
awk -v s="$score" -v t="$THRESHOLD" 'BEGIN { exit !(s >= t) }' ||
  fail "measured record scored $score, expected it at or above the $THRESHOLD threshold"
[ "$decided" -gt 0 ] || fail "measured record carries no decided frames: $measured_line"
[ "$total" -ge "$decided" ] || fail "measured record decided more frames than it processed: $measured_line"
grep -q '"deinterlace_applied":true' <<< "$measured_line" ||
  fail "measured record must report the filter as applied: $measured_line"

grep -q 'confidence share' <<< "$unmeasured_line" ||
  fail "unmeasured record must state why nothing was measured: $unmeasured_line"
grep -q '"deinterlace_applied":false' <<< "$unmeasured_line" ||
  fail "unmeasured record must report no filter: $unmeasured_line"

# ── 6. assertions: the log level for the handled file ─────────────────
if [ -f "$LOG" ]; then
  echo "=== assertions: the warning for the unmeasured file ==="
  # Levels are uppercase tokens in both log formats, so the match is
  # case-sensitive: the lowercase error key names a reason, not a level.
  grep 'WARN' "$LOG" | grep -q "$UNMEASURED_FILE" || fail "no warning naming the unmeasured file"
  if grep 'ERROR' "$LOG" | grep -q "$UNMEASURED_FILE"; then
    fail "a file handled with a degraded outcome must not be logged at error level"
  fi
fi

# ── 7. the two renders, measured again after the filter ───────────────
echo "=== re-measuring both renders ==="
[ -f "$measured_target/$measured_outbase.mp4" ] || fail "no render for the measured unit: $measured_target/$measured_outbase.mp4"
[ -f "$unmeasured_target/$unmeasured_outbase.mp4" ] || fail "no render for the unmeasured unit: $unmeasured_target/$unmeasured_outbase.mp4"

read -r src_tff src_bff src_prog src_und <<< "$(counts "$(measure "$SYNTHETIC/$MEASURED_UNIT/$MEASURED_FILE")")"
src_decided=$((src_tff + src_bff + src_prog))
[ "$src_decided" -gt 0 ] || fail "the interlaced source cannot be measured on its own"
src_share=$(( (src_tff + src_bff) * 100 / src_decided ))

read -r out_tff out_bff out_prog out_und <<< "$(counts "$(measure "$measured_target/$measured_outbase.mp4")")"
out_decided=$((out_tff + out_bff + out_prog))
[ "$out_decided" -gt 0 ] || fail "the measured render cannot be re-measured, so the filter's effect cannot be seen"
out_share=$(( (out_tff + out_bff) * 100 / out_decided ))
[ "$out_share" -lt "$src_share" ] ||
  fail "the render measures $out_share against the source's $src_share, so the filter changed nothing"
[ "$out_share" -lt "$THRESHOLD" ] ||
  fail "the render still measures $out_share, above the $THRESHOLD threshold the filter was decided on"

ffmpeg -hide_banner -loglevel error -y -ss 0.4 -i "$SYNTHETIC/$MEASURED_UNIT/$MEASURED_FILE" -frames:v 1 "$TEST_GROUND/visual/interlaced_source_frame.png"
ffmpeg -hide_banner -loglevel error -y -ss 0.4 -i "$measured_target/$measured_outbase.mp4" -frames:v 1 "$TEST_GROUND/visual/interlaced_render_frame.png"
cmp -s "$TEST_GROUND/visual/interlaced_source_frame.png" "$TEST_GROUND/visual/interlaced_render_frame.png" &&
  fail "the two frames are identical, so the filter changed nothing in the picture"

read -r ctl_tff ctl_bff ctl_prog ctl_und <<< "$(counts "$(measure "$unmeasured_target/$unmeasured_outbase.mp4")")"
[ $((ctl_tff + ctl_bff + ctl_prog)) -eq 0 ] ||
  fail "the control render decided frames, the control source must stay undecided: $unmeasured_target/$unmeasured_outbase.mp4"

# ── 8. the trail ──────────────────────────────────────────────────────
echo ""
echo "=== trail for the measured file ==="
echo "source   : $SYNTHETIC/$MEASURED_UNIT/$MEASURED_FILE  $(ffprobe -hide_banner -loglevel error -select_streams v:0 -show_entries stream=width,height,r_frame_rate -of csv=p=0 "$SYNTHETIC/$MEASURED_UNIT/$MEASURED_FILE"), field-interleaved, measured $src_share percent of $src_decided decided frames"
echo "script   : $measured_script, archived as $measured_archived"
echo "filter   : $FILTER"
echo "rendered : $measured_target/$measured_outbase.mp4, re-measured $out_share percent of $out_decided decided frames"
echo "frames   : $TEST_GROUND/visual/interlaced_source_frame.png (combed) against $TEST_GROUND/visual/interlaced_render_frame.png (deinterlaced)"
echo "control  : $unmeasured_target/$unmeasured_outbase.mp4, still nothing to decide"
echo "record   : $HISTORY"

echo ""
echo "=== files in test ground ==="
find "$TEST_GROUND" -type f | sort
