package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
)

func runBuild(args []string) error {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	out := fs.String("o", "", "output directory for templrx.gen.js and templrx.gen.d.ts (default: module root)")
	fs.Parse(args)
	goArgs := fs.Args()
	if len(goArgs) == 0 {
		goArgs = []string{"./..."}
	}
	if err := templGenerate(); err != nil {
		return err
	}
	if err := generateOnce(".", *out, true); err != nil {
		return err
	}
	return run("go", append([]string{"build"}, goArgs...)...)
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
