---
id: "0026-the-emulator-is-the-render-hook-not-a-faked-executor"
title: "The Emulator Is The Render Hook, Not A Faked Executor"
description: "The live test exercises the handler contract through the configured render binary itself: the hook calls the real decoder, writes the error log beside the input on a failed run, and exits zero so the script's own post-render chain survives. The sidecar is written for a render call, which the split binary settings make the only call the hook receives."
status: accepted
date: "2026-12-03"
scope: testing
---

# The Emulator Is The Render Hook, Not A Faked Executor

## Context

A generated script chains the render, the copy of the error log, the ready marker, the move of the source, and its own move into the archive, under `set -o errexit`. Under that chain a failed render produces no signals at all: the script stops at the render, so the ready marker, the sidecar copy, and the archive entry never happen. The handler contract is therefore that the render binary writes the error log beside the source in the working directory and exits zero (ADR 0015), which is what puts the error store entry in the position ADR 0016 requires.

Testing that contract needs a binary that behaves like the handler. The obvious shape is a module that fakes the whole executor — writes the sidecar, copies it, touches the ready marker. The harness rejects that shape.

## Decision

The emulator is the render binary the pinned test configuration points at. It calls the real decoder with the arguments the script passed, so a healthy render is unchanged from production form. On a failing run it writes the error log beside the input path — the `-i` argument already carries the working path the script reads — and exits zero, so the script's own post-render chain runs and the artifacts are produced by the script itself.

The error log is written only for a run taken as a render. A render is a run the claim loop announces through `HARNESS_HANDLER`. That gate is not cosmetic: the same binary is also the analysis binary the program calls for its own measurement pass (ADR 0022), and the handler contract does not cover a plain measurement call. A sidecar written during that pass sits inside the source directory, and a pass that commits a unit skips a source directory that still holds a file, so the unit is never committed and the assertion would be checking a state the harness itself caused. The gate was needed only while one setting named both roles; change `split-ffmpeg-binary-settings` gives the measurement pass its own setting, so every call the hook receives is a render and the gate is dropped. The reason it existed stands as the reason a hook must not write a sidecar for a call it did not take as a render.

The claim loop is a second, separate part: it reads payloads, takes the claim, and executes from it. It does not write artifacts.

## Rationale

A faked executor makes the requirement untestable. If the test writes the sidecar and copies it, the assertion checks a file the test wrote, not a file the handler produced, and the chain under `set -o errexit` is never exercised. It also duplicates template logic that drifts from the real generator.

Exercising the contract through the configured hook means every artifact in the ground came from the program: the render, the ready marker, the sidecar copy, the archive entry, and the error store entry carrying genuine decoder output rather than a planted string.

## Consequences

- One setting naming both roles is what made the announcement the only thing separating them. Change `split-ffmpeg-binary-settings` supersedes that for the harness: the measurement pass runs on the generator's own setting, the hook receives render calls only, and both the gate and its no-announcement assertion are dropped. What remains asserted is routing, that an archived script carries the script-side name while the generator setting names a different program.
- Because the error text is genuine decoder output, it is less stable than a planted string. Assertions match a substring of it, and the fixture that fails is built with fixed settings so its shape is the same between runs.
- The wrapper's failure contract can be checked without a pipeline run, which is what `scripts/test_emulator.sh` does against its own ground.
- A run that fails for a reason other than the fixture it was planted with is still reported through the same chain, so the error store can fill from an unexpected failure. That is the behavior, not an exception to it.

## Options

- **A module faking the whole executor.** Rejected: the assertion would check a file the test wrote, and the `errexit` chain would never run.
- **Write the sidecar for any failing call, announced or not.** Rejected: the measurement pass would leave a sidecar inside a source directory, which blocks the commit of that unit. With the measurement pass on its own setting the hook takes no such call, so the risk is gone rather than managed by an announcement.
- **Use the real production binary and expect it to behave as the handler.** Rejected: the production binary reports a failed render as a failed run, which is correct for production and stops the chain, so the contract under test would have to be simulated somewhere else.
