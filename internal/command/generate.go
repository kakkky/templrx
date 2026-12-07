package command

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/kakkky/templrx/internal/generator"
)

func generateCommand() *cli.Command {
	return &cli.Command{
		Name:      "generate",
		Usage:     "bind *_templ.go, compile templrx components, and write templrx.gen.js",
		ArgsUsage: "[module dir]",
		Description: `Run after templ generate. Writes templrx.gen.js and templrx.gen.d.ts to --out,
binds *_templ.go in place, creates tsconfig.json and the .ts of new
external components if missing. Files are only written when their content changes.

See ` + "`templrx docs show cli`" + `.`,
		Flags: []cli.Flag{
			outFlag(),
			&cli.BoolFlag{Name: "minify", Usage: "minify templrx.gen.js"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			dir := "."
			if cmd.Args().Len() > 0 {
				dir = cmd.Args().First()
			}
			return generate(dir, cmd.String("out"), cmd.Bool("minify"))
		},
	}
}

// generate runs templrx generate. build and dev use it too.
func generate(dir, out string, minify bool) error {
	return generator.Run(generator.Options{Dir: dir, Out: out, Minify: minify})
}
