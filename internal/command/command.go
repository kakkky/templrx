// Package command defines the templrx command line: its subcommands, flags,
// help, and the routes to the built-in documentation. The work itself is done
// by package generator (templrx generate) and package toolchain (templ and go).
package command

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/urfave/cli/v3"
)

const docsHint = "Documentation: run `templrx docs list` to see the topics and `templrx docs show <topic>` to read one."

// Run runs the command line and returns the process exit code.
func Run(ctx context.Context, args []string) int {
	if err := New().Run(ctx, args); err != nil {
		fmt.Fprintln(os.Stderr, "templrx:", err)
		fmt.Fprintln(os.Stderr, "For common errors and fixes, run `templrx docs show troubleshooting`.")
		return 1
	}
	return 0
}

// New returns the root command.
func New() *cli.Command {
	cli.VersionPrinter = func(cmd *cli.Command) {
		fmt.Fprintf(cmd.Root().Writer, "templrx %s\n%s\n", cmd.Root().Version, docsHint)
	}
	return &cli.Command{
		Name:    "templrx",
		Usage:   "make templ components reactive by compiling them to JavaScript",
		Version: version(),
		Description: `templrx instruments the files produced by templ generate, compiles the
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
