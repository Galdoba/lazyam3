# Design

## Context

Today `cmd/lazyam3/main.go` creates the container with `app.New()`, builds the root command literal, passes the container as a bag to `commands.CMDProcess`, and after the run reads `modules.Logger` to report the failure. See `proposal.md` for the motivation and `specs/cli-entrypoint/spec.md` for the contract.

Constraints that shape the approach:

- The presentation layer (`cmd/` plus `internal/infra/commands`) owns CLI wiring, flags, and output.
- `app.New()` is a pure constructor: it returns an empty container and does no I/O. `Init(configPath)` does the acquisition, and it can fail before the logger exists.
- The logger owns closers, so anything reported after `Shutdown()` reaches a closed handler. `Shutdown()` closes data files first and the log file last.
- `urfave/cli` v3.14.0 calls `Before` and `After` itself; the entrypoint only calls `Run`.

## Goals / Non-Goals

**Goals:**

- Three zones with different rights.
- The dependency graph readable from calls at the point of creation.
- The first test in `internal/infra/commands`, testing the shape of the graph.

**Non-Goals:**

- Removing the container bag inside `commands` (`cmd_process.go` stays as it is); that is the next change.
- Changing `app.New()`/`Init()` into one step, adding a `Logger()` accessor, or adding interfaces to `app`.
- Changing flag names, subcommands, exit codes, or signal semantics beyond what the delta spec states.

## Decisions

### The three zones

```
main            process shell    signal -> context, exit code
  |  call only
  v
Root()          declaration      builds the graph, no I/O, no error
  |  cli calls
  v
Before/Action/After  execution   acquire, work, release, report
```

`main` keeps `context.Background()` because it is the only legitimate place for a top-level context, and it is the only zone allowed to decide the exit code. It loses the right to read anything.

`Root()` is a pure declaration. It can stay without an error result only while `app.New()` does no I/O. If `New()` ever reads configuration, `Root()` must become `(*cli.Command, error)`. This is stated as an invariant so a later change cannot quietly break it.

Acquisition stays inside the run rather than before it: `--config` is a flag value, so the program cannot know what it is asked before parsing. Doing it before `Run()` would mean parsing arguments by hand, duplicating the CLI's work and breaking the help, version, and completion paths. So the order is: declaration before the call, acquisition inside it.

### Variant A: `Root()` with no arguments

`Root()` calls `app.New()` inside its body and closes over the container for `Before`, `After`, and `process`. The dependency is created and used in the same place, which is what makes the graph readable.

| Variant | Signature | Why not |
|---|---|---|
| A (chosen) | `Root() *cli.Command` | `main` reads nothing; smallest diff; matches the agreed end shape |
| B | `Root(modules *app.AppModules)` | Keeps a field read in `main` (the defect being fixed) and declares the whole bag in the signature |
| C | `Root(port Container)` | Right direction long term, but premature: one implementation, no second consumer, no mock. Needs a `Logger()` accessor in `app`, outside this change's scope |

C stays the direction; it is applied when a second consumer or a test double demands it, and the interface is declared where it is consumed, in `commands`.

### Reporting happens before release

The order inside a run is:

```
Action -> ExitErrHandler (report) -> After (release) -> shell (exit code)
```

`After` is deferred in the frame of the command whose `run` executes, registered before `Before` runs (`command_run.go:247`, `:349`), and the root delegates to the leaf (`command_run.go:322-329`), so the root's `After` wraps the whole execution. Reporting placed in the root's `ExitErrHandler` therefore happens while the logger is still open, which today is not the case: `main` reports after `Shutdown()` (`app.go:120-122`, `logger.go:74-87`).

The handler uses the logger when it already exists and the command's error writer otherwise, which covers the window where a failure happens before the logger appears. Only the root's handler is honored, because `handleExitCoder` walks to the root (`errors.go:169-184`, `command.go:373-385`), and setting a custom handler means the CLI does not exit on its own, so the exit code stays in the shell. The exit-coder case is preserved by mapping the error's code through a call (`cli.ExitCode(err)`), not by reading container state.

Chosen form, confirmed: reporting inside the root's handler. This is the normal path rather than an edge case, because `config.Validate()` requires `logger.path` (`config.go:221`), so the logger always owns a file handler, and `Close` closes it and drops the closers (`logger.go:74-87`); a failure reported after release is lost in every configuration.

Alternative considered: report in the shell with plain `os.Stderr`. Simpler, but it keeps reporting after release, so a failure recorded through the log file is never recorded, and it would drop the rule that the two-phase design exists to log startup errors (`app.go:17-19`). Rejected for this change.

### `Before` is a schedule of one call

`Before` SHALL schedule exactly one call, `container.Init(path)`, and `After` the matching release. A hook that does more than one thing becomes a hidden node in the graph. Dependencies are passed as parameters at the point of creation and never smuggled through context values.

### The first test is structural

`internal/infra/commands/root_test.go` asserts that the graph produced by `Root()` exposes the `config` flag and the `process` subcommand, without arguments and without touching the filesystem. A test that injects a fake container is not possible until the container becomes an interface, so the test verifies shape for now.

## Risks / Trade-offs

- [A zero-argument `Root()` hides state creation inside the call body] → Acceptable: the state is created and consumed in the same package and the same function, so the graph is still readable from the source of that file.
- [`main` no longer knows `app` exists] → Intended. If the entrypoint needs to know about `app` again, that means the invariant above was broken and `Root()` must return an error.
- [`After` is skipped on help, version, usage errors, and shell completion, while `Before` runs on completion] → Acquisition without release on the completion path. Mitigation: the completion path cannot open files, because the flag values are not resolved there; keep acquisition restricted to what `Init` can do before parsing is complete, and record the asymmetry here.
- [The reporting handler reads a field of the container] → Allowed: rule 1 only forbids the shell from reading. The reader lives in the package that owns the container. A `Logger()` accessor is deferred, see Open Questions.
- [`cli.ExitCode` mapping moves the exit decision from the CLI to the shell] → Required to keep the code in the shell; the alternative is to let the CLI exit, which removes the shell's only remaining job.

## Open Questions

- Closed by discussion: whether `config` and the logger can become lazy components. The answer is yes in a separate change, not this one. What is structurally necessary is not a loaded result but the resolver, the point that decides which config is read from flags and standard names; loaded modules attach on demand to the command that declares them, and a command such as a future `health` may resolve and inspect without running the pipeline. The only thing that must exist before any acquisition can fail is the report channel, so the error writer is a standing floor of the capability and the logger is one of the reporters a command may choose, not a mandatory startup component. Trigger for that change: the first command with a need set different from the eager pair; then the container stops being a bag of components and becomes a resolver whose interface is declared where it is consumed, and the `call Init first` guard disappears together with the half-initialized phase. This change keeps the eager pair as it is.
- Deferred until the implementation is done and the rule can be judged on a second change: whether the zone rules become standing rules in `openspec/config.yaml`. They stay as decisions of this change until another change uses them.
