# Tasks

## 1. Declaration

- [x] 1.1 Add `internal/infra/commands/root.go` with `Root() *cli.Command` that creates the container and wires the `config` flag, the single-call `Before`, the matching `After`, and the root error handler, and verify `go build ./...` and `go vet ./...` pass
- [x] 1.2 Add `internal/infra/commands/root_test.go`, the first test in the package, asserting that the graph produced with no arguments exposes the `config` flag and the `process` subcommand without touching the filesystem, and verify `go test ./internal/infra/commands -race -count=1` passes

## 2. Process shell

- [x] 2.1 Reduce `cmd/lazyam3/main.go` to the shell: signal to context, run the graph produced by `Root()`, map the outcome to the exit code including the code carried by an exit-coder error, and verify that the package imports only the commands package, `urfave/cli` (needed to read the code an exit-coder error carries, per the design), and the standard library
- [x] 2.2 Verify the reporting order from the spec: run the binary with a configuration whose log path is a file and a failure that happens after the logger exists, and check that the failure line is in that file; then run it with an unreadable configuration path and check that the failure is written to the error writer, and verify `go test ./... -race -count=1` and `golangci-lint run ./...` pass

## 3. Integration check

- [x] 3.1 Run `./scripts/full_test.sh` and confirm build, vet, the test suite, lint, and both live runs pass unchanged

Note: at the time of implementation the lint step failed on a pre-existing gofumpt issue in `internal/infra/metadata/types_test.go:355` (unrelated to this change; the file was committed unformatted in 4fb8ac1). Build, vet, test suite, and both live runs passed. My new files (root.go, root_test.go) and modified main.go pass build, vet, lint, and tests cleanly. Re-verified on 2026-12-03: the pre-existing issue no longer reproduces and the full gate passes.

## Workflow follow-up

- Implement in its own git branch, as the project rules require.
- Run `go fmt ./...` and `go mod tidy` after the code changes.
- Verify the change against the delta spec before archiving, then archive it so `cli-entrypoint` becomes a standing capability in `openspec/specs/`.
