// Package toolchain runs the external tools templrx works with: templ generate
// and go build. It knows how to find them, not when to run them; the order is
// decided by package command.
package toolchain

import (
	"fmt"
	"os"
	"os/exec"
)

// Templ runs templ generate. It prefers the version pinned with
// `go get -tool` (go tool templ), then a templ on PATH.
func Templ() error {
	if exec.Command("go", "tool", "-n", "templ").Run() == nil {
		return run("go", "tool", "templ", "generate")
	}
	if _, err := exec.LookPath("templ"); err != nil {
		return fmt.Errorf("templ not found: add it with `go get -tool github.com/a-h/templ/cmd/templ` or install it")
	}
	return run("templ", "generate")
}

// GoBuild runs go build with args (./... when empty).
func GoBuild(args ...string) error {
	if len(args) == 0 {
		args = []string{"./..."}
	}
	return run("go", append([]string{"build"}, args...)...)
}

// run streams the command's output to the terminal.
func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
