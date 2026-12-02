#!/usr/bin/env bash
set -euo pipefail

# Shared ground step, called by the harness before a run. lazyam3 never creates
# the executor directories (ADR 0018 refuses to build paths on the operator's
# behalf), so the test ground must already hold them as directories. A generated
# script ends with `mv "$0" "${ARCHIVE}"`, and when the archive path is not a
# directory that move renames the script onto the path, so every executed script
# overwrites the same entry and a whole run collapses into one file.

source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

EXECUTOR_DIRS=(buffer in_progress done notifications archive target)

prepare_test_ground() {
  echo "=== preparing test ground ==="
  for dir in "${EXECUTOR_DIRS[@]}"; do
    if [ -e "$TEST_GROUND/$dir" ] && [ ! -d "$TEST_GROUND/$dir" ]; then
      fail "executor path is not a directory, remove it and re-run: $TEST_GROUND/$dir"
    fi
    mkdir -p "$TEST_GROUND/$dir"
  done
  mkdir -p "$INCOMING" "$RUNTIME"
  # The run lock survives the wipe, so a second run can still see the first one.
  find "$TEST_GROUND" -type f -not -path "$LOCK/*" -delete
  # The wipe covers directories too, because a source directory left by an earlier
  # run is a unit the next run does not plant, and a ground read by the eye must
  # start from the same shape every time. The executor directories and the lock stay.
  # The claim area is swept as well: a claim is a directory, so an empty claim from
  # an earlier run is a shape the next run does not plant.
  for dir in "$INCOMING" "$VISUAL" "$CLAIMS"; do
    find "$dir" -mindepth 1 -type d -empty -delete 2>/dev/null || true
  done
  echo "done."
}
