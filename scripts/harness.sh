#!/usr/bin/env bash
set -euo pipefail

# Single entry point for the live-test harness: one ground, one build, one
# continuous process, and every scenario discovered by naming convention
# (scripts/scenarios/<name>.gen.sh, optional <name>.program.sh, <name>.check.sh).
# A scenario carries only its own parts, so adding one edits nothing shared.
#
# The process is stopped by signal only after every scenario's condition is met,
# and the fixed watchdogs are a ceiling that names an unmet condition, never the
# mechanism that ends the run.

shopt -s nullglob

source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
source "$(dirname "${BASH_SOURCE[0]}")/test_ground.sh"

SCENARIOS="$REPO_ROOT/scripts/scenarios"

section() { printf '\n=== %s ===\n' "$*"; }

scenario_name() { sed 's/\..*//' <<<"$(basename "$1")"; }

acquire_lock || exit 1
trap 'cleanup; rm -rf "$LOCK"' EXIT
prepare_test_ground

section "building lazyam3 once"
go build -o "$BIN" "$REPO_ROOT/cmd/lazyam3"

section "infrastructure check"
if ! command -v ffmpeg >/dev/null; then
  echo "SKIP: analysis binary missing, the pipeline cannot start without it"
  exit 0
fi
[ -x "$EMULATOR/ffmpeg.sh" ] || fail "the render hook is not executable: $EMULATOR/ffmpeg.sh"

section "generators"
for generator in "$SCENARIOS"/*.gen.sh; do
  echo "--- $(scenario_name "$generator") ---"
  "$generator"
done

section "one continuous process"
start
"$EMULATOR/claim.sh" &
CLAIM_PID=$!

section "in-run programs"
program_pids=()
for program in "$SCENARIOS"/*.program.sh; do
  echo "--- $(scenario_name "$program") ---"
  "$program" &
  program_pids+=("$!")
done
if [ "${#program_pids[@]}" -eq 0 ]; then
  echo "no scenario asked for in-run actions"
fi
for pid in "${program_pids[@]}"; do
  wait "$pid"
done

section "conditions met, stopping the process"
stop
wait "$CLAIM_PID"

section "final consumption pass"
run_pass "final-pass"

section "quiet pass assertion"
assert_quiet_pass 2

section "global invariants"
assert_global_invariants

section "checks"
for checker in "$SCENARIOS"/*.check.sh; do
  echo "--- $(scenario_name "$checker") ---"
  "$checker"
done

section "files in test ground"
find "$TEST_GROUND" -type f -not -path "$LOCK/*" | sort
