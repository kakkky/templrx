package command

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/kakkky/templrx/internal/generator"
)

func generateCommand() *cli.Command {
	return &cli.Command{
		Name:      "generate",
		Usage:     "instrument *_templ.go, compile browser components, and write templrx.gen.js",
		ArgsUsage: "[module dir]",
		Description: `Run after templ generate. Writes templrx.gen.js and templrx.gen.d.ts to --out,
instruments *_templ.go in place, creates tsconfig.json and the .ts of new
Externals if missing. Files are only written when their content changes.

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

// generate runs templrx generate and reports what it produced. build and dev
// use it too.
func generate(dir, out string, minify bool) error {
	res, err := generator.Run(generator.Options{
		Dir:    dir,
		Out:    out,
		Minify: minify,
		Log:    func(format string, args ...any) { fmt.Printf("templrx: "+format+"\n", args...) },
	})
	if err != nil {
		return err
	}
	fmt.Printf("templrx: %d component(s), %d external(s), instrumented %d file(s) -> %s (%d KB)\n",
		res.Components, res.Externals, len(res.Instrumented), res.BundlePath, res.BundleSize/1024)
	return nil
}
