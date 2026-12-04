// Command templrx compiles templ components that use templrx to JavaScript.
//
// Run `templrx docs list` for the documentation.
package main

import (
	"context"
	"os"

	"github.com/kakkky/templrx/internal/command"
)

func main() {
	os.Exit(command.Run(context.Background(), os.Args))
}
