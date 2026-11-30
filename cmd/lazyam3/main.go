package main

import (
	context "context"
	errors "errors"
	os "os"
	"os/signal"
	syscall "syscall"

	"github.com/urfave/cli/v3"

	"github.com/Galdoba/lazyam3/internal/infra/commands"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	root := commands.Root()
	if err := root.Run(ctx, os.Args); err != nil {
		code := 1
		var ec cli.ExitCoder
		if errors.As(err, &ec) {
			code = ec.ExitCode()
		}
		return code
	}
	return 0
}
