#!/usr/bin/env bash
set -euo pipefail

# ── paths ──────────────────────────────────────────────────────────────
source "$(dirname "$0")/test_ground.sh"
SYNTHETIC="$REPO_ROOT/testdata/synthetic"
METADATA_SRC="$REPO_ROOT/testdata/metadata.json"
BUFFER="$TEST_GROUND/buffer"
METADATA="$BUFFER/metadata"
HISTORY="$BUFFER/history.jsonl"
VISUAL="$TEST_GROUND/visual"
INTERLACED_UNIT="interlaced-unit"
INTERLACED_FILE="63590.mp4"
FILTER="yadif,"
THRESHOLD=50

if ! command -v ffmpeg >/dev/null; then
  echo "SKIP: analysis binary missing, the pipeline cannot start without it"
  exit 0
fi

# ── 1. prepare the ground (executor directories plus their files) ─────
prepare_test_ground

# ── 2. the interlaced source joins the pool, then the pool is copied ──
echo "=== generating the interlaced source for the pool ==="
"$REPO_ROOT/scripts/gen_interlaced_fixture.sh"

echo "=== copying synthetic data → incoming ==="
mkdir -p "$TEST_GROUND/incoming"
cp -r "$SYNTHETIC/"* "$TEST_GROUND/incoming/"
echo "done."

# ── 3. build & run ────────────────────────────────────────────────────
echo "=== building lazyam3 ==="
go build -o /tmp/lazyam3_bin "$REPO_ROOT/cmd/lazyam3"
echo "=== running lazyam3 process --once ==="
/tmp/lazyam3_bin process --once

# ── 4. the decision as rendered: one file in the pool is interlaced ───
echo "=== assertions: which generated script carries the filter ==="
interlaced_script=""
checked=0
for payload in "$METADATA"/*.processing; do
  src_dir=$(sed 's/.*"source_dir":"\([^"]*\)".*/\1/' "$payload")
  script_name=$(sed 's/.*"script_name":"\([^"]*\)".*/\1/' "$payload")
  script="$BUFFER/$script_name.sh"
  [ -f "$script" ] || fail "payload names a script that was not written: $script"
  checked=$((checked + 1))

  if grep -q "$FILTER" "$script"; then
    case "$src_dir" in
      */"$INTERLACED_UNIT") interlaced_script="$script" ;;
      *) fail "a script for $src_dir carries the filter, only the interlaced source should: $script" ;;
    esac
  fi
done
[ "$checked" -gt 1 ] || fail "expected every unit in the pool to generate a script, got $checked"
[ -n "$interlaced_script" ] ||
  fail "the interlaced source got no script with the filter: $INTERLACED_UNIT/$INTERLACED_FILE"

# ── 5. render that one file, so the pass can be followed with the eye ─
echo "=== rendering the interlaced file ==="
outbase=$(grep -m1 '^OUTBASE="' "$interlaced_script" | cut -d'"' -f2)
target_dir=$(grep -m1 '^TARGET_DIR="' "$interlaced_script" | cut -d'"' -f2)
source_file=$(grep -m1 '^SOURCE="' "$interlaced_script" | cut -d'"' -f2)
done_dir=$(grep -m1 '^DONE="' "$interlaced_script" | cut -d'"' -f2)
archive_dir=$(grep -m1 '^ARCHIVE="' "$interlaced_script" | cut -d'"' -f2)
archived="$archive_dir/$(basename "$interlaced_script")"
mkdir -p "$VISUAL"
bash "$interlaced_script" >"$VISUAL/render.log" 2>&1
[ -f "$archived" ] || fail "the executed script did not land in the archive directory: $archived"

ffmpeg -hide_banner -loglevel error -y -ss 0.4 -i "$SYNTHETIC/$INTERLACED_UNIT/$INTERLACED_FILE" -frames:v 1 "$VISUAL/interlaced_source_frame.png"
ffmpeg -hide_banner -loglevel error -y -ss 0.4 -i "$target_dir/$outbase.mp4" -frames:v 1 "$VISUAL/interlaced_render_frame.png"
cmp -s "$VISUAL/interlaced_source_frame.png" "$VISUAL/interlaced_render_frame.png" &&
  fail "the render equals the source, so the filter changed nothing: $target_dir/$outbase.mp4"
[ -f "$target_dir/${outbase}.ready" ] || fail "the render left no ready marker: $target_dir/${outbase}.ready"
[ -f "$done_dir/$source_file" ] || fail "the source did not reach the done directory: $done_dir/$source_file"

# ── 6. consume the completion signal and read the record back ─────────
/tmp/lazyam3_bin process --once
record=$(grep -m1 "$INTERLACED_UNIT" "$HISTORY")
[ -n "$record" ] || fail "no record for the interlaced render"
grep -q "$INTERLACED_FILE" <<< "$record" || fail "record does not name the file it measured: $record"
grep -q '"deinterlace_applied":true' <<< "$record" || fail "record must report the filter as applied: $record"
share=$(sed 's/.*"interlace_score":\([0-9.]*\).*/\1/' <<< "$record")
awk -v s="$share" -v t="$THRESHOLD" 'BEGIN { exit !(s >= t) }' ||
  fail "record carries a share of $share, expected it at or above the $THRESHOLD threshold: $record"

echo ""
echo "=== trail for the interlaced file ==="
echo "source   : $SYNTHETIC/$INTERLACED_UNIT/$INTERLACED_FILE  $(ffprobe -hide_banner -loglevel error -select_streams v:0 -show_entries stream=width,height,r_frame_rate -of csv=p=0 "$SYNTHETIC/$INTERLACED_UNIT/$INTERLACED_FILE"), field-interleaved"
echo "moved    : incoming → buffer → $done_dir/$source_file"
echo "script   : $interlaced_script, archived as $archived"
echo "filter   : $FILTER"
echo "rendered : $target_dir/$outbase.mp4"
echo "frames   : $VISUAL/interlaced_source_frame.png (combed) against $VISUAL/interlaced_render_frame.png (deinterlaced)"
echo "record   : share $share, filter applied, at or above the $THRESHOLD threshold"

# ── 7. hot-reload demo: run continuous process, modify metadata, verify reload ──
echo "=== metadata hot-reload demo ==="
METADATA_COPY="$TEST_GROUND/metadata.json"
cp "$METADATA_SRC" "$METADATA_COPY"

echo "starting continuous process (dormancy 1s)..."
/tmp/lazyam3_bin process --metadata-path "$METADATA_COPY" --dormancy 1s &
PID=$!
# wait for first scan pass to complete
sleep 2
# modify metadata.json to trigger reload on next scan pass
sed -i 's/"hardsub": "auto"/"hardsub": "auto", "reload_demo": true/' "$METADATA_COPY"
touch -d "now + 10 seconds" "$METADATA_COPY"
# wait for second scan pass
sleep 2
kill "$PID" 2>/dev/null || true
wait "$PID" 2>/dev/null || true

echo "reload log lines:"
grep -i "metadata reloaded\|metadata reload failed" "$TEST_GROUND/lazyam3.log" || echo "  (no reload lines)"
rm -f "$METADATA_COPY"

# ── 8. print file tree ────────────────────────────────────────────────
echo ""
echo "=== files in test ground ==="
find "$TEST_GROUND" -type f | sort
