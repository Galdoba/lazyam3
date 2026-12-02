---
id: "0027-committed-fixtures-carry-facts-generated-files-carry-conditions"
title: "Committed Fixtures Carry Facts, Generated Files Carry Conditions"
description: "The live-test fixtures stay committed because they carry facts a generator cannot produce. Only files whose content is a condition are built per run, and the assertions read properties rather than bytes, because output bytes are stable only within one pinned toolchain."
status: accepted
date: "2026-12-03"
scope: testing
---

# Committed Fixtures Carry Facts, Generated Files Carry Conditions

## Context

The pool fixtures in `testdata/synthetic/` are committed, and the harness copies them into the ground. Two other files are built at run time: a same-shape picture the classifier cannot decide, and a media file whose header reads while its media data does not. The question raised was whether to generate every fixture on every run so the suite is invariant.

Two measurements settled it. Byte-for-byte output from the encoder is stable between runs of the same build, but not across machines: the encoder writes its own version string into the file, and libx264's default thread count follows the CPU count, which changes the bytes. And several committed fixtures carry content no generator can produce — a unit with six real audio streams, an embedded subtitle stream, and five fixtures that are the same real capture copied under different names, which is what makes them a naming-grammar set rather than an approximation of one.

## Decision

Fixtures that carry facts stay committed. A file is generated per run only when its content is the condition being asserted: a picture that cannot be decided, and data that cannot be decoded.

Assertions read properties, not bytes: the measured share against the threshold, the filter the script chose, where the artifacts landed. Byte equality is not asserted anywhere in the suite.

The generator for a committed fixture stays in the repository as the provenance record and the rebuild path, and it asserts its own measurement against the threshold when it builds. Fixed rate and encoder settings keep the measured property stable; they do not make the bytes stable across toolchains, and the suite does not claim that they do.

If byte-level provenance is ever needed, the way to get it is a manifest recording the generator command, the toolchain version, the hash, and the expected measured share, with the generator verifying instead of skipping, and three honest outcomes: unchanged, toolchain differs, or measurement below threshold. That is not what the suite asserts today.

## Rationale

A generated approximation turns an assertion into a check against whatever the generator happened to produce, which is the same failure the harness already guards against on the error side: the error store is filled by genuine decoder output rather than by a planted string (ADR 0016, and the measurement decision in ADR 0022). A fixture that carries a fact is evidence; a fixture that carries a formula is an assumption.

Property assertions are also what makes the suite invariant in the way that matters. They hold across toolchains, so a run on a machine with a different ffmpeg build tests the same behavior. Byte assertions would make the suite fail on any toolchain upgrade, which reports the toolchain rather than the program.

Generating every fixture would additionally make the whole suite depend on the decoder binary. A machine without it currently skips the part that needs it and still runs the part that does not; generating everything would skip everything.

## Consequences

- The pool is a set of known inputs with known facts, so a checker's expectation is a fact about the fixture and not a restatement of the generator.
- The two condition fixtures are rebuilt every run and are not committed, which is why the ground wipe sweeps their directories (see ADR 0028).
- The committed interlaced fixture can drift from its generator on a different toolchain. That is accepted, and it is why the checker asserts the measured share against the threshold instead of a hash.
- Any future hash check has to record the toolchain it was produced with, or a difference is indistinguishable from a regression.

## Options

- **Generate every fixture on every run.** Rejected: facts cannot be generated, byte stability needs a pinned toolchain, and the suite would depend on the decoder for files that do not need it.
- **Content-addressed manifest with a pinned toolchain.** Deferred: the right instrument if byte provenance is required, and recorded in `doc/backlog.md` as not needed while the assertions are property-based.
- **Golden-file testing with an update flag for the media fixtures.** Rejected: the pattern fits text artifacts, which the suite already stores as golden files under `testdata/examples/`, and an update flag on media files would let a run overwrite the evidence it is asserting against.
