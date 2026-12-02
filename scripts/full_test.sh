#!/usr/bin/env bash
set -euo pipefail

# Full test gate: compile, vet, unit suite, lint, then the live pipeline runs.
# Each step keeps its own log, so a failure can be read without re-running.
# A live run that prints SKIP exits 0, and is reported as skipped rather than
# passed, so a machine missing a tool is not recorded as a clean run.
# The live runs print the trail for the interlaced file, so the gate is read with
# the eye, and they are ordered so the main pool pass runs last: the test ground
# then still holds the interlaced source, its script, its render, its two frames,
# and its record. Each live run prepares the ground itself, including every
# executor directory, through scripts/test_ground.sh.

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

# A live run is echoed whole, because what it prints is the trail of one file.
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
live_step interlace-fixture "$REPO_ROOT/scripts/gen_interlaced_fixture.sh"
live_step live-test-executor "$REPO_ROOT/scripts/live_test_2.sh"
live_step live-test-interlace "$REPO_ROOT/scripts/live_test_interlace.sh"
live_step live-test "$REPO_ROOT/scripts/live_test.sh"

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
