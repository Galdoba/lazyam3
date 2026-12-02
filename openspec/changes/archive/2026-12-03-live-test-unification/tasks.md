# Tasks

## 1. Harness core primitives

- [x] 1.1 Create `scripts/lib.sh` with the four primitives (`plant`, `start`/`stop`, `wait_for`, `mutate`) and `fail`, where `wait_for` matches a file, a store line, or a log line and carries the watchdog that names the unmet condition; verify with `scripts/test_lib.sh`, which plants a file, mutates it, fails a deliberately unmet condition through the watchdog, reports a met one, and takes the run lock against its own ground
- [x] 1.2 Add the run lockfile so a second run refuses to start against the fixed ground; verify by launching the harness twice concurrently and observing the second refuses
- [x] 1.3 Keep `test_ground.sh` as the ground step called by the orchestrator; verify by running the orchestrator against a ground where an executor path is a regular file and observing the loud failure the shared step already gives

## 2. Executor emulator

- [x] 2.1 Write the render-binary hook wrapper: calls real ffmpeg, on failure writes the error log beside the input path and exits zero so the script chain survives; verify by rendering a corrupted fixture through the wrapper and observing the sidecar plus exit zero, and by a clean render passing through unchanged
- [x] 2.2 Write the claim loop: parse each `.processing` payload, take the claim for the script named by the payload with an atomic `mkdir`, move the script into the claim, execute from it, skip a claim already taken and skip unparseable payloads until the next scan, exit when the process is stopped and nothing is pending; verify by feeding it a half-written payload (skipped, then claimed after it parses) and by observing each claimed script land in the archive as its own file
- [x] 2.3 Unit-test the emulator behaviors (wrapper failure contract, payload-gate skip, claim winner decision) as a shell test runnable without a full pipeline; verify it passes

## 3. Pinned test configuration

- [x] 3.1 Add the pinned config as a copy of the existing config with `ffmpeg_binary` pointing at the wrapper and executor paths inside the test ground; verify by running the harness on a clean environment and observing all outputs land inside the ground

## 4. Orchestrator

- [x] 4.1 Implement the single entry script: ground preparation, one build, infrastructure check with SKIP semantics, generator phase, one continuous process, scenario discovery by naming convention, condition-based stop, final file listing; verify by running the harness with one migrated scenario present and observing a full single-build run
- [x] 4.2 Add the quiet-pass assertion — after everything is consumed, two trailing passes must change nothing, checked by comparing the ground listing and store entries; verify by planting a duplicate-completion condition that would re-commit and observing the assertion holds against a normal run
- [x] 4.3 Rewrite the AGENTS.md live-test section for the harness and scenario layout; verify the documented entry script and file naming match the actual scripts as written

## 5. Scenario migration

- [x] 5.1 Convert `live_test_interlace.sh` into the interlace scenario trio (gen: pool fixture plus the control unit; check: scoped asserts, log-level check, re-measurement, trail); verify the scenario passes inside a full harness run
- [x] 5.2 Convert `live_test_2.sh` into the error scenario trio (gen: corrupted fixture replaces planted strings; check: error store entry carries genuine error text, target copy, ready marker, scoped to its own units, global invariants kept); verify the scenario passes inside a full harness run
- [x] 5.3 Convert `live_test.sh` into the pool scenario trio (gen: pool copy; program: mutate metadata after its wait condition; check: filter decision scoped to the interlaced unit, hot-reload log line, trail); verify the scenario passes inside a full harness run, with no fixed sleeps in the program
- [x] 5.4 Remove the three old live-test scripts; verify the gate runs only through the harness

## 6. Integration

- [x] 6.1 Rewrite `full_test.sh` so the live step is a single harness call, keeping build/vet/test/lint and SKIP-vs-pass reporting; verify `./scripts/full_test.sh` reports PASS on a machine with ffmpeg and SKIP on one without
- [x] 6.2 Run the full gate end to end; verify every scenario's trail prints and the quiet-pass assertion holds

## Workflow follow-up

- Verify the change against its specs before archiving (`openspec verify-change`).
- Archive the change after the project's review requirements are satisfied.
