# Design

## Context

One config value is read at `internal/infra/commands/cmd_process.go:75` and handed out twice: the string as configured goes to the script side (`Options.FfmpegBinary`), and the `LookPath` result goes to the idet detector (`idet.Detector.FFmpegPath`). The config already separates what the generator uses (`paths.generator`, including `ffprobe_binary`) from what a script embeds for the executor (`paths.executor`). See proposal.md - Why for the motivation.

Constraints: domains stay pure, the pipeline works with interfaces and DTOs, harness assertions compare properties rather than bytes (ADR 0027), and `full_test.sh` must keep its SKIP semantics on a machine without ffmpeg.

## Goals / Non-Goals

**Goals:**
- Two settings with their own defaults, each named for the machine that resolves it.
- The startup check applies to the generator-side setting only.
- The script-side value is carried verbatim, never resolved on the generating machine.
- The live test pins both settings and the harness check names the generator-side one.

**Non-Goals:**
- No change to how the idet report is read or to the decision rule.
- No accepted alias for the old TOML key, and no compatibility fallback in the loader.
- No flag for the script-side setting.
- No new capability spec, no ADR edits before archive.

## Decisions

**Field placement.** The added setting is `paths.generator.ffmpeg_binary` with a getter `GeneratorFFmpeg`, next to `FfprobeBinary` (`config.go:107,128`) and its default in `defaultCFG()`. Alternative considered: `script_generation.analysis_binary`, rejected because the setting serves the program rather than script generation, and the generator namespace already means "used by lazyam3 CLI". The name stays general rather than `analysis`, so a later use of the same tool does not force a rename.

**Rename of the script side.** `ScriptGeneration.ExternalFfmpegBinary`, propagated through `pipeline.Options` and `script.ScriptConfig`, so the identifier reads the same at every layer and the two names cannot be mistaken for one setting. Alternatives considered: keep the current name and accept the collision, and `RenderBinary` or `ScriptBinary`, which name the role rather than the machine and do not remove the collision.

**Flag surface.** `--ffmpeg-path` for the generator setting only, following `--ffprobe-path`, with the constant `pathFFmpeg` added to the `path*` block in `cmd_process.go:22-28`. Every `paths.generator` field is flag-overridable today and no `script_generation` field is, so this keeps both namespaces consistent. This follows ADR 0029, which states the same as a standing policy: flags cover only what lazyam3 consumes, and every value a script carries comes from the configuration file alone. `root_test.go:9` asserts only the root flags, so nothing structural changes. Alternative: no flags at all, rejected on namespace consistency; flags for both, rejected because the script-side value is resolved on another machine and would break the policy.

**Startup check.** `analysisBinary()` keeps its shape and serves the generator-side setting. The pipeline receives the configured string, not a resolved path, so a script name is never looked up here. This is the rule the interlace-detection delta states.

**Domain fallback stays.** `internal/domain/script/script.go:94-97` still turns an empty value into plain `ffmpeg`. Removing it would let an empty value produce an empty command name inside a generated script, which is worse than a default. It stops being the only source of the value.

**Template placeholder stays.** `|=ffmpeg_binary=|` in `template.go:46` is an internal substitution key, not an operator-facing name, so the rename does not reach it.

**Harness.** `config/test.toml` names the generator binary as the real ffmpeg and keeps the render hook as the wrapper. The wrapper then receives no measurement call, so the `HARNESS_HANDLER` gate described in ADR 0026 loses its reason and is dropped, together with the no-announcement assertion in `scripts/test_emulator.sh:43`. `scripts/harness.sh:32` reads both names from the pinned config instead of hardcoding `command -v ffmpeg`, which is what makes the SKIP condition state exactly what it checks, and the wrapper resolves the real decoder from that same pinned name rather than from its own default. `scripts/test_emulator.sh` names the same program for its skip condition, so both scripts state the same thing about the same setting. Alternative considered: keep the gate as defense, rejected because it would assert a call shape the harness no longer produces.

**Live coverage.** A new scenario pair asserts the split as observable behavior: the checker reads both settings from the pinned config and asserts that the archived script for the scenario's own unit carries the script-side name verbatim, while the generator name is a different value. A scenario cannot plant the generator binary the run uses, because the infrastructure check runs before any generator and must report SKIP without running a scenario, so the measurement side is asserted at the command layer, where startup succeeds while the script-side name is absent on the generating machine. The scenario carries only its own parts (ADR 0023), so nothing shared is edited. This asserts routing rather than decoding, and the existing interlace scenario stays as the decoding assertion. Two scenarios that would have asserted the split through a second program are not asserted and are not in the delta: the fork that reports only into its own log, and the guarantee that the hook receives no measurement call. Neither is observable from the ground without planting a program the run resolves, so the delta states the split as a requirement and the tests cover the routing half.

## Risks / Trade-offs

- **Silent config break** → the renamed key is read as unset, and the domain fallback produces plain `ffmpeg` in every generated script without an error. Mitigation: the rename is announced as breaking in the proposal, `config/example.toml` ships both keys with a comment naming the machine each value is valid on, and the operator must rename the key in their own config. A loader cannot distinguish an absent key from an empty one, so no detection is possible; the mitigation is announcement.
- **Two names still read as one** → the mitigation is the comment in `config/example.toml` and the requirement wording, which names the machine each setting belongs to.
- **Emulator test surface shrinks** → one assertion loses its subject, and the split is asserted only as routing. Mitigation: the surviving assertion is that an archived script carries the script-side name while the generator setting names a different program, the measurement half is asserted at the command layer, and `./scripts/full_test.sh` runs build, vet, race tests, lint, the primitives test, the emulator test, and one harness run before archive.

## Migration Plan

1. Rename the key in `config/example.toml` and add the generator-side key, comments naming the machine each value belongs to.
2. Rename the key in `config/test.toml`, which is pinned in the repository and moves with the change.
3. Operators rename `script_generation.ffmpeg_binary` to `script_generation.external_ffmpeg_binary` in their own configs. No alias is added, so an unedited config gets the default.
4. Rollback: revert the rename. Configs already written with the new key then read as the default, so rollback is not neutral for an operator who edited their config.

## Open Questions

- Whether the generator-side tool will be used for anything besides the measurement pass. The general name is chosen so this does not force a rename later; nothing in this change depends on the answer.
