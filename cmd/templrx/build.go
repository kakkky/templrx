package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/urfave/cli/v3"
)

func buildCommand() *cli.Command {
	return &cli.Command{
		Name:      "build",
		Usage:     "templ generate, templrx generate --minify, then go build",
		ArgsUsage: "[-- go build args]",
		Description: `Arguments after -- are passed to go build (default ./...).

Example:
   templrx build -o assets/dist -- -o bin/server ./cmd/server`,
		Flags: []cli.Flag{outFlag()},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			goArgs := cmd.Args().Slice()
			if len(goArgs) == 0 {
				goArgs = []string{"./..."}
			}
			if err := templGenerate(); err != nil {
				return err
			}
			if err := generateOnce(".", cmd.String("out"), true); err != nil {
				return err
			}
			return run("go", append([]string{"build"}, goArgs...)...)
		},
	}
}

// templGenerate prefers the templ version pinned with `go get -tool`.
func templGenerate() error {
	if exec.Command("go", "tool", "-n", "templ").Run() == nil {
		return run("go", "tool", "templ", "generate")
	}
	if _, err := exec.LookPath("templ"); err != nil {
		return fmt.Errorf("templ not found: add it with `go get -tool github.com/a-h/templ/cmd/templ` or install it")
	}
	return run("templ", "generate")
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
