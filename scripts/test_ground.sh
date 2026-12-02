#!/usr/bin/env bash
set -euo pipefail

# Shared ground for the live runs. lazyam3 never creates the executor
# directories (ADR 0018 refuses to build paths on the operator's behalf), so the
# test ground must already hold them as directories. A generated script ends with
# `mv "$0" "${ARCHIVE}"`, and when the archive path is not a directory that move
# renames the script onto the path, so every executed script overwrites the same
# entry and a whole run collapses into one file.

TEST_GROUND="$HOME/workspace/lazyam3"
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
EXECUTOR_DIRS=(buffer in_progress done notifications archive target)

fail() { echo "FAIL: $*" >&2; exit 1; }

prepare_test_ground() {
  echo "=== preparing test ground ==="
  for dir in "${EXECUTOR_DIRS[@]}"; do
    if [ -e "$TEST_GROUND/$dir" ] && [ ! -d "$TEST_GROUND/$dir" ]; then
      fail "executor path is not a directory, remove it and re-run: $TEST_GROUND/$dir"
    fi
    mkdir -p "$TEST_GROUND/$dir"
  done
  mkdir -p "$TEST_GROUND/incoming"
  find "$TEST_GROUND" -type f -delete
  echo "done."
}
