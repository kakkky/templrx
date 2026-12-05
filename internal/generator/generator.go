// Package generator implements `templrx generate`. It adds code to the output
// of `templ generate` with binder, compiles templrx components to JS, and
// bundles them into one file.
package generator

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/kakkky/templrx/internal/generator/binder"
)

type Options struct {
	// Dir is any directory inside the target Go module.
	Dir string
}

func Run(opts Options) error {
	modAbsPath, modName, err := resolveModule(opts.Dir)
	if err != nil {
		return err
	}
	boundFilePaths, err := binder.BindTemplFiles(modAbsPath, modName)
	if err != nil {
		return err
	}
	for _, path := range boundFilePaths {
		fmt.Printf("templrx: bound %s\n", path)
	}
	// TODO: Type-check the packages and compile templrx components to JS with compiler.
	// TODO: Bundle them into templrx.gen.js with bundler and write it.
	return nil
}

// resolveModule returns the absolute path of the directory of the Go module
// containing dir, and the module name (the module of go.mod).
func resolveModule(dir string) (modAbsPath, modName string, err error) {
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Dir}}\t{{.Path}}")
	cmd.Dir = dir
	// With a go.work, go list -m returns all the modules of the workspace, so
	// GOWORK=off limits it to the module containing dir.
	cmd.Env = append(os.Environ(), "GOWORK=off")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("go list -m: %w: %s", err, stderr.Bytes())
	}
	modAbsPath, modName, _ = strings.Cut(strings.TrimSpace(string(out)), "\t")
	// Outside a module (no go.mod in dir or its parents), go list -m does not
	// fail but returns a pseudo module command-line-arguments with an empty
	// directory.
	if modAbsPath == "" {
		return "", "", fmt.Errorf("%s is not inside a Go module", dir)
	}
	return modAbsPath, modName, nil
}
