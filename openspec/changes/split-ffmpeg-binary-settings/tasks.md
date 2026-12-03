# Tasks

## 1. Config surface

- [ ] 1.1 Add the generator-side field `FfmpegBinary` to `GeneratorPaths` (`internal/infra/config/config.go:107`), its getter `GeneratorFFmpeg` next to `GeneratorFFprobe`, and its default `ffmpeg` in `defaultCFG()`; verify with config tests that the default is `ffmpeg` and that a TOML snippet with both keys decodes to two different values
- [ ] 1.2 Rename `ScriptGeneration.FfmpegBinary` to `ExternalFfmpegBinary` with `go_rename_symbol` (`config.go:56,204`) and update the assertions and test names in `config_test.go:400,401,465,466,475`; verify `go test ./internal/infra/config/...` passes
- [ ] 1.3 Put both keys in `config/example.toml`, each comment naming the machine its value is valid on, and the script key under its new name; verify the written keys match the struct tags used by the decode test from 1.1

## 2. Wiring and flag

- [ ] 2.1 Split the single value at `cmd_process.go:75`: the generator side is read as flag, config field, then default `ffmpeg`, and the script side is read from the renamed field; add the `pathFFmpeg` constant to the `path*` block; verify a test asserts flag precedence over config for the generator side and that the script side is taken from config unchanged
- [ ] 2.2 Add the test for the two assertions of that scenario separately: startup succeeds without searching the script-side name when that name is absent on the generating machine, and the generated script carries the configured value unchanged; verify `go test ./internal/infra/commands/...` covers both, including the case where an absent generator setting still fails startup
- [ ] 2.3 Propagate the rename through `pipeline.Options` (`dto.go:51`), `Pipeline.ffmpegBinary` (`pipeline.go:43,76,350`), `buildScriptConfig` (`pipeline/config.go:29,120`), `ScriptConfig` (`domain/script/config.go:41`) and `script.go:94` with `go_rename_symbol`; verify `go test -race -cover ./internal/app/pipeline/... ./internal/domain/script/...` passes and the fallback tests still assert plain `ffmpeg`

## 3. Live test

- [ ] 3.1 Point `config/test.toml` at the real ffmpeg through the generator key while the script key stays the render hook wrapper; verify the harness run measures through real ffmpeg and renders through the wrapper
- [ ] 3.2 Make the infrastructure check in `scripts/harness.sh:32` read both names from the pinned config instead of hardcoding `command -v ffmpeg`; verify the harness reports SKIP on a machine without ffmpeg and runs on one with it
- [ ] 3.3 Drop the announcement gate in `scripts/emulator/ffmpeg.sh` and the no-announcement assertion in `scripts/test_emulator.sh:43`, since the wrapper no longer receives measurement calls; verify `./scripts/test_emulator.sh` passes on the render path
- [ ] 3.4 Add a scenario pair that plants a generator binary emitting a known report and asserts that the measurement came from that program while the archived script names the script-side setting; verify the harness run passes with the new scenario and that no shared file is edited

## 4. Integration check

- [ ] 4.1 Run `./scripts/full_test.sh` and verify it reports PASS for build, vet, race tests, lint, the primitives test, the emulator test, and the harness run on a machine with ffmpeg
- [ ] 4.2 Run `go vet ./...` and `golangci-lint run ./...` after the rename and verify both are clean, including the test names that followed the rename

## Workflow follow-up

- Extract the two-settings decision and the startup rule as an ADR, update `doc/adr/0007-configuration-loading.md`, note that ADR 0026's single-binary-two-roles consequence no longer applies to the harness, and refresh `doc/adr/INDEX.md`. The flag policy is already recorded as ADR 0029, so the change follows it rather than restating it.
- Sync the three delta specs into `openspec/specs/` and archive the change after `go_vulncheck ./...`.
- Remove or rewrite the backlog entry `doc/backlog.md:33-51` once the change is archived, and correct its claim that a `--ffmpeg-binary` flag exists.
- Implementation is done on its own branch per the project workflow.
