# live-test-harness Specification

## Purpose
Defines the behavior the unified live-test harness guarantees: a single run that prepares the ground, executes scenarios as generator plus optional in-run actions plus checker, emulates the executor through the real handler contract, and asserts outcomes without sleeps, fixed counts, or hand-maintained run lists.

## Requirements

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

### Requirement: Scenario shape
A scenario SHALL consist of a generator, an optional in-run program, and a checker. Adding a scenario SHALL NOT duplicate run mechanics, and the orchestrator SHALL discover scenarios by naming convention.

#### Scenario: New scenario joins the run
- **WHEN** a scenario file pair is added following the convention
- **THEN** the run includes it without edits to the orchestrator or to any other scenario

#### Scenario: In-run action fires between passes
- **WHEN** a scenario program mutates the environment after its wait condition is met
- **THEN** the checker observes the outcome produced by a later pass of the same continuous process

### Requirement: Claim through the parsed payload
The executor-emulator SHALL claim a generated script by the script name recorded in its `.processing` payload, taking the claim atomically and moving the script into it; a claim already taken SHALL be skipped, and a payload that does not parse SHALL be skipped and retried on the next scan.

#### Scenario: Partial payload is skipped
- **WHEN** a scan encounters a `.processing` payload that fails to parse
- **THEN** no script is claimed for it, and a later scan claims it once the payload parses

#### Scenario: A script executes once
- **WHEN** two scans find the same script name
- **THEN** only the winner executes the script and the loser skips it, and the loser moves nothing

### Requirement: Handler contract emulation
The executor-emulator SHALL render through the configured render binary hook and, on a failed render, write the error log beside the source in the working directory and exit zero so the script's post-render chain survives.

#### Scenario: Self-failing fixture
- **WHEN** a scenario generates a fixture whose render fails
- **THEN** the error store holds an entry carrying genuine error output text, the target holds the error copy, and the ready marker exists

#### Scenario: Clean render through the emulator
- **WHEN** the emulator renders a healthy fixture
- **THEN** the render output, the ready marker, and the archived script are produced by the script itself, unchanged from production form

### Requirement: Filesystem-based synchronization
Scenarios SHALL synchronize on observable filesystem and log conditions; fixed sleeps SHALL NOT be used, and helper loops SHALL exit on their own exit conditions.

#### Scenario: Wait condition with watchdog
- **WHEN** a wait condition is not met before its watchdog expires
- **THEN** the scenario fails with the unmet condition named

### Requirement: Scoped assertions
Each checker SHALL assert only the units its own generator planted; exact global counts SHALL NOT be asserted. Global invariants SHALL hold for the whole ground: one archive entry per executed script, the notification directory stays empty, and every executed script lands in the archive as its own file.

#### Scenario: Scoped checker passes against a shared pool
- **WHEN** the shared pool contains units belonging to other scenarios
- **THEN** a checker's assertions depend only on its own units

### Requirement: Quiet pass produces nothing
After every generated script has executed and every completion signal has been consumed, a further pass SHALL create no files, add no store entries, and change nothing in the ground.

#### Scenario: Idempotent trailing passes
- **WHEN** the run executes a trailing pass over an already-consumed ground
- **THEN** history, error store, archive, and markers are unchanged from the previous pass

### Requirement: Pinned test configuration
The harness SHALL use a configuration pinned in the repository that names the generator's own binary and the render hook as two separate settings, and whose executor paths point at the test ground. The render hook SHALL NOT be the program the measurement pass runs.

#### Scenario: Run against the pinned config
- **WHEN** the harness starts on a machine with no user configuration
- **THEN** the run uses the pinned config and its executor paths land inside the test ground

### Requirement: Trail output
Each checker SHALL print the trail for its own units, and the run SHALL finish with the file listing of the test ground.

#### Scenario: Trail is readable per unit
- **WHEN** a scenario's checks pass
- **THEN** its output names its source, script, render, record, and the observable difference it asserted
