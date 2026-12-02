# lazyam3 — Agent Guide

Go 1.26 CLI application: a media processing pipeline tool (ingest → metadata resolution → script generation → rendering).

## Feature Workflow

Work is tracked as OpenSpec changes. Run `openspec list --json` for active changes and `openspec status --change "<name>" --json` for the next artifact. Load the matching `openspec-*` skill for the phase: propose, continue, apply-change, verify-change, archive-change.

- `openspec/changes/<name>/` holds the change's proposal, design, tasks, and delta specs
- `openspec/specs/` holds the standing capability specs; the delta specs merge there at archive
- `doc/adr/` holds durable decisions (`doc/adr/INDEX.md` is the catalog)

## Live Test

`scripts/harness.sh` — the single entry point for live testing: one ground, one build,
one continuous process, and every scenario discovered by naming convention
(`scripts/scenarios/<name>.gen.sh`, optional `<name>.program.sh`, `<name>.check.sh`).
A scenario carries only its own parts, so adding one edits nothing shared.
- Prepares the test ground through `scripts/test_ground.sh`, then builds the program
  exactly once for the whole run
- Runs every generator, starts one continuous `process` loop with the claim loop as the
  executor, and stops the process by signal only after every scenario's condition is met
- Consumes the completion signals with a final pass, then asserts that two trailing
  passes change nothing in the ground listing or the stores
- Asserts the global invariants for the whole ground: one archive entry per executed
  script, every executed script lands in the archive as its own file, and the
  notification directory stays empty
- Prints each checker's trail for its own units and ends with the file listing of the
  ground
- The ground is fixed, so a run lock refuses a second concurrent run, and the lock
  survives the ground wipe
- Every exit path puts the ground down: the process and the claim loop are reaped when the
  run ends, including a run that ends on an unmet condition, because a run that leaves a
  live process behind keeps working against the ground the next run plants into

Run before/after any pipeline change to verify end-to-end behavior.

A scenario is its own parts: `pool` plants the `testdata/synthetic/` pool and its
in-run program mutates the catalog after its wait condition so a later pass of the same
process reloads it; `interlace` plants the 1920x1080 field-interlaced unit and a
1920x1080 control the classifier cannot decide, so a measured zero stays apart from
nothing measured; `error` plants a file whose header is readable and whose media data
is not, so the render fails on its own and the error store is filled by genuine decoder
output rather than by a planted string. Each checker asserts only the units its own
generator planted, so units belonging to another scenario do not change what it expects,
and a checker names the record it could not find instead of exiting quietly without a
message.
Run `interlace` for anything that touches the measurement, the filter decision, or the
record, and `error` for anything that touches error reporting or storage.

`scripts/lib.sh` — the primitives a scenario uses: `plant`, `mutate`, `wait_for`,
`start`/`stop`, `fail`, the run lock, the measurement helpers, and the quiet-pass and
global invariant assertions. `wait_for` matches a file, a store line, or a log line, and its
watchdog is a ceiling that names a condition that never became true rather than the
mechanism that ends the run, so no scenario uses a fixed sleep. `mutate` rewrites a
file and moves its modification time, which is what the reload looks for on the next
pass, and a reload only happens inside the continuous loop. `scripts/test_lib.sh`
checks these primitives, the watchdog, and the run lock without a pipeline run,
against its own ground.

`scripts/emulator/ffmpeg.sh` — the render-binary hook the pinned config points at, which
is also the analysis binary the program calls. It calls the real ffmpeg, and on a
failing render it writes the error log beside the input path and exits zero, so the
script's post-render chain survives. It writes that sidecar only for a run the claim
loop announced through `HARNESS_HANDLER`, so a plain measurement pass never leaves a
sidecar inside a source directory the pass must commit.

`scripts/emulator/claim.sh` — the claim loop. It reads each `.processing` payload, takes
the claim for the script the payload names with an atomic `mkdir`, moves the script into
it, and executes from the claim, so a payload that does not parse is skipped and retried
on the next scan, and a claim already taken is skipped rather than run twice; it exits
once the process is stopped with nothing pending. A move cannot decide the winner,
because `mv -n` reports success without moving anything when the name already exists.
`scripts/test_emulator.sh` checks the wrapper's failure contract, that payload gate, and
the winner decision without a pipeline run, against its own ground.

`config/test.toml` — the pinned configuration. Every executor path sits inside the test
ground and the render hook points at the wrapper, so a run leaves nothing outside the
ground. The ground path is read from this config, and `TEST_GROUND` overrides it for a
test that runs against its own ground.

`scripts/gen_interlaced_fixture.sh` — builds the interlaced source of the pool at
1920x1080 from a moving lavfi test pattern through ffmpeg's `interlace` filter, so
every frame is built from two different moments. Fixed rate and encoder settings
keep the measured share stable, so the harness can assert on it. It skips when
the analysis binary is missing and leaves an existing fixture in place.


The interlace checker re-measures both renders so the filter's effect on the picture is
visible, compares the combed frame against the deinterlaced frame, and asserts that a
degraded outcome is logged at warning level rather than error level. The error checker
asserts that the error store entry carries the render's own output, that the target
holds the error copy and the ready marker, that the sidecar and the done marker are gone
after commit while the in-progress error log remains, and that the source reached the
done directory.

`scripts/test_ground.sh` — the ground step the harness calls. It prepares the ground by
checking that every executor path (`buffer`, `in_progress`, `done`,
`notifications`, `archive`, `target`) is a directory, creating any that is missing,
and then wiping the files and the leftover directories under `incoming` and `visual`, which
keeps the run lock and the executor directories themselves, so every run starts from the
same shape. lazyam3 never creates the executor
directories, so the ground must already hold them: a generated script ends by moving
itself into `archive`, and against a ground where that path is a regular file the move
fails loudly instead of quietly overwriting one entry that every run shares. The harness
asserts that every script it executed lands as its own file inside the archive.

The harness and the emulator test report SKIP and exit 0 when the analysis binary is
missing, since startup requires it; `full_test.sh` reports such a step as skipped rather
than passed.

`scripts/full_test.sh` — one gate that runs build, vet, `go test -race -cover ./...`, `golangci-lint run ./...`, the primitives test, the emulator test, then one harness run. It reports PASS, SKIP, or FAIL per step and keeps each step's log in a temp directory, echoes the harness run whole, and puts it last so the test ground still holds each unit's source, script, render, frames, and record when the gate finishes. Run it before archiving a change.

## Documentation

Full catalog: `doc/adr/INDEX.md` for decisions, plus the topic docs in `doc/`.

## Go Tooling (gopls MCP)

The `gopls_mcp` server is the preferred way to inspect Go code. Agent MUST use it instead of `grep`/`glob`/`view` scanning whenever the question is about Go symbols, and fall back to text search only for prose, config, or non-Go files. These tools are the main agent's own responsibility — delegating Go work to a subagent is not an acceptable substitute.

| Task | Use |
|---|---|
| Workspace/package overview | `go_workspace`, `go_package_api` |
| Find a symbol or API surface | `go_search`, `go_file_context` |
| Where is it used / blast radius before refactoring | `go_symbol_references` |
| Edit errors, vet, lint feedback | `go_diagnostics` |
| Rename across the module | `go_rename_symbol` (never manual multi-file rename) |
| Dependency/security audit | `go_vulncheck` |

Rules:
- Read a file only after `go_file_context` or `go_search` has identified it as relevant
- Call `go_diagnostics` after every edit to a Go file and fix issues in files you changed
- Use `go_rename_symbol` for any rename; verify the reported edits before running tests
- `go_vulncheck ./...` before archiving a change
- Never hand a Go search, reference lookup, or rename to a subagent
- MCP Go tools do not replace `go build`, `go test`, or `golangci-lint` — they complement, not gate, the shell gate in **Commands** below

## Commands

```bash
go build ./...                       # Compile
go test -race -cover ./...           # Run tests
go vet ./...                         # Static analysis
golangci-lint run ./...              # Lint (strict gate: exit 1 on any issue; config in .golangci.yml)
go run ./cmd/lazyam3                 # Run CLI
go run ./cmd/lazyam3 process --help  # Process command help
./scripts/full_test.sh               # Full gate: unit suite, primitives test, emulator test, harness run
```

## Code Quality

`crap4go ./...` — CRAP (Change Risk Anti-Pattern) report sorted worst first: identifies functions that are complex and under-tested. Run with a fresh coverage profile via `crap4go --test-command "go test ./... -count=1"`, and prefer filtering to individual packages (e.g. `crap4go internal/app/pipeline`) to keep the output focused.

## Architecture Overview

```
presentation (cmd/, infra/commands/)  ← CLI wiring, flags, output
    ↓
application (internal/app/)   ← Pipeline orchestrator, use cases, AppModules
    ↓
domain (internal/domain/*)    ← Pure logic, zero external deps
    ↑
infrastructure (internal/infra/*)  ← Concrete implementations of ports
platform (internal/platform/*)     ← Stateless services (no domain deps)
```

## External Dependencies

| Package | Purpose |
|---|---|
| `github.com/urfave/cli/v3` | CLI framework (direct dependency) |
| `charm.land/bubbletea/v2` | TUI framework (`internal/presentation/tui`, not wired yet) |
| `github.com/Galdoba/appcontext` | Config loading via configmanager (TOML; `[script_generation.hardsub.tag]` for HSUB detection) |
| `github.com/tidwall/gjson` | JSON querying (`scrips/asses` tool) |

## Project Rules

### Workflow
- Work one feature at a time; the current change is defined in **Feature Workflow** above
- An OpenSpec change is the unit of work: propose it before implementing, verify it before archiving
- Implementation of the current change MUST be done in it's own branch
- Agent SHOULD commit, but MUST NOT push
- Subagents are forbidden: no `agent_dispatch`, no `agent_send`, no delegated searches or reviews
- The main agent MUST do every Go inspection, edit, and rename itself through `gopls_mcp`

### Code
- Domains are pure — no imports from infra or app
- Pipeline works only with interfaces and DTOs
- Infrastructure implements domain ports
- Commands wire dependencies and call Pipeline
- Infrastructure failures fail fast
- Simple solutions MUST examined first
- Analyze the problem before solving it
- Symbol-level Go work MUST go through `gopls_mcp` (see **Go Tooling (gopls MCP)**); text search is the fallback, not the default
- Make only minimal code edits
- No comments in code unless really needed
- Do NOT fix the bugs which unrelated to current feature
- Be honest
- Be carefull on your judjements
- If unsure: ASK!!!



