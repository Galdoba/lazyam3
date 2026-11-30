# Proposal

## Why

`main` depends on two packages but calls only one. It creates the container with `app.New()` and then hands it to `commands.CMDProcess` as a bag, so the second dependency is visible only as an import; the graph cannot be read from the entrypoint. On top of that `main` reads a field of that bag (`modules.Logger`) to report failures, and it reports them after `After`/`Shutdown` already closed the logger, so a failure recorded through a file handler is written to a closed file. This change is a small test case for the convention that the entrypoint only calls its dependencies, through functions.

## What Changes

- `commands.Root()` becomes the only thing the entrypoint calls; it takes no arguments and returns `*cli.Command`.
- Container creation moves inside `Root()`, so the dependency is created and used in the same place. `main` no longer imports `internal/app`.
- `main` is reduced to a process shell: signal to context, `Root().Run(ctx, os.Args)`, exit code. It reads nothing.
- **Failure reporting moves before release.** Reporting happens on the root command through `ExitErrHandler`: the logger when it already exists, otherwise the command's error writer (stderr, which is acceptable while the program logger may not exist yet). Exit codes stay decided by `main`.
- First test in `internal/infra/commands`: `Root()` exposes the `config` flag and the `process` subcommand.

## Capabilities

### New Capabilities

- `cli-entrypoint`: the process shell and the command graph it runs — signal-to-context, acquisition after flag parsing, single acquisition and release point, failure reporting before release, exit code mapping. No existing capability covers the entrypoint.

### Modified Capabilities

None. `execution-signals` owns the pipeline's error-log sidecars and store entries, not process-level failure reporting, so its requirements do not change.

## Impact

- `cmd/lazyam3/main.go` — shrinks to the shell.
- `internal/infra/commands/root.go` — new file, `Root() *cli.Command`.
- `internal/infra/commands/root_test.go` — new, first test in that package.
- No change to `cmd_process.go`, to `internal/app`'s two-phase `New()`/`Init()` design, and no new accessor in `AppModules`. The container bag inside `commands` is deliberately out of scope: it is the next change.
- Observable behavior: only the position of failure reporting relative to `After`/`Shutdown`. Exit codes, flag names, and help output stay as they are. No new dependencies.
