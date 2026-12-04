// Command templrx compiles templ components that use templrx to JavaScript.
//
// Run `templrx docs list` for the documentation.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/urfave/cli/v3"
)

const docsHint = "Documentation: run `templrx docs list` to see the topics and `templrx docs show <topic>` to read one."

func main() {
	if err := newApp().Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "templrx:", err)
		fmt.Fprintln(os.Stderr, "For common errors and fixes, run `templrx docs show troubleshooting`.")
		os.Exit(1)
	}
}

func newApp() *cli.Command {
	cli.VersionPrinter = func(cmd *cli.Command) {
		fmt.Fprintf(cmd.Root().Writer, "templrx %s\n%s\n", cmd.Root().Version, docsHint)
	}
	return &cli.Command{
		Name:    "templrx",
		Usage:   "make templ components reactive by compiling them to JavaScript",
		Version: version(),
		Description: `templrx rewrites the files produced by templ generate, compiles the
components that use templrx to JavaScript, and bundles them into
templrx.gen.js. Run it after templ generate.

` + docsHint + `
Coding agents: read ` + "`templrx docs show overview`" + ` before changing code that uses templrx.`,
		Commands: []*cli.Command{
			generateCommand(),
			buildCommand(),
			devCommand(),
			docsCommand(),
		},
	}
}

// version reports the module version when installed with go install or
// go get -tool, and "dev" for local builds.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func outFlag() cli.Flag {
	return &cli.StringFlag{
		Name:    "out",
		Aliases: []string{"o"},
		Usage:   "directory for templrx.gen.js and templrx.gen.d.ts (default: module root)",
	}
}
