#!/usr/bin/env bash
set -euo pipefail

# The shared primitives checked on their own, without a pipeline run: plant,
# mutate, the run lock, and a watchdog that names the condition it never saw.
# The ground is a temporary directory, so this test never touches the one the
# harness runs against. Every watchdog check runs in a subshell, because `fail`
# inside `wait_for` exits the script, and this test has to read what it prints
# rather than end on it.

export TEST_GROUND
export HARNESS_WATCHDOG=2
TEST_GROUND=$(mktemp -d "${TMPDIR:-/tmp}/lib-test-XXXXXX")

source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

pass() { echo "PASS: $*"; }

mkdir -p "$INCOMING" "$BUFFER" "$RUNTIME"

plant "$INCOMING/a.txt" "one"
[ -f "$INCOMING/a.txt" ] || fail "plant wrote no file"
pass "plant creates the file and its directory"

plant "$RUNTIME/stamp" "before mutate"
mutate "$INCOMING/a.txt" one two
grep -q two "$INCOMING/a.txt" || fail "mutate left the file unchanged"
[ "$INCOMING/a.txt" -nt "$RUNTIME/stamp" ] || fail "mutate did not move the modification time"
pass "mutate rewrites the file and moves its modification time"

echo "--- the watchdog names the unmet condition ---"

if (wait_for "$BUFFER/nothing.jsonl" "never written") 2>"$RUNTIME/watchdog.err"; then
  fail "a condition that was never met was reported as met"
fi
grep -qF "condition never met: line matching 'never written' in $BUFFER/nothing.jsonl" \
  "$RUNTIME/watchdog.err" ||
  fail "the watchdog did not name the unmet condition: $(cat "$RUNTIME/watchdog.err")"
pass "the watchdog fails with the unmet condition named"

plant "$LOG" "metadata reloaded"
if (wait_for "$LOG" "metadata reloaded") >"$RUNTIME/met.out" 2>&1; then
  grep -qF "met: line matching 'metadata reloaded' in $LOG" "$RUNTIME/met.out" ||
    fail "a met condition was not reported: $(cat "$RUNTIME/met.out")"
  pass "a met condition is reported and the loop exits on its own condition"
else
  fail "the watchdog expired on a condition that was met: $(cat "$RUNTIME/met.out")"
fi

echo "--- the run lock refuses a second run against the fixed ground ---"

if acquire_lock; then
  pass "the first run takes the lock"
else
  fail "the first run could not take the lock"
fi
if (acquire_lock) 2>"$RUNTIME/refused.err"; then
  fail "a second run was allowed against a ground already locked"
fi
grep -q 'REFUSED: a run is already in progress' "$RUNTIME/refused.err" ||
  fail "the second run was not refused by name: $(cat "$RUNTIME/refused.err")"
pass "a second run against the fixed ground is refused"

plant "$RUNTIME/stamped" "after the wipe"
find "$TEST_GROUND" -type f -not -path "$LOCK/*" -delete
[ -d "$LOCK" ] || fail "the lock did not survive the ground wipe"
pass "the lock survives the ground wipe"

rm -rf "$TEST_GROUND"
