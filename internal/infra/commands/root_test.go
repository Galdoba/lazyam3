package commands

import "testing"

func TestRootExposesConfigFlagAndProcessSubcommand(t *testing.T) {
	root := Root()

	foundConfig := false
	for _, flag := range root.Flags {
		for _, name := range flag.Names() {
			if name == "config" {
				foundConfig = true
			}
		}
	}
	if !foundConfig {
		t.Error("root must expose the config flag")
	}

	foundProcess := false
	for _, cmd := range root.Commands {
		if cmd.Name == "process" {
			foundProcess = true
		}
	}
	if !foundProcess {
		t.Error("root must expose the process subcommand")
	}
}
