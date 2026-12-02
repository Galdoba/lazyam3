# lazyam3 — Agent Guide

Go 1.26 CLI application: a media processing pipeline tool (ingest → metadata resolution → script generation → rendering).

## Feature Workflow

Work is tracked as OpenSpec changes. Run `openspec list --json` for active changes and `openspec status --change "<name>" --json` for the next artifact. Load the matching `openspec-*` skill for the phase: propose, continue, apply-change, verify-change, archive-change.

- `openspec/changes/<name>/` holds the change's proposal, design, tasks, and delta specs
- `openspec/specs/` holds the standing capability specs; the delta specs merge there at archive
- `doc/adr/` holds durable decisions (`doc/adr/INDEX.md` is the catalog)

## Live Test

`scripts/live_test.sh` — resets the testing ground and runs a full pipeline pass:
- Prepares the test ground through `scripts/test_ground.sh`: the executor paths must
  be directories, then all files in `~/workspace/lazyam3/` are wiped
- Copies `testdata/synthetic/` → `incoming/`
- Builds lazyam3 and runs `process --once` (no flags — uses config)
- Prints all files in the test ground
- Includes a 1920x1080 field-interlaced source in the pool, so the pass shows one
  unit the classifier decides as interlaced among the rest it does not
- Asserts that only that unit's generated script carries the forced filter, renders
  it, consumes its completion signal, and reads the record back
- Prints the trail for that file: source, script, filter, render, the combed frame
  against the deinterlaced frame, and the record

Run before/after any pipeline change to verify end-to-end behavior.

`scripts/gen_interlaced_fixture.sh` — builds the interlaced source of the pool at
1920x1080 from a moving lavfi test pattern through ffmpeg's `interlace` filter, so
every frame is built from two different moments. Fixed rate and encoder settings
keep the measured share stable, so the live tests can assert on it. It skips when
the analysis binary is missing and leaves an existing fixture in place.


`scripts/live_test_2.sh` — same test ground, but plants an error log beside three of
the scripts before one `process --once`, then asserts what each store and directory
received, including that every executed script lands in the archive as its own file. Run it for anything that touches error reporting or storage.

`scripts/live_test_interlace.sh` — same test ground, on the pool's 1920x1080
interlaced source and a 1920x1080 control the classifier cannot decide. It asserts
that the measured unit's script carries the forced filter and the control's does
not, runs both, consumes the completion signals, asserts the committed record names
its file with its measured share or with the reason nothing was measured, and
re-measures both renders so that the filter's effect on the picture is visible.
Run it for anything that touches the measurement, the filter decision, or the record.

`scripts/test_ground.sh` — shared by the three live runs. It prepares the ground by
checking that every executor path (`buffer`, `in_progress`, `done`,
`notifications`, `archive`, `target`) is a directory, creating any that is missing,
and then wiping the files. lazyam3 never creates the executor directories, so the
ground must already hold them: a generated script ends by moving itself into
`archive`, and against a ground where that path is a regular file the move fails
loudly instead of quietly overwriting one entry that every run shares. Each live run
asserts that every script it executed lands as its own file inside the archive.

Every live run reports SKIP and exits 0 when the analysis binary is missing, since startup requires it; `full_test.sh` reports such a step as skipped rather than passed.

`scripts/full_test.sh` — one gate that runs build, vet, `go test -race -cover ./...`, `golangci-lint run ./...`, then the fixture generator and the live tests. It reports PASS, SKIP, or FAIL per step and keeps each step's log in a temp directory, echoes each live run whole, and puts the main pool pass last so the test ground still holds the interlaced file's source, script, render, frames, and record when the gate finishes. Run it before archiving a change.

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
./scripts/full_test.sh               # Full gate: unit suite plus both live runs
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



