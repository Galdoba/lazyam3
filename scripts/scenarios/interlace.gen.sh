#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# Two units of this scenario, both at 1920x1080: the pool fixture the classifier
# can decide, and a field it cannot, so a measured zero stays apart from nothing
# measured.

MEASURED_UNIT="interlaced-unit"
MEASURED_FILE="63590.mp4"
CONTROL_UNIT="static-unit"
CONTROL_FILE="63580.mp4"

"$REPO_ROOT/scripts/gen_interlaced_fixture.sh"

mkdir -p "$INCOMING/$MEASURED_UNIT" "$INCOMING/$CONTROL_UNIT"
cp "$REPO_ROOT/testdata/synthetic/$MEASURED_UNIT/$MEASURED_FILE" "$INCOMING/$MEASURED_UNIT/"
ffmpeg -hide_banner -loglevel error -y -f lavfi -i "color=c=black:s=1920x1080:d=2" \
  -c:v libx264 -pix_fmt yuv420p "$INCOMING/$CONTROL_UNIT/$CONTROL_FILE"

echo "own units: $MEASURED_UNIT/$MEASURED_FILE and $CONTROL_UNIT/$CONTROL_FILE"
