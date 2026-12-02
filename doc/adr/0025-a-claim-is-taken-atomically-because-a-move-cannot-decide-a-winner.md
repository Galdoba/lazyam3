---
id: "0025-a-claim-is-taken-atomically-because-a-move-cannot-decide-a-winner"
title: "A Claim Is Taken Atomically, Because A Move Cannot Decide A Winner"
description: "The claim loop claims a script by the name recorded in its `.processing` payload through an atomic `mkdir`, then moves the script into the claim and executes from it. `mv -n` was rejected because it reports success without moving anything when the name already exists."
status: accepted
date: "2026-12-03"
scope: testing
---

# A Claim Is Taken Atomically, Because A Move Cannot Decide A Winner

## Context

The pipeline writes the generated script first, then the `.processing` payload that names it. The executor emulator reads each payload, finds the script the payload names in `buffer`, and executes it. Scans repeat, so the same script name can be seen by two scans, and the harness asserts that a script executes exactly once.

The first form of the claim used `mv -n`, which is the obvious way to move a file only if nothing is already there. GNU coreutils reports success for that case: when the destination exists, `mv -n` moves nothing and exits zero. So a scan that lost the race still entered the execute branch and ran a script another scan already held, which is exactly the behavior the harness is asserting.

The order also matters on its own. `bash script` reads the file incrementally, so running the script before moving it means the mover can move a file out from under a reader that is still reading it.

## Decision

The claim is a directory taken with `mkdir`, which is the one operation bash can take atomically. A scan that takes the claim owns the script: it moves the script into the claim directory and executes from the claim. A scan that finds the claim already taken skips it and moves nothing. A payload that does not parse is skipped and retried on the next scan, so a half-written payload is not claimed.

The claim is keyed by the script name recorded in the payload, not by the file the scan happened to find first.

Claim-before-execute is the required order: claim, then move, then run. Never run, then move.

## Rationale

The assertion is about a decision, so the mechanism has to be able to decide. `mkdir` either creates the name or fails, and that single outcome is the winner. A move that reports success on an existing name cannot carry that decision, so the code would have to decide by inspecting state it did not acquire — which is the race the test exists to catch.

Keying on the payload rather than on the directory listing keeps the claim tied to what the pipeline recorded, so a script found in the buffer without a matching payload is not executed by the emulator.

## Consequences

- The claim area holds one directory per claim. The ground wipe deletes files and sweeps empty directories, so the claim area is swept with the source directories (see ADR 0028); a claim left from an earlier run would otherwise be a shape the next run does not plant.
- A claim directory is empty once the script has moved itself into the archive, so the claim area of a finished run is a record of which names were claimed, not of what ran.
- The claim is recorded as a directory rather than a file, so the harness reads it as claim state and the ground listing does not mix it with pipeline artifacts.
- A claim taken but never executed is not exercised here. That behavior is deferred in `doc/backlog.md`, together with the concurrent-claim race scenario.

## Options

- **`mv -n` as the claim.** Rejected: exit status is not a claim decision, and the loser would execute a script the winner already holds.
- **Check the destination, then move.** Rejected: check-then-move is not atomic, so two scans can both pass the check and one of them is wrong.
- **`flock` on the claim name.** Rejected: an extra dependency for a decision that `mkdir` already makes atomically.
- **Execute from `buffer` and move the script afterwards.** Rejected: bash reads a script incrementally, so the move can pull the file out from under a reader still reading it.
