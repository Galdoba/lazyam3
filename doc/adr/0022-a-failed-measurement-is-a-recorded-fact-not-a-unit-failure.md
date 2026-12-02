---
id: "0022-a-failed-measurement-is-a-recorded-fact-not-a-unit-failure"
title: "A Failed Measurement Is A Recorded Fact, Not A Unit Failure"
description: "An interlace measurement that could not be taken does not fail the unit. The unit is still processed, the filter decision is made as if no evidence existed, and the absence of a measurement is recorded as data with its reason."
status: accepted
date: "2026-12-01"
scope: cross-package
---

# A Failed Measurement Is A Recorded Fact, Not A Unit Failure

## Context

The interlace measurement is evidence for one decision: whether the generated script adds the deinterlace filter. A measurement pass can produce no evidence at all — the run decoded no frames, produced no report, or decided too few frames to be trustworthy. The pre-existing analysis package reported such a run as a score of `0` with no error, which made "no evidence" indistinguishable from "measured as zero percent", and a zero is a measurement that can be compared against a threshold.

The pipeline's error handling counts a unit that returns an error as failed. So the question was what happens to a unit whose measurement cannot be taken: fail the unit, or keep processing it.

## Decision

**A run that produced no measurement is an error in the analysis package, and the producer turns that error into data.** The confidence guard, which was a silent zero, is a sentinel error alongside the no-report and zero-frames outcomes. Error presence is the marker that no measurement exists. The producer does not return it: the unit is measured, the fact is carried with its reason, and the unit is counted as processed.

**A fact with no measurement behind it decides no filter.** The decision rule compares a measured share against the configured threshold, inclusive so a measurement equal to the threshold fires. An unmeasured fact decides the same as a measurement below the threshold, because there is no evidence to act on.

**The absence of a measurement is recorded, not dropped.** The processing payload written at build carries the file the pass measured, the measured share, the decided and processed frame counts, and the decision, plus the reason when no measurement exists. The record committed when the completion signal is consumed keeps that reason, so a reader can tell an unmeasured render apart from a render measured as zero.

**The measurement is not kept between runs.** The same content encountered again is analyzed again, in the same process or after a restart. Only the record survives, through the payload on disk, not through per-unit state in memory.

**Logging levels follow the existing convention.** A failed analysis is a warning naming the file and the reason, like a probe failure, because the unit was still processed. A missing analysis binary is systemic and would otherwise repeat once per file, so it is resolved at startup and reported once as an error, by analogy with the mandatory writable paths of ADR 0018.

## Rationale

Failing a unit for missing evidence would make the analysis an authority the pipeline must obey even when it has nothing to say. The unit's other facts are complete; only this one measurement is absent, and the decision has a defined answer for absence. Keeping the failure as data means the pipeline's unit accounting stays about units that could not be processed, and a measurement failure stays an ordinary observation.

Separating "no evidence" from "measured zero" is what makes the rule honest. A zero can legitimately decide no filter for progressive content; a guard failure says the pass could not say anything at all. Collapsing them into one number would have produced records that read as measurements and decisions that no evidence supports.

The alternative — returning the analysis error so the unit is counted as failed — was rejected: it contradicts the rule that missing evidence does not fail a unit, and it would log the fate of a single element at error level, which no other path in this codebase does.

## Consequences

- A pass over content it cannot classify produces warnings naming files, not unit failures, so unit totals do not move when the analysis is unlucky.
- Every record answers the question "was this file measured", and an unmeasured one names why.
- Startup fails when the analysis binary is missing, so a misconfiguration is reported once rather than once per file.
- Coverage for the analysis package includes the failure outcomes, because a failure is now an observable outcome rather than a value returned by a guard.
- A unit with more than one video stream is still an anomaly left to the validation change ADR 0020 reserves; the measurement covers the one video stream the unit is built from.

## Options

- **Report a below-confidence run as a score of zero.** Rejected: it makes no evidence indistinguishable from a measurement, so the record and the decision would both read as if the pass had said something.
- **Return the analysis error and count the unit as failed.** Rejected: it fails a unit for missing evidence, which the chosen rule says does not happen, and it would put a single element's outcome at error level.
- **Keep a `measured` flag on the fact.** Rejected: the reason field already carries the whole state — an empty reason is a measurement, a non-empty reason is the absence of one — and a flag that duplicates it is a second source of truth.
- **Cache measurement results between runs.** Rejected: the store is append-only JSONL with no lookup, and a cache would let stale evidence decide a later unit.
- **Record the decision as a spec requirement.** Kept as a spec requirement as well, since the behavior is observable: the unit totals, the log level, and the shape of the record all follow from it.
