# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: The measurement runs on the generator's own binary
The measurement pass SHALL run on the binary named by the setting that serves the generator itself, which MAY be a different program than the command name a generated script carries. Neither setting implies the other.

#### Scenario: The two settings name different programs
- **WHEN** the generator setting and the script setting name different programs
- **THEN** the measurement comes from the generator setting
- **AND** the generated script carries the name from the script setting

#### Scenario: A render tool that cannot measure
- **WHEN** the script setting names a build that renders but reports only into its own log, while the generator setting names a build that reports
- **THEN** the measurement is taken from the generator setting and the decision follows it
- **AND** the unit is processed rather than failed
