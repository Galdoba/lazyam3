---
id: "0028-a-shared-fixed-ground-needs-an-atomic-lock-and-a-put-down-on-every-exit"
title: "A Shared Fixed Ground Needs An Atomic Lock And A Put-Down On Every Exit"
description: "The live-test ground is one fixed path read by the eye, so one run at a time is enforced by a lock taken atomically with mkdir, every exit path stops the process and the claim loop, and the wipe sweeps directories as well as files so each run starts from the same shape."
status: accepted
date: "2026-12-03"
scope: testing
---

# A Shared Fixed Ground Needs An Atomic Lock And A Put-Down On Every Exit

## Context

The ground is a single fixed path, not a temp directory. Trails are read visually and the final listing is the artifact the run is understood through, so a per-run temp directory would make each run a different picture and nothing would be comparable between runs. That makes the ground shared state, and shared state needs rules about who may be in it and when it is left clean.

lazyam3 never creates the executor directories, because ADR 0018 refuses to build paths on the operator's behalf, so the ground must already hold them as directories. A generated script ends by moving itself into the archive; against a ground where that path is a regular file, the move renames the script onto the shared entry and a whole run collapses into one file.

## Decision

The run lock is a directory inside the ground, taken atomically with `mkdir`. A second run against the fixed ground is refused rather than allowed to corrupt the first, and the lock survives the ground wipe so a run that is still in progress is visible to the next one.

Every exit path puts the ground down. The process and the claim loop are reaped when the run ends, including a run that ends on an unmet condition. A run that leaves a live process behind keeps working against the ground the next run plants into, which makes one run's failure another run's data.

The wipe deletes files and then sweeps empty directories under the source area, the visual area, and the claim area. A source directory left by an earlier run is a unit the next run does not plant, and a claim is a directory, so an empty claim from an earlier run is a shape the next run does not plant either. The executor directories and the lock stay.

The ground step checks each executor path and fails loudly on one that is not a directory, instead of letting a run overwrite a shared entry.

## Rationale

A lock has to decide something, and `mkdir` is the only operation here that decides atomically. A lockfile cannot: writing to a name that already exists does not tell you whether you took it.

The put-down rule is what makes the fixed ground safe to share across runs. Without it the failure mode is not a wrong assertion but a process still acting on files the next run planted, which produces results no checker can attribute to its own scenario.

Sweeping directories is the same reasoning as deleting files: the ground is read as a shape, so a shape that survives from run to run is a difference the run did not create.

## Consequences

- A concurrent run is refused, so the harness reports it as a refusal rather than attempting it. A concurrent-claim race is not exercised; it sits in `doc/backlog.md` as its own future scenario.
- The claim area is cleared at the start of a run, so the claim directories in a finished run are the claims of that run only.
- The ground must be prepared before anything runs, and a missing executor directory is created by the ground step rather than by the program, which is the boundary ADR 0018 draws.
- A run is not comparable by bytes between machines, only by shape and by the properties the checkers assert (see ADR 0027).

## Options

- **A lockfile.** Rejected: it cannot decide a winner, and the surviving run's file is content rather than a claim.
- **A per-run temp ground.** Rejected: the ground is read by the eye, so comparability across runs is the point, and a fresh directory each run removes it.
- **Put the ground down only on a clean exit.** Rejected: a run that fails a condition otherwise leaves a live process working against the next run's ground.
- **Leave empty directories in place.** Rejected: a leftover directory is a unit the next run did not plant, and it changes what the listing shows.
