---
id: "0024-condition-based-completion-and-the-watchdog-as-ceiling"
title: "Condition-Based Completion, With The Watchdog As A Ceiling"
description: "The harness runs one continuous process and ends it by signal only after every scenario's observable condition is met. A fixed timeout names an unmet condition and never becomes the completion mechanism, so no scenario uses a sleep."
status: accepted
date: "2026-12-03"
scope: testing
---

# Condition-Based Completion, With The Watchdog As A Ceiling

## Context

The hot-reload behavior the live test demonstrates is only reachable inside the continuous pass loop: `Reload()` is called from `Run()` (`internal/app/pipeline/pipeline.go`), so a single-shot pass cannot show a catalog being reloaded after a change. The earlier script dealt with this by sleeping for a fixed time after starting the process, which is the flakiness the harness was meant to remove.

The same problem appears on the executor side: the claim loop scans at a cadence, and a script, a payload, a render, and a record appear in that order with no fixed spacing.

## Decision

One continuous process runs for the whole run. Every scenario states the condition it is waiting for, and the condition is observable: a file in the ground, a line in a store, or a line in the log. `wait_for` matches one of those three and carries a watchdog.

The watchdog is a ceiling, not the mechanism that ends the run. Its only job is to name a condition that never became true, so a run that fails does so with the condition printed rather than with a timeout that looks like a pass. Helper loops exit on their own exit conditions — the claim loop exits once the process is stopped and nothing is pending.

The process is stopped by signal only after every scenario's condition is met. In-run programs fire after their own wait condition, which is what lets a mutation be seen by a later pass of the same process rather than by a second process.

No scenario file contains a `sleep`. The scan cadence inside the loops (`SCAN_PAUSE`) is a loop interval, not a wait for a condition.

## Rationale

A fixed-time kill reintroduces the flakiness the harness exists to remove: it passes when the machine is fast and fails when it is slow, and a pass bought with a sleep asserts nothing about the mechanism. Asserting on an observable condition makes the assertion the same thing the operator would read in the ground, and naming the unmet condition keeps a failure legible without a transcript.

Keeping the watchdog as a ceiling also keeps the two roles from mixing. A timeout that can pass a run is a completion mechanism; the harness has exactly one, and it is the condition.

## Consequences

- A run is only as long as the work takes, so a loaded machine is not penalized by a short fixed window; watchdogs are set generously.
- A run that ends on an unmet condition must still stop the process and the claim loop, otherwise a live process keeps working against the ground the next run plants into. Every exit path puts the ground down (see ADR 0028).
- A scenario that needs an in-run action must state its own condition, because the action can only fire after that condition inside the continuous loop.
- The condition a checker waits for and the condition it asserts are the same observable thing, so a checker cannot pass on a state the process never produced.

## Options

- **Fixed-time kill of the process.** Rejected: reintroduces the fixed sleep and its flakiness, and a pass would not prove the reload happened inside the continuous loop.
- **Separate process per scenario.** Rejected: `Reload()` only runs inside `Run()`, so hot reload needs one live process, and separate processes would compete for the same fixed ground.
- **Watchdog that reports a timeout as a pass-with-warning.** Rejected: a silent pass on an unmet condition is the failure mode the harness was built to eliminate.
