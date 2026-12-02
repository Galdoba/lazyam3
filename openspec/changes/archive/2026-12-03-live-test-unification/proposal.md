# Proposal

## Why

The three live tests each re-implement the same run mechanics — ground reset, build, fixture planting, executor simulation, consumption passes, file-tree print — and differ only in scenario and assertions. Adding a new scenario means copying the whole skeleton, and the gate keeps a hand-maintained list plus an implicit ordering dependency (the main pool pass runs last so the ground still holds its trail). Unification turns a scenario into just its unique parts and makes new tests cheap to add.

## What Changes

- One orchestrator script replaces the three independent live runs: it cleans the test ground, builds once, checks infrastructure, runs generator scripts, runs a single continuous lazyam3 pass loop, and stops it when all scenario conditions are met (timeout only as a watchdog).
- An executor-emulator module implements the real handler contract: claim a generated script through its parsed `.processing` payload, execute it, and on a failed render write the error log beside the source and exit zero so the script's post-render chain survives.
- Error-log scenarios move from planted fixed strings to a self-failing corrupted fixture asserted through genuine error output.
- Assertions become scoped per unit owned by each checker; exact global counts are dropped, global invariants (one archive entry per executed script, notifications stay empty, quiet passes produce nothing) are kept.
- A quiet-pass assertion is added: after everything is consumed, further passes must change nothing.
- A pinned test config is added, starting as a copy of the existing config, with `ffmpeg_binary` pointing at the wrapper-emulator and executor paths pointing at the test ground.
- **BREAKING** for the live-test scripts themselves: `live_test.sh`, `live_test_2.sh`, and `live_test_interlace.sh` are replaced by scenario files (generator + optional in-run program + checker) under the unified harness; `full_test.sh` calls the harness as its live step.

Out of scope (recorded in `doc/backlog.md`): atomic publish of generated scripts, multi-executor instances, concurrent-claim race tests, claimed-but-abandoned behavior.

## Capabilities

### New Capabilities
- `live-test-harness`: what the unified live-test harness guarantees — single ground, single build, generator/checker scenario shape, the executor-emulator contract, filesystem-based synchronization without sleeps, scoped assertions, quiet-pass idempotency, and the skip semantics when the analysis binary is missing.

### Modified Capabilities
- None. No production behavior changes; the pipeline, script generation, execution signals, and interlace detection specs stand as-is. The harness exercises them through the handler contract already defined in `execution-signals`.

## Impact

- `scripts/`: the three live-test scripts are replaced; `test_ground.sh` stays as the ground step; a harness entry script, executor emulator, wrapper, scenario files, and the pinned test config are added.
- `full_test.sh` becomes a thin gate calling the harness; its SKIP/pass reporting semantics stay.
- `AGENTS.md` live-test section needs a rewrite to describe the harness and scenario layout.
- No Go code changes; no new Go dependencies.
