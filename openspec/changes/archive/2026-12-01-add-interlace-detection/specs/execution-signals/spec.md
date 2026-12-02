# Spec Delta

## MODIFIED Requirements

### Requirement: Error log store records only renders with an error log
The pipeline SHALL append to the error log store only for renders that actually produced an error log. Clean renders SHALL be recorded in the processing history store and SHALL NOT add any entry to the error log store, so that every entry in it describes a real failure. A clean render's history entry SHALL carry the interlace measurement for the render's media file, or the fact that no measurement exists with its reason, and SHALL be committed when the completion signal is consumed rather than when the script is built.

#### Scenario: Error store stays quiet on a clean run
- **WHEN** every render consumed in a pass completed without an error log
- **THEN** the error log store stays empty while the processing history store holds one entry per render

#### Scenario: Mixed pass
- **WHEN** a pass consumes several completed renders and only some of them have an error-log sidecar
- **THEN** the error log store holds exactly one entry per render that had a sidecar

#### Scenario: Generated script never executed
- **WHEN** a script was generated and no completion signal for it has been consumed
- **THEN** no record exists for it

#### Scenario: Record for a measured render
- **WHEN** the pipeline consumes a completion signal for a render whose unit was measured
- **THEN** the record carries the file, the measured share, the decided and processed frame counts, and whether the filter was added

#### Scenario: Record for an unmeasured file
- **WHEN** the pipeline consumes a completion signal for a render whose file was not measured
- **THEN** the record states the file was not measured, with its reason, so it can be told apart from a render measured as zero
