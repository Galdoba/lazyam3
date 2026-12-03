# Proposal

## Why

One setting names two different programs. `script_generation.ffmpeg_binary` is both the binary the generator runs for its own measurement pass and the command written into every generated script. They are not required to be the same program: the pass needs a build that reports into the output the generator reads, while the script needs a name valid on the machine that executes it. The failing scans showed the case where they diverge, a fork that reported its measurement only into its own report log while rendering happily. The live test carries the same cost: one configured binary plays both roles, so the emulator needs an announcement gate to tell a render call from a measurement call.

## What Changes

- Add a generator-side setting, `paths.generator.ffmpeg_binary` (`GeneratorPaths.FfmpegBinary`), for the binary lazyam3 runs itself, with a flag override `--ffmpeg-path` following the existing `--ffprobe-path`. Default stays `ffmpeg`.
- **BREAKING**: rename the script-side setting to `script_generation.external_ffmpeg_binary` (`ScriptGeneration.ExternalFfmpegBinary`, propagated through `pipeline.Options` and `script.ScriptConfig`). An existing operator config that still uses the old key is read as unset, and the domain fallback quietly produces plain `ffmpeg` in every generated script, so the failure is silent rather than an error. The proposal states this as an operator-facing rename, not an implementation detail.
- State which of the two is checked at startup: only the generator-side binary, because a script name is valid on the executing machine, not on the machine that generates the script.
- The name written into a script is carried verbatim from its own setting, with its own default, and each side gets a requirement naming which setting it uses.
- The harness pins the two separately, which makes the render hook single-role and removes the reason for the announcement gate.

## Capabilities

### New Capabilities

None. The requirements belong to the capabilities that already own each side.

### Modified Capabilities

- `interlace-detection`: the pass runs on the binary named by the generator's own setting, and the startup check names that setting as the one checked, with the script-side name explicitly not checked.
- `script-generation`: a requirement for which command name a generated script carries and its default, which the spec does not state today.
- `live-test-harness`: the pinned configuration names the generator-side binary and the render hook separately, and the infrastructure check is stated in terms of the generator-side binary.

## Impact

- `internal/infra/config/config.go`: new `GeneratorPaths` field and getter, renamed `ScriptGeneration` field, defaults, `config/example.toml`.
- `internal/infra/commands/cmd_process.go`: the single value at `cmd_process.go:75` becomes two, a new flag constant, `analysisBinary()` keeps serving the generator side only.
- `internal/app/pipeline` (`dto.go:51`, `pipeline.go:43,76,350`, `config.go:29,120`) and `internal/domain/script` (`config.go:41`, `script.go:94`): rename propagates, test names follow. The template placeholder `|=ffmpeg_binary=|` in `template.go:46` is unchanged, since it is an internal substitution key.
- Tests: 9 references for the config field, 11 for the domain field, 3 for the pipeline option, plus the flag-shape coverage in `internal/infra/commands`, which currently has only the graph-shape test.
- Harness: `config/test.toml`, `scripts/harness.sh`, `scripts/emulator/ffmpeg.sh`, `scripts/test_emulator.sh`.
- Documentation: `doc/adr/0007-configuration-loading.md` lists the binary settings; ADR 0026's consequence about one binary serving two roles is superseded for the harness.
