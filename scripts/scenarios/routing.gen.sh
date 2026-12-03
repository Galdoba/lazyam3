#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# One unit of this scenario. The checker reads the two settings from the pinned
# config, so this scenario keeps its own unit small and asks nothing of the run
# mechanics: the program the measurement pass runs is the generator setting, and
# the command the generated script carries is the script-side setting.

UNIT="routing-unit"
FILE="99998.mp4"

mkdir -p "$INCOMING/$UNIT"
ffmpeg -hide_banner -loglevel error -y -f lavfi -i "color=c=black:s=320x240:d=2" \
  -c:v libx264 -pix_fmt yuv420p "$INCOMING/$UNIT/$FILE"

echo "own unit: $UNIT/$FILE"
