# Architecture Audit — lazyam3

Audited at `d40bf5e` (branch `main`). Method: package-by-package import graph (`go list`), build/vet/test/lint gate run, `crap4go`, dead-symbol scan, and comparison of the code against `AGENTS.md` + `doc/adr/`.

Gate status at audit time:

| Check | Result |
|---|---|
| `go build ./...` | pass |
| `go vet ./...` | pass |
| `go test -race -cover ./...` | pass (all packages) |
| `golangci-lint run ./...` | **FAIL** — 1 issue: `internal/infra/metadata/types_test.go:355` gofumpt |

Because the lint gate exits 1, `./scripts/full_test.sh` currently fails and change `main-explicit-root` cannot be archived cleanly (its `tasks.md` 3.1 already records this).

---

## 1. Declared vs. actual layering

Declared (`AGENTS.md`):

```
presentation (cmd/, infra/commands/)
    ↓
application (internal/app/)
    ↓
domain (internal/domain/*)        ← pure, zero external deps
    ↑
infrastructure (internal/infra/*) ← implements domain ports
platform (internal/platform/*)    ← stateless services
```

Actual dependency directions (from `go list`):

| Package | Imports | Verdict |
|---|---|---|
| `cmd/lazyam3` | `infra/commands`, cli | ok (shell only) |
| `infra/commands` | `app`, `app/ingest`, `app/pipeline`, `infra/metadata`, `infra/script`, `platform` | ok as composition root, but named as infrastructure |
| `internal/app` | `infra/cache`, `infra/config`, `infra/logging`, `infra/persistence/jsonstore` | **violation** — app → concrete infra |
| `internal/app/pipeline` | `infra/fso`, `infra/logging`, `infra/metadata`, `infra/persistence/jsonstore`, `infra/config` | **violation** — app → concrete infra |
| `internal/app/ingest` | `infra/fso`, `infra/logging` | **violation** — app performs IO and implements a domain port |
| `internal/app/script` | `infra/logging` | **violation** — concrete logger, not a port |
| `internal/domain/*` | stdlib + sibling domain packages only | **ok** — domain is genuinely pure |
| `internal/infra/*` | domain ports + stdlib | ok |
| `internal/platform/*` | stdlib only | ok |
| `internal/presentation/tui` | bubbletea only | ok, but not wired to anything |

No import cycles. The domain layer is clean — that part of the declared architecture holds. The application layer is where the declared architecture breaks.

---

## 2. Findings

### F1 — Application layer reaches concrete infra implementations (High)

`pipeline.Options` takes concrete infra types, not ports: `Store *jsonstore.Store`, `ErrorStore *jsonstore.Store`, `CFG config.Config` (`internal/app/pipeline/dto.go:34,35,55`). There is no storage port anywhere in the codebase.

Consequences: the pipeline cannot be tested with a fake store (`pipeline_test.go` opens real JSONL files with `jsonstore.New` in five tests), and the app layer is not swappable.

Fix: define ports in the application layer (`Recorder`, `ErrorRecorder`, or `Store`) and inject them; `Options` should hold interfaces.

### F2 — Type assertions to concrete types inside the orchestrator (High)

Three places where the app layer depends on a concrete implementation through a type assertion:

- `internal/app/pipeline/pipeline.go:106` — `p.md.(*metadatainfra.Repository)` to call `Reload()`. `Reload` is not on `metadata.ProductRepository`, so any other implementation silently loses hot-reload. Fix: add a `Reloader` port (or make `FindByID` self-refreshing).
- `internal/app/pipeline/pipeline.go:171` — `p.logger.(*logging.Logger)` because `fso.Options.Logger` is `*logging.Logger` (`internal/infra/fso/filescanner.go:66`).
- `internal/app/pipeline/pipeline.go:359` + `internal/app/script/build.go:13` — `Build` takes `*logging.Logger` instead of the `pipeline.Logger` port that already exists in `dto.go:16`.

If a nil-interface or alternative implementation is injected, these features degrade silently rather than failing. Fix: make `fso.Options.Logger` and `appscript.Build` accept the Logger port.

### F3 — Filesystem IO and business rules live in the pipeline (High)

`internal/app/pipeline/pipeline.go` performs raw IO: `os.ReadDir`, `os.ReadFile`, `os.WriteFile`, `os.MkdirAll`, `os.Remove`, `os.Rename`, plus JSON decoding of the `.done` payload (`findDoneFile`, `readErrorSidecar`, `commitMarkers`, `prepareFiles`, `writeStatus`, and the `.processing` artifact write). It also calls `fso.Scan` directly instead of through `ingest.Organizer`, and `commitMarkers` takes `*fso.Snapshot` as a parameter.

Business rules in the orchestrator that arguably belong to the domain:
- `findSubtitle` (hardsub vs SRT classification) — `config.go:203`
- `fallbackProduct` assigns `metadata.KindMovie` — `pipeline.go:486`, which is classification, and ADR 0021 explicitly says metadata carries facts and does not classify
- hardcoded layout names `"metadata"`, `"buffer"`, `"target"`, `".done"`, `".processing"`, `".err"`

Fix: introduce a marker/artifact port (`ScanSource`, `MarkerStore`, `ArtifactWriter`) implemented in `infra/fso`, and move classification rules into the domain. Also note `isSubtitle` is duplicated verbatim in `internal/app/ingest/ingest.go:70` and `internal/app/pipeline/config.go:222`.

### F4 — Domain package owns an infrastructure wire format (Medium)

`internal/domain/ingest/parse.go` decodes the ffprobe JSON schema (`StreamInput`, `StreamJSON`, `StreamTags`, `Disp`, `json.Unmarshal`) and uses best-effort `fmt.Sscanf` that silently swallows parse errors. The file itself carries `// TODO: rework` at line 55. Import-wise the domain is pure, but it encodes an external tool's output format. Fix: move the wire-format decoder to `infra/fso` (or an ingest adapter), leaving `MediaUnit` construction on already-parsed stream facts.

### F5 — Untyped DTOs for cross-process signals (Medium)

The `.done` payload is handled as `map[string]any` with stringly-typed keys (`"script_name"`, `"source_dir"`, `"error_text"`) across `findDoneFile`, `captureProcessingHistory`, and the `.processing` writer. These are exactly the contracts the shell handler and the pipeline share (specs `execution-signals`, `script-generation`). A typed DTO (`ProcessingRecord`) would make the contract explicit and would remove the `TODO` at `pipeline.go:270` about getting the script name.

### F6 — Package-name collisions force aliases everywhere (Medium)

`metadatainfra`, `mdomain`, `appscript`, `scriptinfra`, `path "path"` (`internal/app/pipeline/config.go:6`) — five import aliases exist only because domain and infra packages share names. ADR 0003 already recorded the side effect ("variables named `path` had to be renamed"). This is a naming-convention problem (see `golang-naming` skill): the same word used for both a domain package and its adapter forces aliases in every consumer. Fix: name by role, e.g. `domain/product` + `infra/metadata`, or a `ports` package.

### F7 — Global mutable state and untestable time in the app layer (Medium)

`internal/app/pipeline/config.go:137,139` — package-level `prtMu` and `lastPRTSec` (ADR 0010). The monotonic guarantee is process-global, not pipeline-scoped, so two pipelines in one process share state and tests cannot pin a timestamp. `time.Now()` is also used directly for the `.processing` record and the dormancy loop (`pipeline.go`), while `internal/platform/clock` — the abstraction designed for exactly this — is never imported by anything. `forbidigo` had to be disabled for `pipeline.go` (`time.Sleep` in the dormancy loop, `.golangci.yml:65`) as a direct consequence.

Fix: inject `clock.Clock` into the pipeline and make the PRT generator an injected struct.

### F8 — Event system can block the pipeline (Medium)

`emit` is a plain blocking send on a caller-sized channel (`pipeline.go:478`, buffer 100 from `cmd_process.go:110`). The guard is only `p.events != nil`. If no consumer is attached (library use, tests, a future TUI) the pipeline deadlocks after 100 events; there is no `select` with `ctx.Done()`. The consumer goroutine in `cmd_process.go:142` does not observe `ctx` and only exits when the channel is closed — it also has no way to react to cancellation. ADR 0008 defines the event system but not this ownership/delivery contract. Fix: non-blocking `select` send with `ctx`, and document that `emit` must not block.

### F9 — Dead or unwired code (Medium)

Confirmed unused by grep across the module:

- `internal/infra/cache` — reachable only through `AppModules.Cache()`, which no caller invokes (0% coverage)
- `internal/platform/clock` — 0% coverage, never imported
- `internal/platform/retry` — 0% coverage, never imported
- `internal/presentation/tui` — not wired (`AGENTS.md` acknowledges this), 0% coverage
- `pipeline.EnsureEnvDirs` — documented as "kept for backward compatibility but is no longer called by the pipeline", exercised only by its own test
- `jsonstore.Set(key, value)` ignores `key` ("retained for signature compatibility") — `jsonstore.go:42`, while the pipeline fabricates keys like `script_<name>` and `"errors"`
- `internal/domain/script/naming.go` — a file containing only `package script`
- `defaultPriority` hardcoded in `config.go:22` pending config task 10

Fix: either wire them or delete them; both are cheaper than carrying unused exported API. `EnsureEnvDirs` and `jsonstore.Set`'s key parameter are the two clearest API lies.

### F10 — Presentation layer placement contradicts the diagram (Low)

`internal/infra/commands` is the composition root + CLI presentation (`AGENTS.md` lists it under presentation), yet it physically lives in `internal/infra` and imports app + infra. `internal/presentation/` contains only the unwired TUI. The diagram and the tree disagree. Fix: move the CLI wiring to `internal/presentation/cli` (or `internal/adapters/cli`) so the diagram matches the tree, or re-document the diagram to call `commands` the composition root.

### F11 — Architecture rules are declared but not enforced (Medium)

`depguard` is enabled in `.golangci.yml:32` but its rule set only bans `io/ioutil` (line 90-95). Nothing mechanically prevents app→infra imports, domain→infra imports, or a type assertion to a concrete adapter — which is exactly how F1-F3 arose. Fix: add per-layer depguard rules, e.g. `internal/domain/*` denies `internal/app` and `internal/infra`; `internal/app/*` denies concrete `internal/infra/*` packages except an explicitly allowed port-implementation list.

### F12 — Coverage gaps in wiring and persistence (Low)

Per-package coverage: `commands` 7.5%, `app/script` 50%, `jsonstore` 0%, `cache` 0%, `translit` 0%, `clock`/`retry`/`tui` 0%. `jsonstore` is the storage backbone of ADR 0009 with no tests at all, and `translit` has the worst CRAP scores in the module (`convert` CRAP 132, CC 11). Worst CRAP overall: `Pipeline.writeStatus` (49.7, 13.3% coverage), `Pipeline.Run` (28.7), `Pipeline.processUnit` (20.5), `Pipeline.RunOnce` (16.4) — all app-layer, all doing IO.

### F13 — Defensive inconsistency in the pipeline (Low)

Nil-logger guarding is inconsistent: `p.logger.Info/Warn` is called unguarded at `pipeline.go:97,101,108,110,122,167,181,212,218,222,243` while `if p.logger != nil` guards the same receiver at lines `276,293,397,401,427,448,462,469,513,519,525`. One of the two styles should win. Also `if err := os.MkdirAll(metaDir, 0o755); err == nil` (`pipeline.go:371`) swallows the error silently, and `sn, _ := payload["script_name"].(string)` (`pipeline.go:268`) continues with an empty name. ADR 0004 says infra failures fail fast; these are infra failures that only log.

### F14 — Repo hygiene (Low)

Tracked at the repo root: `graph~.md` (28 KB), `urfave_boot_tips.md` (30 KB), `Test_Canvas.canvas`, `scan.sh` (27 KB, unreferenced by any doc or CI). `.crush/` is gitignored but present in the working tree, and `.gitignore` still carries `cmd/screentime/screentime` from a different project. `scripts/` mixes shell harnesses with three Go `package main` tools (`asses`, `find`, `interlace_detect`) that are part of `./...` build/lint scope and depend directly on `internal/infra/metadata` internals. Fix: move the Go tools to `cmd/tools/` (or a separate module), move the notes to `doc/`, gitignore vault artifacts, drop the stale `screentime` rule.

---

## 3. What is genuinely good

- Domain layer is pure and well tested (`domain/ingest` 98.5%, `domain/script` 98.0%, `domain/callname` 95.2%); the ports are defined in the domain and implemented in infra.
- ADR trail is unusually strong and consistent with the code — ADR 0011 (sequential processing) matches `RunOnce`, ADR 0004 (per-unit failure accounting via events) matches `processUnit`/`Run`, ADR 0018 (fail-fast writable paths) matches `EnsureStatusFile` + config validation, ADR 0015/0016 match `readErrorSidecar`/error-store behavior.
- No import cycles, no `init()` global state except the PRT generator (F7).
- `AppModules` lazy-init + idempotent `Shutdown` with resource-before-logger ordering is a sound lifecycle.
- Mutex discipline is correct: `jsonstore`, `infra/metadata`, `cache` all guard their shared state; `-race` is clean.

---

## 4. Prioritized actions

1. Fix the gofumpt issue so the gate passes (`internal/infra/metadata/types_test.go:355`) — unblocks `full_test.sh` and archiving `main-explicit-root`.
2. Introduce storage and scan ports in the application layer; make `Options` accept interfaces (`Recorder`, `Scanner`, `Reloader`, `MarkerStore`). Remove the three concrete-type assertions in `pipeline.go` (F2) and make `fso.Options.Logger` and `appscript.Build` take the Logger port.
3. Add depguard rules that encode the layering rules so F1/F2 cannot reappear.
4. Move ffprobe wire-format decoding out of `domain/ingest/parse.go`; move `.done`/sidecar/status/processing IO out of the pipeline into an infra adapter.
5. Replace the `map[string]any` `.done` payload with a typed DTO; resolve the `TODO` at `pipeline.go:270`.
6. Inject `platform/clock` into the pipeline and replace the package-level PRT globals with an injected generator; remove the `forbidigo` exception for `pipeline.go`.
7. Make `emit` non-blocking with a `ctx`-aware `select`; define the event-consumer contract in ADR 0008.
8. Delete or wire the unused packages (`cache`, `clock`, `retry`, `tui`, `EnsureEnvDirs`, `naming.go`, `jsonstore` key param).
9. Resolve the domain/infra package-name collisions so the aliases disappear.
10. Add tests for `jsonstore` and `translit`; move `scripts/*.go` tools out of the module's build scope.
