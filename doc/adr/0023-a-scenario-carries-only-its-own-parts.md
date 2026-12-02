---
id: "0023-a-scenario-carries-only-its-own-parts"
title: "A Scenario Carries Only Its Own Parts"
description: "The live-test harness keeps the run mechanics in one orchestrator and shared primitives, while a scenario is a generator, an optional in-run program, and a checker found by naming convention. Adding a scenario edits nothing shared."
status: accepted
date: "2026-12-03"
scope: testing
---

# A Scenario Carries Only Its Own Parts

## Context

Three live-test scripts re-implemented the same skeleton: ground preparation, build, plant, executor simulation, consumption, tree print. Only the planted units and the assertions differed, so every new scenario meant editing a hand-maintained run list inside a script that already contained the whole run.

The harness (change `live-test-unification`) had to decide where a scenario's boundary is.

## Decision

The orchestrator (`scripts/harness.sh`) owns the phases and nothing else: prepare the ground, build once, check infrastructure, run every generator, start one continuous process, run every in-run program, stop, consume, assert the quiet passes and the global invariants, run every checker, print the ground.

A scenario is only its unique parts, discovered by glob under `scripts/scenarios/`:

- `<name>.gen.sh` — plants its own units,
- `<name>.program.sh` — optional in-run action that fires after its own wait condition,
- `<name>.check.sh` — assertions scoped to its own units, plus the trail it prints.

Shared behavior lives in `scripts/lib.sh` as primitives (`plant`, `mutate`, `wait_for`, `start`/`stop`, `fail`, the run lock, the exit cleanup, the quiet-pass and global-invariant assertions). A scenario sources `lib.sh` and calls them; it never re-implements a phase.

## Rationale

Scenarios stay executable files rather than rows in a data-driven table because what they assert is not tabular: a checker reads a trail with the eye, compares a re-measured frame against a deinterlaced one, and distinguishes a degraded outcome logged at warning level from one logged at error level. A table over such checks would be a worse language than bash, and a table plus escape hatches back into bash would be two languages.

Keeping the mechanics in one place is what makes the convention worth having: a scenario that duplicates a phase is the same problem the three scripts had, and a glob is enough to find a scenario, so discovery needs no registry to maintain.

## Consequences

- A scenario cannot run on its own; it runs inside the orchestrator, which is the point of one ground and one build.
- The scenario name is derived from the file name, so renaming a file renames the scenario in the output.
- A checker that asserts a unit it did not plant is a defect: it makes one scenario's expectations depend on another's fixtures. Global invariants are the exception and are asserted for the whole ground.
- An assertion guarded by a condition that can be false is not an assertion, because it passes when the thing it was meant to check is absent. A checker asserts, or it names what it could not find.
- Adding a scenario is additive only. Nothing in the orchestrator, `lib.sh`, or another scenario changes.

## Options

- **Data-driven scenario table.** Rejected: the assertions read output visually and compare measurements, so the table would need an escape hatch into bash for every scenario, which is the same code with an extra layer.
- **Each scenario copies the run mechanics.** Rejected: that is the state the change removed, and it means every new scenario is a diff to shared code.
- **Scenario as a function library called by the orchestrator.** Rejected: a scenario then cannot be run, printed, or read as a file, and the trail a checker prints is the artifact the harness is read through.
