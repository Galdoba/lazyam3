#!/usr/bin/env bash
set -uo pipefail

# The render-binary hook the pinned test config points at. It calls the real
# ffmpeg with the arguments the generated script passed, so a healthy render is
# unchanged from production form. On a failing run it writes the error log beside
# the input path, which is the working path the script already reads, then exits
# zero so the script's own post-render chain survives: the sidecar copy, the
# ready marker, the move of the source to done, and its own move to archive.
#
# The error log is written only for a run taken as a render, which is a run the
# claim loop announced through HARNESS_HANDLER. The program's own idet pass calls
# this same binary as a plain measurement, and the handler contract does not
# cover that call: writing there leaves a sidecar inside the source directory,
# and the pass that commits a unit skips a source directory that still holds a
# file, so the unit is never committed.

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

REAL_FFMPEG="${HARNESS_REAL_FFMPEG:-ffmpeg}"

input=""
previous=""
for argument in "$@"; do
  if [ "$previous" = "-i" ]; then
    input="$argument"
    break
  fi
  previous="$argument"
done

captured=$("$REAL_FFMPEG" "$@" 2>&1 >/dev/null)
status=$?
printf '%s\n' "$captured" >&2

if [ "$status" -eq 0 ]; then
  exit 0
fi

if [ -z "$HANDLER" ] || [ -z "$input" ]; then
  exit "$status"
fi

printf '%s\n' "$captured" >"$input.#err"
exit 0
