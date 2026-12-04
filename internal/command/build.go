package command

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/kakkky/templrx/internal/toolchain"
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
			return build(cmd.String("out"), cmd.Args().Slice())
		},
	}
}

// build runs the three steps in the order templrx depends on: templ writes
// *_templ.go, templrx instruments them and writes the bundle, then go build.
func build(out string, goArgs []string) error {
	if err := toolchain.Templ(); err != nil {
		return err
	}
	if err := generate(".", out, true); err != nil {
		return err
	}
	return toolchain.GoBuild(goArgs...)
}
