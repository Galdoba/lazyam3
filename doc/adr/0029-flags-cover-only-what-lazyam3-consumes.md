---
id: "0029-flags-cover-only-what-lazyam3-consumes"
title: "Flags Cover Only What Lazyam3 Consumes"
description: "Command flags override only the settings lazyam3 itself consumes on the generating machine. Every value a generated script carries, including its command name and its executor paths, comes only from the configuration file, because those values are read on the machine that executes the script."
status: accepted
date: "2026-12-03"
scope: architectural
---

# Flags Cover Only What Lazyam3 Consumes

## Context

Every flag the process command exposes names something the CLI itself uses: the input and output directories, the metadata path, the ffprobe binary, the run mode, the dormancy period. Settings that a generated script carries, the executor paths and the command name the script calls, have no flags and have never had them. Splitting the ffmpeg setting into one for the tool lazyam3 runs and one for the name the script calls made the question explicit, because the same kind of value, a binary name, can belong to either side.

## Decision

A flag may override only a setting lazyam3 consumes on the machine that runs lazyam3.

Every value a generated script carries is configuration only. There is no flag for the script-side binary name, and there is no flag for an executor path. The `--ffmpeg-path` flag follows the rule, since it names the tool the generator runs itself.

## Rationale

A flag for a value that is resolved on another machine invites the reader to believe the override changes how the render runs. It cannot. The generating machine cannot even check such a name, which is why the startup check covers only the generator side.

Keeping script-side values in one place also keeps a generated script reproducible from the configuration file alone. The live test pins a configuration, not a command line, so what the harness asserts is what a run with that configuration produces.

## Consequences

- The flag list of the process command is a list of generator settings, and that is a rule rather than a coincidence. A flag for a script-side setting is a policy change and needs its own ADR.
- If a field moves between the generator and the script namespaces, its flag moves with it: a generator field is flag-overridable, a script-side field is not.
- Naming carries the boundary. The usage text names the binary lazyam3 runs, and the configuration comments name the machine each binary value is valid on.
- An operator who wants a different render tool in the scripts edits the configuration file, not the command line. This is the same path that already applies to executor paths.

## Options

- **Flags for both binaries.** Rejected: an override for a value resolved elsewhere cannot be verified on the generating machine, and the asymmetry would be invisible in the script content.
- **No flags at all.** Rejected: generator settings are already flag-overridable, and a one-off run needs per-invocation paths without editing a config file.
- **A convenience flag for the script-side name.** Rejected: it breaks the rule that script content follows from the configuration file alone, and it produces two sources for one value.
