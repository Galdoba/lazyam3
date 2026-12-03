# Architecture Decision Records

| ID | Title | Status | Date | Scope |
|----|-------|--------|------|-------|
| [0001](0001-fso-logger-injection.md) | Logger Injection Through FSO Package | accepted | 2026-01-11 | cross-package |
| [0002](0002-storage-timing-done-detection.md) | Storage Persistence on .done Detection | accepted | 2026-11-05 | cross-package |
| [0003](0003-path-module-vs-filepath-module-in-domain.md) | Path Module vs filepath Module in Domain | accepted | 2026-11-07 | architectural |
| [0004](0004-pipeline-error-handling-strategy.md) | Pipeline Error Handling Strategy | accepted | 2026-11-07 | cross-package |
| [0005](0005-dry-run-behavior-design.md) | Dry Run Behavior Design | accepted | 2026-11-07 | cross-package |
| [0006](0006-script-generation-design.md) | Script Generation Design | accepted | 2026-11-07 | cross-package |
| [0007](0007-configuration-loading.md) | Configuration Loading | accepted | 2026-11-07 | cross-package |
| [0008](0008-event-system-design.md) | Event System Design | accepted | 2026-11-07 | cross-package |
| [0009](0009-jsonl-append-semantics.md) | JSONL Append-Only Storage | accepted | 2026-11-08 | cross-package |
| [0010](0010-monotonic-prt-timestamp-generator.md) | Monotonic PRT Timestamp Generator | accepted | 2026-11-08 | cross-package |
| [0011](0011-sequential-pipeline-processing.md) | Sequential Pipeline Processing | accepted | 2026-11-09 | cross-package |
| [0012](0012-remove-id-from-output-filenames.md) | Remove ID from Output Filenames, Use PRT as Unique Identifier | accepted | 2026-11-09 | cross-package |
| [0013](0013-remove-prodid-from-predictoutputs-signature.md) | Remove prodID Parameter from PredictOutputs Signature | accepted | 2026-11-11 | cross-package |
| [0014](0014-status-writer-interface-location.md) | StatusWriter Interface Location | accepted | 2026-11-12 | cross-package |
| [0015](0015-error-log-redirection-through-metadata-sidecar.md) | Error Log Redirection Through The Metadata Sidecar | accepted | 2026-11-17 | cross-package |
| [0016](0016-error-store-records-only-renders-with-an-error-log.md) | Error Store Records Only Renders That Produced An Error Log | accepted | 2026-11-17 | cross-package |
| [0017](0017-two-naming-families-with-one-outbase-derivation.md) | Two Naming Families With One OUTBASE Derivation | accepted | 2026-11-17 | cross-package |
| [0018](0018-mandatory-writable-paths-fail-fast-at-startup.md) | Mandatory Writable Paths, Fail Fast At Startup | accepted | 2026-11-17 | architectural |
| [0019](0019-input-name-grammar-owned-by-ingest.md) | Input Name Grammar Owned By Ingest | accepted | 2026-11-18 | cross-package |
| [0020](0020-ingest-carries-stream-facts-it-does-not-validate.md) | Ingest Carries Stream Facts It Does Not Validate | accepted | 2026-11-18 | domain |
| [0021](0021-metadata-carries-product-facts-it-does-not-classify.md) | Metadata Carries Product Facts It Does Not Classify | accepted | 2026-11-18 | domain |
| [0022](0022-a-failed-measurement-is-a-recorded-fact-not-a-unit-failure.md) | A Failed Measurement Is A Recorded Fact, Not A Unit Failure | accepted | 2026-12-01 | cross-package |
| [0023](0023-a-scenario-carries-only-its-own-parts.md) | A Scenario Carries Only Its Own Parts | accepted | 2026-12-03 | testing |
| [0024](0024-condition-based-completion-and-the-watchdog-as-ceiling.md) | Condition-Based Completion, With The Watchdog As A Ceiling | accepted | 2026-12-03 | testing |
| [0025](0025-a-claim-is-taken-atomically-because-a-move-cannot-decide-a-winner.md) | A Claim Is Taken Atomically, Because A Move Cannot Decide A Winner | accepted | 2026-12-03 | testing |
| [0026](0026-the-emulator-is-the-render-hook-not-a-faked-executor.md) | The Emulator Is The Render Hook, Not A Faked Executor | accepted | 2026-12-03 | testing |
| [0027](0027-committed-fixtures-carry-facts-generated-files-carry-conditions.md) | Committed Fixtures Carry Facts, Generated Files Carry Conditions | accepted | 2026-12-03 | testing |
| [0028](0028-a-shared-fixed-ground-needs-an-atomic-lock-and-a-put-down-on-every-exit.md) | A Shared Fixed Ground Needs An Atomic Lock And A Put-Down On Every Exit | accepted | 2026-12-03 | testing |
| [0029](0029-flags-cover-only-what-lazyam3-consumes.md) | Flags Cover Only What Lazyam3 Consumes | accepted | 2026-12-03 | architectural |
