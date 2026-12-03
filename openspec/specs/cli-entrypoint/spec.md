# cli-entrypoint Specification

## Purpose

Defines the CLI process shell and the command graph it runs: how signals become a context, when the program acquires and releases its resources, how a failed run is reported, and what the run's outcome becomes as an exit code.

## Requirements

### Requirement: The command graph is produced by a call that takes nothing
The CLI command graph SHALL be produced by a single call that takes no arguments and returns the root command, so each dependency of the entrypoint is visible as a call at the place it is created. The root command SHALL expose the global `config` flag with its `c` alias and the `process` subcommand.

#### Scenario: Help lists the flag and the subcommand
- **WHEN** the program is run with `--help`
- **THEN** the usage lists the `config` flag and the `process` subcommand

#### Scenario: The graph is built without arguments
- **WHEN** the command graph is produced with no arguments
- **THEN** it exposes `config` and `process` without reading the filesystem

### Requirement: The process shell only calls
The entrypoint SHALL obtain the command graph by calling a function and run it with the arguments it was given. It MUST NOT read fields of any dependency and MUST NOT parse arguments itself; argument parsing belongs to the command graph.

#### Scenario: A failure is reported without reading a field
- **WHEN** a run fails before the program logger exists
- **THEN** the failure is reported through the command graph's error writer, and the shell reads no field of the container to report it

#### Scenario: The shell is unaffected by the shape of the container
- **WHEN** the container gains or loses a field
- **THEN** the entrypoint needs no change, because it reads none of them

### Requirement: Acquisition happens after parsing
The program SHALL acquire its configuration and its logger only after the root flags are parsed, because the file to open is a flag value. The entrypoint MUST NOT acquire anything before running the command graph.

#### Scenario: The config flag decides what is opened
- **WHEN** a run is given a `config` flag naming a configuration file
- **THEN** the configuration and the logger used for that run are the ones that path names

#### Scenario: Help acquires nothing
- **WHEN** a run only prints help
- **THEN** no configuration file and no log file are opened

### Requirement: A failure is reported before resources are released
When a run fails, the failure SHALL be reported before the program closes its resources, so a failure recorded through a log file appears in that file. If the logger does not exist yet, the failure SHALL be written to the command's error writer.

#### Scenario: Failure after the logger exists
- **WHEN** the program logger is already open and the run fails
- **THEN** the failure is recorded before the log file is closed

#### Scenario: Failure before the logger exists
- **WHEN** a run fails while the configuration is being read
- **THEN** the failure is written to the error writer and nothing is written to an already closed handler

#### Scenario: A successful run reports nothing
- **WHEN** a run completes without failure
- **THEN** nothing is reported as a failure and the exit code is 0

### Requirement: Release covers a run whose acquisition failed
Whatever a run acquired while executing a command SHALL be released exactly once, with data files closed before the log file, and the release SHALL still happen when acquisition itself failed.

#### Scenario: Acquisition fails halfway
- **WHEN** acquisition opens the log file and then returns an error
- **THEN** the log file is still closed

#### Scenario: Nothing was executed
- **WHEN** a run ends on a usage error without executing a command
- **THEN** no resource is closed twice and the process still exits with the failure code

### Requirement: Signals reach the graph through the shell's context
The shell SHALL create the context that carries signal cancellation at the top-level entry point and pass it to the command graph; signals are the only reason the context is created there.

#### Scenario: A signal arrives during a pass
- **WHEN** an interrupt or termination signal arrives while a pass is running
- **THEN** the context is cancelled, the pipeline stops after the current unit, and the process exits with the shell's exit code

#### Scenario: Signal observation stops after the run
- **WHEN** the run returns
- **THEN** the shell stops registering the signal handlers it installed

### Requirement: The exit code comes from the shell's mapping
The exit code SHALL come from the shell mapping the run's outcome: a plain failure is 1, a successful run is 0, and an exit-coder error keeps the code it carries. The command graph MUST NOT exit the process on its own.

#### Scenario: A plain failure
- **WHEN** a run returns an error that carries no exit code
- **THEN** the process exits with 1

#### Scenario: An error that carries its own code
- **WHEN** a run returns an error that names an exit code
- **THEN** the process exits with that code
