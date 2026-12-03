#!/usr/bin/env bash
set -uo pipefail

# The render-binary hook the pinned test config points at. It calls the real
# ffmpeg with the arguments the generated script passed, so a healthy render is
# unchanged from production form. On a failing run it writes the error log beside
# the input path, which is the working path the script already reads, then exits
# zero so the script's own post-render chain survives: the sidecar copy, the
# ready marker, the move of the source to done, and its own move to archive.
#
# Every call here is a render: the measurement pass runs on the generator's own
# binary named by the pinned config, so this hook no longer receives it and no
# longer needs the announcement that separated the two roles.

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

REAL_FFMPEG="${HARNESS_REAL_FFMPEG:-$(pinned_value "paths.generator" "ffmpeg_binary")}"
[ -n "$REAL_FFMPEG" ] || fail "the pinned config names no generator binary: $CONFIG"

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

if [ -z "$input" ]; then
  exit "$status"
fi

printf '%s\n' "$captured" >"$input.#err"
exit 0
