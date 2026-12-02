# Design

## Context

Three live runs re-implement the same skeleton (ground, build, plant, executor simulation, consumption, tree print); only scenarios and assertions differ. Two facts from the code shape the unified design: `Reload()` only runs inside the continuous `Run()` loop (`internal/app/pipeline/pipeline.go:109`), so hot-reload requires one live process; and the generated script chains `ffmpeg && copy && ready` under `set -o errexit`, so a failed render produces no signals unless the handler writes the error log and exits zero. The pipeline writes the script first, then the `.processing` payload (pipeline.go:370).

See proposal.md for motivation.

## Goals / Non-Goals

**Goals:**
- One orchestrator, one ground, one build, one continuous process per run.
- A scenario is only its unique parts: generator, optional in-run program, checker.
- The executor-emulator exercises the production handler contract, not a simulation of it.

**Non-Goals:**
- Multi-executor instances, concurrent-claim race tests, atomic publish (deferred in `doc/backlog.md`), claimed-but-abandoned behavior, run-by-capability selection.

## Decisions

**Bash, no DSL.** Assertions are scoped, read trails with the eye, and compare re-measured frames; a data-driven scenario table would be a worse language than bash. Scenarios stay executable files.

**Scenario convention.** `scripts/scenarios/<name>.gen.sh` (plant), optional `<name>.program.sh` (in-run actions), `<name>.check.sh` (scoped asserts + trail print). The orchestrator discovers them by glob; adding a scenario edits nothing shared. The four primitives live in a shared `lib.sh`: `plant`, `start/stop`, `wait_for`, `mutate` — `wait_for` matches a file, a store line, or a log line and carries the watchdog. `mutate` is needed today only by the hot-reload scenario. `lib.sh` also holds the run lock and the exit cleanup, so the orchestrator only stacks the phases.

**Continuous process, stop by conditions.** The orchestrator starts one continuous process (small dormancy), helpers exit on their own exit conditions, and the process is stopped by signal only after all checkers' conditions are met. Fixed timeout is watchdog only. Alternative rejected: fixed-time kill — reintroduces the `sleep 2` flakiness the current hot-reload demo has.

**Emulator as the render-binary hook wrapper.** The wrapper calls real ffmpeg; on failure it writes the error log beside the input (the `-i` argument already carries the working path), then exits zero so the script's own post-render chain runs. The error log is written only for a run taken as a render, which is a run the claim loop announces through `HARNESS_HANDLER`: the same binary is the analysis binary the program calls for its own idet pass, and a sidecar written during that pass sits inside a source directory the pass must commit, so the unit is never committed. A tiny claim loop runs the scripts: parse `.processing`, claim the named script with an atomic `mkdir`, move it into the claim, execute, skip unparseable payloads. The claim cannot be decided by `mv -n`, because that reports success without moving anything when the name already exists, so the loser would run a script another scan already holds. Rejected alternative — one module faking the whole executor: it would write and copy the sidecar itself, making the sidecar-copy requirement untestable (the assertion would check a file the test wrote) and duplicating template logic that drifts.

**Error scenario via corrupted fixture.** A generator plants a deliberately corrupted media file; the genuine render failure through the wrapper produces the error-store entry. Assertions match a substring of genuine output, not a planted string. The fixture's encoder settings stay fixed so behavior is stable between runs.

**Scoped assertions, fixed ground.** Each checker asserts only its own units. Global invariants stay global: archive one-entry-per-executed-script, notifications empty, quiet passes change nothing (asserted by comparing the ground file listing after a trailing pass). The ground path stays fixed because trails are read visually; a run lock taken with `mkdir` enforces one run at a time.

**Pinned test config.** A copy of the existing config pinned in the repo, with `ffmpeg_binary` pointing at the wrapper and executor paths at the test ground. Full gate (`full_test.sh`) stays the shell entry for unit tests and lint and calls the harness as its live step, keeping its SKIP semantics.

## Risks / Tradeoffs

- Claim loop and pass loop run concurrently → all synchronization is condition-based; no action fires before its wait condition.
- Genuine error output text is less stable than a planted string → assert by substring; fixture build settings fixed.
- Watchdog expiry under loaded CI → watchdogs generous; a watchdog timeout names the unmet condition rather than silently passing.
- Shared fixed ground → a run lock directory taken atomically with `mkdir`; a second run refuses to start rather than corrupting the first. Because the ground is shared, every exit path has to put it down: a run that ends on an unmet condition must still stop the process and the claim loop, otherwise a live process keeps working against the ground the next run plants into.
- `bash script` reads incrementally, so claim-before-execute must be atomic-claim-then-move-then-run, never run-then-move.

## Migration Plan

1. Convert each existing live test into a scenario trio (gen/program/check) under the convention.
2. Add `lib.sh` primitives, the wrapper, the claim loop, the pinned config, the orchestrator, and the run lock.
3. Rewrite `full_test.sh` to call the orchestrator as the live step.
4. Remove the three old live-test scripts; `test_ground.sh` and `gen_interlaced_fixture.sh` remain, called as generators.
5. Rewrite the AGENTS.md live-test section to describe the harness and scenario layout.

Rollback: old scripts remain in git history; the gate can point back to them if the harness regresses.

## Open Questions

- How many trailing passes the quiet-cycle assertion should run (2 is enough; the exact count is a tasks-level choice).
