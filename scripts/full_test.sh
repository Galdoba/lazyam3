#!/usr/bin/env bash
set -euo pipefail

# Full test gate: compile, vet, unit suite, lint, the emulator behaviors on their
# own, then one harness run. Each step keeps its own log, so a failure can be read
# without re-running. A step that prints SKIP exits 0 and is reported as skipped
# rather than passed, so a machine missing a tool is not recorded as a clean run.
# The harness run is echoed whole, because what it prints is the trail of each
# scenario, and it runs last: the test ground then still holds every unit's
# source, script, render, frames, and record.

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
LOG_DIR="$(mktemp -d /tmp/lazyam3-full-test.XXXXXX)"
FAILURES=0
SKIPPED=0

step() {
  local name="$1"
  shift
  printf '=== %s ===\n' "$name"
  if "$@" >"$LOG_DIR/$name.log" 2>&1; then
    local reason
    reason=$(grep -m1 '^SKIP' "$LOG_DIR/$name.log" || true)
    if [ -n "$reason" ]; then
      echo "$reason ($name)"
      SKIPPED=$((SKIPPED + 1))
    else
      echo "PASS: $name"
    fi
  else
    tail -n 40 "$LOG_DIR/$name.log" >&2
    echo "FAIL: $name"
    FAILURES=$((FAILURES + 1))
  fi
}

# A harness run is echoed whole, because what it prints is the trail of a scenario.
live_step() {
  local name="$1"
  shift
  printf '=== %s ===\n' "$name"
  if "$@" >"$LOG_DIR/$name.log" 2>&1; then
    cat "$LOG_DIR/$name.log"
    local reason
    reason=$(grep -m1 '^SKIP' "$LOG_DIR/$name.log" || true)
    if [ -n "$reason" ]; then
      echo "$reason ($name)"
      SKIPPED=$((SKIPPED + 1))
    else
      echo "PASS: $name"
    fi
  else
    cat "$LOG_DIR/$name.log" >&2
    echo "FAIL: $name"
    FAILURES=$((FAILURES + 1))
  fi
}

cd "$REPO_ROOT"

step go-build go build ./...
step go-vet go vet ./...
step go-test go test -race -cover ./...
step lint golangci-lint run ./...
live_step lib-primitives-test "$REPO_ROOT/scripts/test_lib.sh"
live_step emulator-test "$REPO_ROOT/scripts/test_emulator.sh"
live_step live-test-harness "$REPO_ROOT/scripts/harness.sh"

echo ""
echo "=== full test summary ==="
if [ "$FAILURES" -eq 0 ]; then
  echo "FULL TEST PASSED"
  if [ "$SKIPPED" -gt 0 ]; then
    echo "skipped steps: $SKIPPED"
  fi
  echo "logs: $LOG_DIR"
else
  echo "$FAILURES step(s) failed"
  echo "logs: $LOG_DIR"
  exit 1
fi
