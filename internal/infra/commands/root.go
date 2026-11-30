package commands

import (
	context "context"
	fmt "fmt"

	"github.com/urfave/cli/v3"

	"github.com/Galdoba/lazyam3/internal/app"
)

// Root builds the CLI command graph. It takes no arguments and returns the
// root command. The container is created inside so the dependency graph is
// readable from the point of creation.
func Root() *cli.Command {
	modules := app.New()

	root := &cli.Command{
		Name: "", // empty — urfave/cli will substitute the binary name
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Usage:   "path to config file (overrides env and default)",
			},
		},
		ExitErrHandler: func(_ context.Context, c *cli.Command, err error) {
			if modules.Logger != nil {
				modules.Logger.Error("execution failed", "error", err)
			} else {
				_, _ = fmt.Fprintf(c.ErrWriter, "error: %s\n", err)
			}
		},
		Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			if err := modules.Init(cmd.String("config")); err != nil {
				return ctx, err
			}
			return ctx, nil
		},
		After: func(ctx context.Context, cmd *cli.Command) error {
			return modules.Shutdown()
		},
		Commands: []*cli.Command{
			CMDProcess(modules),
		},
	}

	return root
}
