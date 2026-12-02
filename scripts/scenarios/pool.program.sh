#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# The reload only happens inside the continuous loop, so this runs while the
# process is up: wait for a pass to complete, change the catalog, then wait for
# the pass that picks the change up.

wait_for "$STATUS"
mutate "$TEST_GROUND/metadata.json" '"ageRestrictions": 18' '"ageRestrictions": 17'
wait_for "$LOG" "metadata reloaded"
