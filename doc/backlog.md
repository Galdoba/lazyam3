# Backlog

Loose notes for future changes. Not tracked as OpenSpec changes until someone proposes one.

## Atomic publish of generated scripts

The renderer writes a script into `buffer` directly with `os.WriteFile`
(`internal/infra/script/script.go`). An executor that scans `*.sh` can claim a
half-written script. Today the tests dodge this by claiming through the
`.processing` payload: a partial payload does not parse as JSON, so the executor
skips it and retries on the next scan — this matches what the real handler does
(pipeline writes the script, then the payload, pipeline.go:370).

If we ever want a stronger guarantee than the claim convention, the candidate is
publish-by-rename: write to a temp file, then `os.Rename` into `buffer`. It is
~5 lines, but it turns an internal detail into an observable contract
("a script in `buffer` exists only when complete"), which needs its own
requirement and its own change. Deferred out of the live-test-unification scope
on purpose.

Also deferred: the race scenario itself (two executors claiming concurrently).
It needs a requirement first — outcome invariants only, never the winner — and
an answer on the "claimed but abandoned" case, which no spec promises today.

## Multiple executor instances

The harness runs one claim loop, so a run shows one executor working the ground.
Several executors against the same ground is a different shape: it needs a
requirement about what two executors may see at once, and the claim decision here
(a directory taken with `mkdir`) is only the single-instance version of it. Deferred
out of the live-test-unification scope on purpose.

## Separate the analysis binary from the script binary

`script_generation.ffmpeg_binary` (and the `--ffmpeg-binary` flag) is one setting that
serves two different things: the binary the program itself runs for the idet pass
(`internal/infra/commands/cmd_process.go:75-76` through `analysisBinary()`), and the
name written into every generated script (`internal/domain/script/script.go:94-98`).

They are not required to be the same program. The pass needs a build that writes its
idet report to the output the program reads; the script needs a path that is valid on
the machine executing it. The case that produced the failing scans shows they can
diverge: the configured binary was a fork, and that fork reported the measurement only
into its own report log, never into redirected output, while it rendered happily. The
other way round is possible too, a stock binary that measures fine but is not the
renderer the executor expects.

Splitting them means two settings, the binary the pass runs and the binary the script
calls, each with its own default, plus a requirement saying which of the two is checked
at startup. Left out of the scan fix on purpose, so the fix stayed a one-line change to
how the output is read.

## Testing improvements

Carried out of the `main-explicit-root` verification (2026-12-03): the entrypoint
capability is verified live, not by tests, because the only test in
`internal/infra/commands` asserts the shape of the graph. Candidates for the next changes:

- **Exit-code mapping test.** The shell's mapping (plain failure 1, success 0,
  exit-coder keeps its code — proven live with a usage error exiting 3) is testable
  today: `run()` in `cmd/lazyam3` is already a plain function, the package has
  `[no test files]`. A fake graph returning a chosen error is enough.
- **Reporting-before-release test.** Order `Action -> ExitErrHandler -> After` cannot be
  asserted without a fake container, so it waits for the bag to become an interface
  (the deferred next change). Then the same fake can cover both reporters: the logger
  when it exists, the error writer when it does not.
- **Signal scenario.** Handler registration and `defer stop()` are verified live only.
  A test needs a seam (a context passed in rather than built from signals); worth adding
  only if a second consumer of the signal-to-context path appears.
- **Narrow "Acquisition fails halfway".** In the current two-phase design `Init` cannot
  fail after the logger opens — the logger is created last — so the scenario is
  unreachable externally. Either narrow the requirement to "release closes only what was
  acquired" (what `Shutdown` actually guarantees) or revisit it when the resolver design
  from the Open Questions lands.
- **Coverage of `internal/infra/commands`** is 25.3% — only the structural test runs.
  Expected for now; it should grow as the package gains behavior, starting with the
  graph-shape assertions `root_test.go` already makes.
