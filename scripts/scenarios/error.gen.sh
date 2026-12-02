#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# One unit of this scenario: a file whose header is readable so the unit is still
# a media unit with a stream, and whose media data is unreadable, so the render
# fails on its own and the error store is filled by genuine decoder output rather
# than by a planted string.

UNIT="broken-unit"
FILE="99999.mp4"

corrupted_fixture "$INCOMING/$UNIT/$FILE"
echo "own unit: $UNIT/$FILE"
