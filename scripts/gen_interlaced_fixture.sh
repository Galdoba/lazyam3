#!/usr/bin/env bash
set -euo pipefail

# Builds the interlaced source for the common test pool at full broadcast size.
# The picture is a moving test pattern; the interlace filter takes one field from
# each of two consecutive frames, so every frame in the file is built from two
# different moments, which is what the classifier measures as interlaced content.
# Fixed rate and fixed encoder settings keep the measured share the same between
# runs, so the live tests can assert on it.

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
FIXTURE="$REPO_ROOT/testdata/synthetic/interlaced-unit/63590.mp4"
MEASURE="idet=intl_thres=1.04:prog_thres=1.5"
THRESHOLD=50

fail() { echo "FAIL: $*" >&2; exit 1; }

if ! command -v ffmpeg >/dev/null; then
  echo "SKIP: analysis binary missing, the fixture cannot be generated"
  exit 0
fi

measure() {
  ffmpeg -hide_banner -loglevel info -nostats -i "$1" -vf "$MEASURE" -an -f null - 2>&1 |
    grep 'Multi frame detection'
}

if [ ! -f "$FIXTURE" ]; then
  mkdir -p "$(dirname "$FIXTURE")"
  ffmpeg -hide_banner -loglevel error -y \
    -f lavfi -i "testsrc2=size=1920x1080:rate=50" \
    -vf "interlace=scan=tff:lowpass=off" \
    -t 2 -crf 30 -c:v libx264 -pix_fmt yuv420p "$FIXTURE"
  echo "generated: $FIXTURE"
else
  echo "already present: $FIXTURE"
fi

echo "shape: $(ffprobe -hide_banner -loglevel error -select_streams v:0 \
  -show_entries stream=width,height,r_frame_rate,nb_frames -of csv=p=0 "$FIXTURE")"

report=$(measure "$FIXTURE")
counts=$(sed -n 's/.*TFF: \+\([0-9]\+\) BFF: \+\([0-9]\+\) Progressive: \+\([0-9]\+\) Undetermined: \+\([0-9]\+\)/\1 \2 \3 \4/p' <<< "$report")
[ -n "$counts" ] || fail "no idet report for the fixture"
read -r tff bff progressive undetermined <<< "$counts"

decided=$((tff + bff + progressive))
[ "$decided" -gt 0 ] || fail "the fixture produced no decided frames"
share=$(( (tff + bff) * 100 / decided ))

echo "$report"
echo "measured: $share percent of $decided decided frames, against the $THRESHOLD threshold"
[ "$share" -ge "$THRESHOLD" ] ||
  fail "the fixture measures $share percent, below the $THRESHOLD threshold the pipeline uses"

echo "watch it: $FIXTURE"
