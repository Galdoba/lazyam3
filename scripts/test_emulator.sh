#!/usr/bin/env bash
set -euo pipefail

# The emulator behaviors checked on their own, without a pipeline run: the render
# hook's failure contract, and the claim loop's payload gate. The ground is a
# temporary directory, so this test never touches the one the harness runs against.

TEST_GROUND=$(mktemp -d "${TMPDIR:-/tmp}/emulator-test-XXXXXX")
export TEST_GROUND

source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

if ! command -v ffmpeg >/dev/null; then
  rm -rf "$TEST_GROUND"
  echo "SKIP: analysis binary missing, the wrapper cannot be exercised without it"
  exit 0
fi

pass() { echo "PASS: $*"; }

mkdir -p "$INCOMING" "$BUFFER" "$METADATA" "$ARCHIVE" "$CLAIMS" "$RUNTIME"

# The wrapper must fail like a render, so the fixture is a real file with a
# readable header and media data no decoder can read.
corrupted_fixture "$INCOMING/broken.mp4"
"$EMULATOR/ffmpeg.sh" -hide_banner -loglevel error -y -f lavfi -i "testsrc2=size=128x72:rate=25" \
  -t 1 -c:v libx264 -pix_fmt yuv420p "$INCOMING/clean.mp4"

echo "--- wrapper failure contract ---"

if HARNESS_HANDLER=claim-loop "$EMULATOR/ffmpeg.sh" -hide_banner -loglevel error -y \
  -i "$INCOMING/broken.mp4" "$RUNTIME/broken_out.mp4" >/dev/null 2>&1; then
  pass "a failing render exits zero so the script chain survives"
else
  fail "the wrapper did not exit zero on a failing render"
fi
[ -f "$INCOMING/broken.mp4.#err" ] || fail "the failing render wrote no error log beside the input"
grep -q 'Invalid NAL unit size' "$INCOMING/broken.mp4.#err" ||
  fail "the error log does not carry the decoder's own words: $INCOMING/broken.mp4.#err"
pass "the error log sits beside the input path and carries the decoder's words"

rm -f "$INCOMING/broken.mp4.#err"
if HARNESS_HANDLER= "$EMULATOR/ffmpeg.sh" -hide_banner -loglevel error -y \
  -i "$INCOMING/broken.mp4" "$RUNTIME/no_handler_out.mp4" >/dev/null 2>&1; then
  fail "a render outside the handler contract must still report its failure"
fi
[ ! -e "$INCOMING/broken.mp4.#err" ] ||
  fail "a call outside the handler contract wrote a sidecar into the source directory"
pass "without the handler the wrapper passes the failure through and writes no sidecar"

if HARNESS_HANDLER=claim-loop "$EMULATOR/ffmpeg.sh" -hide_banner -loglevel error -y \
  -i "$INCOMING/clean.mp4" "$RUNTIME/clean_out.mp4" >/dev/null 2>&1; then
  pass "a healthy render is unchanged from production form"
else
  fail "the wrapper changed a healthy render"
fi
[ -f "$RUNTIME/clean_out.mp4" ] || fail "the healthy render produced no output"
[ ! -e "$INCOMING/clean.mp4.#err" ] || fail "a healthy render wrote an error log"

echo "--- payload gate ---"

printf '#!/bin/bash\nset -euo pipefail\nprintf "executed\\n" >>"%s"\nmv "%s/half.processing" "%s/half.done"\nmv "$0" "%s/"\n' \
  "$RUNTIME/ran.log" "$METADATA" "$METADATA" "$ARCHIVE" >"$BUFFER/half.sh"
: >"$RUNTIME/ran.log"

# A payload that does not parse is skipped: the claim loop must not run a script
# the pipeline is still writing.
printf '{"script_name":"half' >"$METADATA/half.processing"
CLAIM_SCANS=1 "$EMULATOR/claim.sh"
grep -q '^scan 1 pending=0 claimed=0$' "$REPORT" ||
  fail "the half-written payload was taken as a claim: $(cat "$REPORT")"
[ -f "$BUFFER/half.sh" ] || fail "the half-written payload claimed a script it could not read"
[ ! -e "$CLAIMS/half" ] || fail "the half-written payload left a claim behind"
pass "a half-written payload is skipped and retried on the next scan"

printf '%s\n' '{"script_name":"half"}' >"$METADATA/half.processing"
CLAIM_SCANS=1 "$EMULATOR/claim.sh"
grep -q '^scan 1 pending=1 claimed=1' "$REPORT" || fail "the completed payload was not claimed: $(cat "$REPORT")"
[ -f "$ARCHIVE/half.sh" ] || fail "the claimed script did not land in the archive as its own file"
[ "$(wc -l <"$EXECUTED")" -eq 1 ] || fail "the claim loop recorded a different number of executions"
grep -qx 'executed' "$RUNTIME/ran.log" || fail "the claimed script was not executed from the claim"
pass "the completed payload claimed its script and the script landed in the archive"

echo "--- the claim decides the winner ---"

printf '#!/bin/bash\nset -euo pipefail\nprintf "executed twice\\n" >>"%s"\nmv "$0" "%s/"\n' \
  "$RUNTIME/ran.log" "$ARCHIVE" >"$BUFFER/second.sh"
printf '%s\n' '{"script_name":"second"}' >"$METADATA/second.processing"

# The claim is taken atomically, so a scan that finds it taken must skip rather
# than run the script another scan already holds.
mkdir "$CLAIMS/second"
CLAIM_SCANS=1 "$EMULATOR/claim.sh"
grep -q '^scan 1 pending=1 claimed=0' "$REPORT" ||
  fail "a scan claimed a script the claim was already held for: $(cat "$REPORT")"
[ -f "$BUFFER/second.sh" ] || fail "the losing scan moved a script it did not claim"
[ ! -e "$ARCHIVE/second.sh" ] || fail "the losing scan executed a script it did not claim"
[ "$(wc -l <"$EXECUTED")" -eq 1 ] || fail "the claim loop recorded a different number of executions"
pass "a scan finds the claim taken and skips it, so the winner is the only executor"

# Settle that script for its winner, so the exit check looks at a ground with
# nothing left pending.
mv "$BUFFER/second.sh" "$CLAIMS/second/"
plant "$STOP_MARK"
"$EMULATOR/claim.sh"
grep -q '^scan 1 pending=0 claimed=0' "$REPORT" ||
  fail "the loop did not exit with nothing pending: $(cat "$REPORT")"
[ "$(find "$ARCHIVE" -type f | wc -l)" -eq 1 ] || fail "the archive holds more than the one claimed script"
[ "$(wc -l <"$EXECUTED")" -eq 1 ] || fail "a settled script was executed a second time"
pass "the loop exits once the process is stopped and nothing is left pending"

rm -rf "$TEST_GROUND"
