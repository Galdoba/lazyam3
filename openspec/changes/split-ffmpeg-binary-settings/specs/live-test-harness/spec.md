# Spec Delta

## MODIFIED Requirements

### Requirement: Single orchestrator run
The harness SHALL have one entry script that prepares the test ground, builds the program once, checks infrastructure, runs all generators, drives one continuous pass loop, and stops it only after every scenario condition is met. A fixed timeout SHALL serve only as a watchdog, never as the completion mechanism.

#### Scenario: One run covers all scenarios
- **WHEN** the harness is started with more than one scenario present
- **THEN** the ground is prepared and the program is built exactly once for the whole run

#### Scenario: Analysis binary missing
- **WHEN** the binary named by the generator setting of the pinned config is absent at infrastructure check
- **THEN** the harness reports SKIP and exits zero without running any scenario

#### Scenario: Generator setting read from the pinned config
- **WHEN** the infrastructure check runs
- **THEN** it reads the generator binary name and the render hook name from the pinned config instead of assuming either one

### Requirement: Pinned test configuration
The harness SHALL use a configuration pinned in the repository that names the generator's own binary and the render hook as two separate settings, and whose executor paths point at the test ground. The render hook SHALL NOT be the program the measurement pass runs.

#### Scenario: Run against the pinned config
- **WHEN** the harness starts on a machine with no user configuration
- **THEN** the run uses the pinned config and its executor paths land inside the test ground

#### Scenario: Measurement never reaches the hook
- **WHEN** a pass runs a measurement while the render hook is the script-side setting
- **THEN** the measurement is taken by the program named by the generator setting, and the hook receives only calls the claim loop announced as renders
