# Spec Delta

## ADDED Requirements

### Requirement: The generated script names the command from its own setting
A generated script SHALL call the program named by the setting that serves scripts, with its own default, and SHALL NOT call the binary the generator runs for its own measurement. The configured value SHALL be written as configured, without being resolved against the generating machine.

#### Scenario: Configured command name
- **WHEN** the script setting names a program
- **THEN** the generated script calls that name

#### Scenario: Nothing configured
- **WHEN** the script setting is left empty
- **THEN** the generated script calls plain `ffmpeg`

#### Scenario: Name valid only on the executing machine
- **WHEN** the configured name is not present on the machine that generates the script
- **THEN** the generated script calls the configured value, not a path resolved on the generating machine
