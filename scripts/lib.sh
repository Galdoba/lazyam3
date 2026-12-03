#!/usr/bin/env bash

# Shared primitives for the unified live-test harness. A scenario is only its
# own parts (a generator, an optional in-run program, a checker), so everything
# the run mechanics need lives here: the fixed ground, plant, mutate, wait_for,
# start and stop.

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CONFIG="$REPO_ROOT/config/test.toml"
EMULATOR="$REPO_ROOT/scripts/emulator"

fail() { echo "FAIL: $*" >&2; exit 1; }

# The ground is fixed for the run, because a trail is read with the eye, so the
# pinned config is the single source of truth for its path. An override is for a
# test that runs against its own ground.
pinned_ground() {
  local input
  input=$(sed -n 's/^[[:space:]]*input_directory *= *"\([^"]*\)".*/\1/p' "$CONFIG" | head -n1)
  [ -n "$input" ] || fail "the pinned config names no input directory: $CONFIG"
  dirname "$input"
}

# pinned_value reads one key from a section of the pinned config, so a run names
# the program the config names rather than assuming one.
pinned_value() {
  local section="$1" key="$2"
  awk -v section="[$section]" -v key="$key" '
    /^[[:space:]]*\[/ {
      line = $0
      gsub(/^[[:space:]]+|[[:space:]]+$/, "", line)
      current = line
      next
    }
    current == section {
      line = $0
      gsub(/^[[:space:]]+|[[:space:]]+$/, "", line)
      if (line ~ "^" key "[[:space:]]*=") {
        sub("^[[:space:]]*" key "[[:space:]]*=[[:space:]]*\"", "", line)
        sub(/".*$/, "", line)
        print line
        exit
      }
    }
  ' "$CONFIG"
}

TEST_GROUND="${TEST_GROUND:-$(pinned_ground)}"

INCOMING="$TEST_GROUND/incoming"
BUFFER="$TEST_GROUND/buffer"
IN_PROGRESS="$TEST_GROUND/in_progress"
DONE_DIR="$TEST_GROUND/done"
NOTIFICATIONS="$TEST_GROUND/notifications"
ARCHIVE="$TEST_GROUND/archive"
TARGET="$TEST_GROUND/target"
METADATA="$BUFFER/metadata"
HISTORY="$BUFFER/history.jsonl"
ERR_STORE="$BUFFER/errors.jsonl"
STATUS="$BUFFER/status.json"
LOG="$TEST_GROUND/lazyam3.log"
VISUAL="$TEST_GROUND/visual"

# The harness keeps its own working files out of the pipeline's way, so a checker
# never reads a file the harness wrote as if the pipeline had produced it.
RUNTIME="$TEST_GROUND/.harness"
CLAIMS="$RUNTIME/claims"
REPORT="$RUNTIME/report"
STOP_MARK="$RUNTIME/stop"
EXECUTED="$RUNTIME/executed.log"
LOCK="$RUNTIME/.lock"

BIN="${HARNESS_BIN:-/tmp/lazyam3_harness_bin}"
DORMANCY="${HARNESS_DORMANCY:-1s}"

# The ground is fixed, so one run at a time. A lock directory is taken atomically
# and survives the ground wipe, which is why a second run can still see it.
acquire_lock() {
  mkdir -p "$RUNTIME"
  if mkdir "$LOCK" 2>/dev/null; then
    printf '%s\n' "$$" >"$LOCK/holder"
    return 0
  fi
  holder=$(head -n1 "$LOCK/holder" 2>/dev/null || true)
  if [ -n "$holder" ] && kill -0 "$holder" 2>/dev/null; then
    echo "REFUSED: a run is already in progress against the ground (pid $holder): $LOCK" >&2
    return 1
  fi
  echo "FAIL: the ground is locked by a run that is no longer alive, remove $LOCK and re-run" >&2
  return 1
}

# Every exit path has to put the ground down. A run that ends on a failed
# condition leaves a live pipeline working against the ground, and that process
# keeps moving the files the next run plants, so a failure on its own can spoil
# the runs that follow it.
cleanup() {
  stop
  if [ -n "${CLAIM_PID:-}" ]; then
    kill "$CLAIM_PID" 2>/dev/null || true
    wait "$CLAIM_PID" 2>/dev/null || true
  fi
}

# The watchdog is a ceiling, never the completion mechanism. It only names the
# condition that never became true.
WATCHDOG="${HARNESS_WATCHDOG:-120}"
# A scan pause is the loop cadence, not a fixed wait before an assertion: no
# action fires before its condition is met.
SCAN_PAUSE="${HARNESS_SCAN_PAUSE:-0.2}"

plant() {
  local path="$1"
  mkdir -p "$(dirname "$path")"
  if [ "$#" -gt 1 ]; then
    printf '%s\n' "$2" >"$path"
  else
    : >"$path"
  fi
}

# mutate rewrites a file and moves its modification time, which is what the
# pipeline's reload looks for on the next pass.
mutate() {
  local path="$1" from="$2" to="$3"
  [ -f "$path" ] || fail "mutate: not a file: $path"
  grep -q -- "$from" "$path" || fail "mutate: nothing to replace in $path: $from"
  sed -i "s|$from|$to|" "$path"
  touch "$path"
}

# wait_for matches a file, a store line, or a log line. Without a pattern it
# waits for the file itself.
wait_for() {
  local target="$1" pattern="${2:-}" condition
  if [ -z "$pattern" ]; then
    condition="file $target"
  else
    condition="line matching '$pattern' in $target"
  fi
  local start=$SECONDS
  while true; do
    if [ -f "$target" ] && { [ -z "$pattern" ] || grep -q -- "$pattern" "$target"; }; then
      echo "met: $condition ($((SECONDS - start))s)"
      return 0
    fi
    if [ $((SECONDS - start)) -ge "$WATCHDOG" ]; then
      fail "watchdog expired, condition never met: $condition"
    fi
    sleep "$SCAN_PAUSE"
  done
}

# The handler announces itself through the environment: the wrapper writes the
# error log only for a run it takes as a render, which is a run the claim loop
# launched. The program's own analysis pass is a plain binary call and stays as
# a measurement, not as a handler outcome.
HANDLER="${HARNESS_HANDLER:-}"

start() {
  mkdir -p "$RUNTIME" "$CLAIMS"
  : >"$EXECUTED"
  "$BIN" --config "$CONFIG" process --dormancy "$DORMANCY" >"$RUNTIME/process.out" 2>&1 &
  RUN_PID=$!
  echo "process started (pid $RUN_PID, dormancy $DORMANCY)"
}

stop() {
  [ -n "${RUN_PID:-}" ] || return 0
  [ -z "${STOPPED:-}" ] || return 0
  STOPPED=1
  plant "$STOP_MARK"
  kill -TERM "$RUN_PID" 2>/dev/null || true
  wait "$RUN_PID" 2>/dev/null || true
  echo "process stopped"
}

run_pass() {
  local label="$1"
  "$BIN" --config "$CONFIG" process --once >"$RUNTIME/$label.out" 2>&1 || fail "pass failed: $label"
}

ground_listing() {
  find "$TEST_GROUND" -type f -not -path "$RUNTIME/*" | sort
}

# The quiet pass assertion: once everything is consumed, a further pass must
# create no files, add no store entries, and change nothing. The status file is
# rewritten by every pass, so the comparison covers the listing and the stores.
assert_quiet_pass() {
  local passes="${1:-2}"
  local listing history errors pass
  listing=$(ground_listing)
  history=$(md5sum <"$HISTORY" 2>/dev/null)
  errors=$(md5sum <"$ERR_STORE" 2>/dev/null)
  for ((pass = 1; pass <= passes; pass++)); do
    run_pass "quiet-pass-$pass"
    [ "$listing" = "$(ground_listing)" ] ||
      fail "quiet pass $pass changed the ground listing: $(diff <(echo "$listing") <(ground_listing))"
    [ "$history" = "$(md5sum <"$HISTORY" 2>/dev/null)" ] ||
      fail "quiet pass $pass added entries to the processing history"
    [ "$errors" = "$(md5sum <"$ERR_STORE" 2>/dev/null)" ] ||
      fail "quiet pass $pass added entries to the error store"
    echo "quiet pass $pass: nothing changed"
  done
}

assert_global_invariants() {
  local executed archive name
  [ -f "$EXECUTED" ] || fail "no claim record written: $EXECUTED"
  executed=$(wc -l <"$EXECUTED")
  [ "$executed" -gt 0 ] || fail "the claim loop executed no script"
  archive=$(find "$ARCHIVE" -type f | wc -l)
  [ "$archive" -eq "$executed" ] ||
    fail "the archive holds $archive entries for $executed executed scripts"
  while read -r name; do
    [ -f "$ARCHIVE/$name.sh" ] || fail "executed script did not land in the archive as its own file: $ARCHIVE/$name.sh"
  done <"$EXECUTED"
  [ -z "$(find "$NOTIFICATIONS" -type f)" ] || fail "the notification directory must stay empty"
  echo "global invariants: $executed executed scripts, $archive archive entries, notifications empty"
}

# The record a checker reads is one JSON line, and a field may be a quoted string
# or a bare number, so the value is read as it is written rather than by a pattern
# that can swallow it.
record_field() {
  local line="$1" key="$2"
  awk -v key="$key" '{
    marker = "\"" key "\":"
    at = index($0, marker)
    if (at == 0) exit
    rest = substr($0, at + length(marker))
    if (substr(rest, 1, 1) == "\"") {
      stop = index(substr(rest, 2), "\"")
      print substr(rest, 2, (stop > 0 ? stop - 1 : length(rest) - 1))
    } else {
      stop = match(rest, /[,}]/)
      print (stop > 0 ? substr(rest, 1, stop - 1) : rest)
    }
  }' <<<"$line"
}

measure() {
  ffmpeg -hide_banner -loglevel info -nostats -i "$1" -vf "idet=intl_thres=1.04:prog_thres=1.5" -an -f null - 2>&1 |
    grep 'Multi frame detection'
}

measure_counts() {
  sed -n 's/.*TFF: \+\([0-9]\+\) BFF: \+\([0-9]\+\) Progressive: \+\([0-9]\+\) Undetermined: \+\([0-9]\+\)/\1 \2 \3 \4/p' <<<"$1"
}

corrupted_fixture() {
  local dest="$1" built offset
  built="$(mktemp "${TMPDIR:-/tmp}/corrupt-XXXXXX.mp4")"
  mkdir -p "$(dirname "$dest")"
  ffmpeg -hide_banner -loglevel error -y \
    -f lavfi -i "testsrc2=size=640x360:rate=25" \
    -t 1 -crf 30 -c:v libx264 -pix_fmt yuv420p -movflags +faststart "$built"
  # The header stays readable so the unit is still a media unit with a stream, and
  # the media data past it is bytes no decoder can read, so the render fails with
  # genuine decoder output. Fixed settings keep the shape the same between runs.
  offset=$(grep -abo -m1 'mdat' "$built" | head -n1 | cut -d: -f1)
  [ -n "$offset" ] || fail "the built fixture carries no media data box: $built"
  head -c $((offset + 4)) "$built" >"$dest"
  head -c 4000 /dev/zero | tr '\0' '\377' >>"$dest"
  rm -f "$built"
}
