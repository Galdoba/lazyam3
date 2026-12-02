#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# The pool is this scenario's own set of units, and the interlaced file among
# them is the one the classifier should decide for.

UNIT="interlaced-unit"
FILE="63590.mp4"

"$REPO_ROOT/scripts/gen_interlaced_fixture.sh"

mkdir -p "$INCOMING"
cp -r "$REPO_ROOT/testdata/synthetic/"* "$INCOMING/"
cp "$REPO_ROOT/testdata/metadata.json" "$TEST_GROUND/metadata.json"

units=$(find "$INCOMING" -mindepth 1 -maxdepth 1 -type d | wc -l)
files=$(find "$INCOMING" -type f | wc -l)
echo "planted: $files files in $units units"
echo "own unit: $UNIT/$FILE"
