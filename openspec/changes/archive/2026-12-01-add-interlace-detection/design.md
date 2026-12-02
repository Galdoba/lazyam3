# Design

## Context

See proposal.md for motivation. Current state that shapes the approach:

- The filter decision is a boolean read from parsed stream data: `internal/domain/ingest/parse.go:159` sets `Stream.Interlaced` from the `field_order` tag, `internal/domain/script/audio.go:86` collects it, and `audio.go:78` renders the filter string for the template placeholder `yadif`.
- `processUnit` (`internal/app/pipeline/pipeline.go:318`) runs ingest, metadata lookup, script config, file prep, script build, and writes the processing artifact. The processing payload is written by the pipeline itself (`pipeline.go:384`), and the generated script only renames the processing marker to the done marker (`internal/domain/script/script.go:283`), so the payload the pipeline reads back at consumption is the payload it wrote at build.
- Ports live in the domain and are implemented in infrastructure (`ingest.Organizer`, `metadata.ProductRepository`, `script.Renderer`). External tool runners live in infrastructure (`internal/infra/fso/ffprobe.go`).
- `internal/infra/persistence/jsonstore` is append-only JSONL with no lookup, so it can carry a record but cannot serve as a cache.
- `internal/infra/cache` is a thread-safe in-memory key-value container, exposed through `AppModules.Cache()` and called by nothing yet.
- Logging convention in this codebase: `Error` is used only in the command layer for conditions that threaten the run itself (`cmd_process.go`), and `Warn` is used for a single element handled with a degraded outcome while the pass continues (`app/ingest/ingest.go:47`, metadata lookup with fallback, store write failure, sidecar read failure).
- The copied package (`github.com/Galdoba/scripts/interlace_detect/idet`) reports a measurement and deliberately makes no decision, and its constants name the classifier's per-frame thresholds (`InterlaceThreshold = 1.04`, `ProgressiveThreshold = 1.5`), which are not the policy threshold. It parses the `Multi frame detection` line only, and its failure outcomes are errors: no report, zero frames, an unparseable count, a cancelled or failed run.
- The same package's confidence rule (`ConfidenceShare = 0.5` of processed frames, `DefaultTimeout = 5 * time.Minute`) is not an error today: `counts.score()` returns `0` for a run below the confidence share, which is the same value a file fully decided as progressive produces. The move changes that, so error presence becomes the marker that a measurement exists.

## Goals / Non-Goals

**Goals:**

- One representation of the measurement, carried by the unit model, so no second copy of the same fact can disagree with it.
- Keep the decision pure and separate from the measurement.
- Move the measurement from the unit's model into the record without holding it in memory between passes.

**Non-Goals:**

- No sampling or partial decode. The measurement covers whole files as the copied package defines it.
- No new storage shape with lookup, no cache that survives a restart, and no cache at all.
- No fixture files carried in the repository: the tests generate what they need and remove it.
- No change to how the filter orders itself against the hardsub filter.
- No per-file decision for units holding several media files; the media file the unit is built from decides for the unit, and that file is `unit.Filenames[0]` as `sortUnitFiles` orders it (video-containing files first).
- No handling of a unit with more than one video stream. That shape is an anomaly left to the validation change ADR 0020 reserves, and the happy path assumes one video stream.

## Decisions

### The measurement is a fact in the unit model

The measurement describes a physical property of a file, so it belongs with the unit that holds the file, and the stage that already gathers media facts produces it. It sits at the unit level rather than on `Stream`, because the pass measures a file, not a stream, and putting it on a stream would claim a per-stream measurement.

```
internal/app/ingest (produces)        internal/domain/script (decides)     internal/app/pipeline (commits)
  unit.Interlace {                      Rule(fact, threshold)               processing payload at build
    file, score,                            -> filter or none                  -> record at consumption
    decided, total, reason
  }
```

The fact carries no `measured` flag. A measurement exists exactly when the analysis call returned no error, so the reason field is the only state the model needs: an empty reason is a measurement, a non-empty reason is the absence of one.

The alternative was a separate evidence record plus a use-case package that fills it. Rejected: two representations of the same fact, one read by the rule and one written by the recorder, is the shape that lets them disagree. A further rejection: the fact must not stay as a `bool`, because `bool` cannot say "not measured", and that is the whole content of the failure rule.

ADR 0020 still holds, since measuring is not validating; the change there is that the fact is now measured rather than parsed from probe metadata, and `Stream.Interlaced` leaves the model. The ADR's protected list does not name `Interlaced`, so the note records that its vocabulary argument no longer applies to this field.

### The confidence guard becomes an error in the copy

The copied package reports a below-confidence run as a score of `0` with no error, which makes "no evidence" indistinguishable from "measured 0 percent". The copy changes that: the guard returns a sentinel error alongside `ErrNoReport` and `ErrZeroFrames`, so a failed run is a failure, an error is the marker that no measurement exists, and the fact carries it as data with its reason. The package's own tests assert the old behavior (`score()` returns 0 below the share, `TestScore_GuardFiresOnStaticContent`), so those tests change with the copy, and the package doc comment, which states that the guard is not an error, is rewritten with it.

This keeps the confidence rule in one place — inside the package that defines what the number means — and keeps the domain rule narrow: it compares a measurement against the threshold and treats an unmeasured fact as no filter.

### The producer swallows the analysis failure

An analysis failure is carried as data (the reason, with no measurement behind it), not returned as an error. If the producer returned it, the unit would be counted as failed, which contradicts the chosen rule that missing evidence does not fail a unit. Parse failures still return errors; only the measurement failure becomes data.

### The fact reaches the record through the processing payload

The measurement is written into the processing payload at build as new flat keys on the existing payload map (`pipeline.go:384`), not as a nested object, so the record keeps one shape. The marker is renamed by the script, and the pipeline reads the payload back when the completion signal is consumed. This keeps no per-unit state in memory between passes, so a restart between build and consumption does not lose the value. The alternative, keeping the fact in memory until the render completes, was rejected: a restart before consumption would produce a record without the measurement, which is a wrong record rather than a missing one.

### Logging levels follow the existing convention

A failed analysis is a warning naming the file and the reason, matching how a probe failure is already handled. An error would be the first log line in this codebase describing the fate of a single element. A missing binary is different in kind: it is systemic and would otherwise repeat once per file, so it is resolved at startup and reported once as an error. That is a new fail-fast path for a binary, by analogy with the mandatory writable paths of ADR 0018.

### The copied package lives in infrastructure, behind a domain port

`internal/infra/idet` implements a domain port that takes a path and returns a measurement. Alternatives: inside `internal/infra/fso`, rejected because fso is scanning and cheap probing and a full decode pass is a different cost class; inside `internal/platform`, rejected because platform holds stateless services without side effects and this runs an external process.

### The filter forces deinterlacing for every frame when the decision fires

The default mode deinterlaces only frames the player already flagged as interlaced, which is the flag this change distrusts. So the rendered filter string carries an explicit forced mode. This is what makes a majority threshold coherent: below the threshold we do not touch progressive frames, above it we deinterlace all of them.

### No cache

Nothing is deduplicated. The same content reached a second time in the same process pays the decode pass again, and `AppModules.Cache()` stays unused. A content-hash key was rejected: it costs a full read of the file for every unit even when nothing is reused. A cache that also holds a failed outcome was rejected: it would either repeat the failure for as long as the process lives or force a re-run, which is not a cache. The cost is accepted as the price of one fact per file, and it is the cost the operator pays for having the fact measured rather than declared.

### The threshold is configuration, the confidence share is not

The fields are `InterlaceScoreThreshold` (default 50 percent) and `InterlaceScanTimeout` (default `DefaultTimeout`, the package's 5 minutes), as a block under `ScriptGeneration`, where the filter decision already lives, with TOML tags following the project's snake_case style. The name does not reuse `InterlaceThreshold`, which already names the classifier's per-frame threshold inside the package.

The comparison is inclusive: `score >= threshold` fires, so a file measured at exactly the threshold gets the filter.

The confidence share stays a constant of the package (`ConfidenceShare = 0.5`) and is not a config field. It defines what the reported number means; making it configurable would let the same file produce a measurement for one caller and none for another while both compare against the same threshold.

The binary is not a new setting. The analysis uses the shared ffmpeg binary the project already resolves (`ScriptGeneration.FfmpegBinary`), falling back to the plain binary name when nothing is configured, so the measurement and the render cannot disagree about which tool ran. The startup check resolves that same value once.

### A single video stream is assumed

A unit holding more than one video stream is an anomaly, not a case this change handles. The measurement covers the one video stream the unit is built from — `Filenames[0]` after `sortUnitFiles` — and what to do with an anomalous unit is left to the validation change ADR 0020 reserves for media-quality checks.

### The operator's standalone tool is removed at the move

`scripts/interlace_detect/main.go` is dropped when the package moves in. Keeping it would leave two entry points over the same measurement, one of them outside the module with its own parsing.

### Fixtures are generated by the tests, not carried in the repository

The copied tests resolve fixtures through `..`, which breaks when the package moves. They stop resolving fixtures at all: each test builds what it needs from a lavfi source into `t.TempDir()`, which removes it with the test. A generated testsrc2 fixture scores 100 percent on the multi-frame report, so the above-threshold and below-threshold assertions hold without committed files. The existing skip-when-binary-missing behavior is kept so the gate does not fail on a machine without ffmpeg.

### The long-run test is behind a flag

Generating a fixture long enough for the status test costs a full encode plus a full decode on every run, so the test skips unless a flag is passed to `go test`. The rest of the suite keeps generating short fixtures, and the skip-when-binary-missing behavior stays as it is.

Assertions compare the score against the threshold rather than an exact number, because the score a generated fixture produces depends on the ffmpeg build that produced and measured it.

## Risks / Trade-offs

- **Full decode per unit roughly doubles render time** → the pass is paid once per file, and the same content in two units pays twice. If it becomes unacceptable, a config switch to disable the pass is the escape, not sampling.
- **`scripts/full_test.sh` and both live tests get slower** → live tests use short fixtures, and the analysis step is gated so a machine without ffmpeg skips it rather than fails. Generated fixtures stay short for the same reason, and the long-run status test is behind a flag.
- **Generated fixtures depend on the ffmpeg build** → the score a generated file produces moves with the ffmpeg version, so assertions compare a score against the threshold rather than an exact number.
- **Cache is lost on restart** → accepted scope decision; the record survives and the cost is one repeated pass, not a wrong decision.
- **Forced deinterlacing on mostly progressive files above the threshold can soften progressive frames** → the majority rule is what limits this; a lower threshold would require trusting the per-frame flag instead.
- **The record depends on the render being executed** → a generated script that never runs produces no record, so the record describes executed work rather than intended work. That is the point of the change, and it is what a dry run will not produce.
- **Measuring inside the stage that gathers facts changes its cost profile** → the ingest stage goes from reading probe output to decoding files, which is the cost the operator pays for having the fact carried by the model.
