# interlace-detection Specification

## Purpose

Records how the system measures interlaced content in a media file, how a measurement becomes the decision to deinterlace, what happens when no measurement exists, and what the operator can see about each decision.

## Requirements

### Requirement: The measurement counts decided frames only
The interlace measurement SHALL be the share of the frames the classifier could decide that it classified as interlaced. Frames the classifier could not decide SHALL NOT be part of the denominator.

#### Scenario: A file with mixed content
- **WHEN** a pass decides 60 frames as interlaced, 40 as progressive, and cannot decide 50
- **THEN** the measurement is 60 percent
- **AND** the undecided frames are not counted in the share

#### Scenario: A file fully decided as progressive
- **WHEN** a pass decides every frame as progressive
- **THEN** the measurement is 0

### Requirement: A run without enough evidence reports no measurement
The system SHALL report no measurement when the decided share of processed frames is below the confidence share, which is 0.5 of the frames the pass processed and is fixed by the analysis rather than by configuration. A run that decoded no frames, or produced no report, SHALL NOT be reported as a measurement. A run that failed the confidence share SHALL be reported as a failure with its reason, so that an absence of evidence is never read as a measurement of zero.

#### Scenario: Too few frames decided
- **WHEN** a pass processes frames but fewer than the confidence share of them are decided
- **THEN** no measurement is reported, and the reason names the confidence share

#### Scenario: Exactly the confidence share decided
- **WHEN** a pass decides exactly the confidence share of its processed frames
- **THEN** the measurement is reported

- **WHEN** a pass decides no frames at all
- **THEN** no measurement is reported

### Requirement: A measurement is a fact about the file the unit carries
The measurement SHALL be carried with the unit as a fact about the file it was taken from, and the pipeline SHALL read it back when that unit's render is consumed. The fact SHALL survive a restart between the build and the consumption.

#### Scenario: Restart between build and consumption
- **WHEN** the pipeline restarts after generating a script and before consuming its completion signal
- **THEN** the committed record still carries the measurement taken at build time

### Requirement: A failed analysis is a recorded fact, not a unit failure
When the analysis cannot run or produces no report, the unit SHALL still be processed. The decision SHALL be made as if no evidence existed, and the fact SHALL state that the file was not measured and why.

#### Scenario: The media file cannot be analyzed
- **WHEN** a unit's media file cannot be analyzed
- **THEN** the unit is counted as processed, not failed
- **AND** no deinterlace filter is added to the generated script
- **AND** the fact states the reason

#### Scenario: The analysis exceeds its time limit
- **WHEN** the analysis runs longer than its configured limit
- **THEN** the run is stopped and the fact records the file as not measured

#### Scenario: A unit has no media file to analyze
- **WHEN** a unit holds only sidecar files and no media file
- **THEN** no analysis is attempted
- **AND** the fact states that no file was measured

### Requirement: The filter decision follows the measurement against the configured threshold
The deinterlace filter SHALL be added to the generated script when the measurement reaches or exceeds the configured threshold, and SHALL NOT be added when it falls below it. A declared field order in the container SHALL NOT decide the filter.

#### Scenario: Measurement reaches the threshold
- **WHEN** the measurement for a unit's media file reaches the configured threshold
- **THEN** the generated script carries the deinterlace filter

#### Scenario: Measurement is exactly the threshold
- **WHEN** the measurement equals the configured threshold
- **THEN** the generated script carries the deinterlace filter

#### Scenario: Measurement falls below the threshold
- **WHEN** a measured file is below the configured threshold
- **THEN** the generated script carries no deinterlace filter

#### Scenario: Declared field order disagrees with the measurement
- **WHEN** a file declares progressive content and the measurement is above the threshold
- **THEN** the generated script carries the deinterlace filter
- **AND** the declared field order does not change the decision

### Requirement: The filter deinterlaces every frame when the decision fires
When the decision fires, the filter SHALL deinterlace every frame of the file rather than only the frames the player already marked as interlaced, so the filter carries out the measured decision.

#### Scenario: Filter applied to a measured file
- **WHEN** the decision fires for a unit
- **THEN** the filter in the generated script forces deinterlacing for every frame

#### Scenario: No decision, no filter
- **WHEN** the decision does not fire for a unit
- **THEN** the generated script carries no deinterlace filter

### Requirement: A measurement failure is logged as a warning for that file
The system SHALL log a failed analysis as a warning naming the file and the reason, and SHALL NOT log it as an error, because the unit was still processed.

#### Scenario: Warning for an unmeasured file
- **WHEN** an analysis fails for one file
- **THEN** the log carries a warning naming the file and the reason
- **AND** nothing is logged at error level for that file

### Requirement: The analysis binary is checked at startup
The system SHALL resolve at startup the binary named by the setting that serves the generator itself, and fail startup when it cannot be found, so a systemic misconfiguration is reported once as an error rather than once per file. The command name a generated script carries comes from a separate setting and SHALL NOT be resolved or checked at startup, because it is valid on the machine that executes the script rather than on the machine that generates it.

#### Scenario: Binary missing at startup
- **WHEN** the configured generator binary cannot be found at startup
- **THEN** startup fails with an error naming the binary

#### Scenario: Binary found at startup
- **WHEN** the configured generator binary is found
- **THEN** startup succeeds, and a later per-file failure is logged as a warning

#### Scenario: Script name valid only on the executing machine
- **WHEN** the script setting names a program that is absent on the generating machine
- **THEN** startup succeeds without searching for that name
- **AND** the generated script carries the configured value unchanged

### Requirement: A measurement is not kept between runs
The system SHALL NOT keep measurement results between runs. The same content encountered again SHALL be analyzed again, in the same process or after a restart.

#### Scenario: The same content appears twice
- **WHEN** two units hold the same media content in one pass
- **THEN** each unit's measurement comes from its own analysis run
- **AND** no kept result is reused

### Requirement: The measurement runs on the generator's own binary
The measurement pass SHALL run on the binary named by the setting that serves the generator itself, which MAY be a different program than the command name a generated script carries. Neither setting implies the other.

#### Scenario: The two settings name different programs
- **WHEN** the generator setting and the script setting name different programs
- **THEN** the measurement comes from the generator setting
- **AND** the generated script carries the name from the script setting
