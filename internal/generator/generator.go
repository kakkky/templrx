// Package generator implements `templrx generate`. It adds code to the output
// of `templ generate` with binder, compiles templrx components to JS, bundles
// them into one file, and generates the TS types of external components.
package generator

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/kakkky/templrx/internal/generator/binder"
	"github.com/kakkky/templrx/internal/generator/bundler"
	"github.com/kakkky/templrx/internal/generator/compiler"
)

const (
	bundleName = "templrx.gen.js"
	typesName  = "templrx.gen.d.ts"
)

type Options struct {
	// Dir is any directory inside the target Go module.
	Dir string
	// Out is the directory for templrx.gen.js and templrx.gen.d.ts. Relative
	// paths are resolved against the module root. Defaults to the module root.
	Out    string
	Minify bool
}

func Run(opts Options) error {
	modAbsPath, modName, err := resolveModule(opts.Dir)
	if err != nil {
		return err
	}
	out := opts.Out
	if out == "" {
		out = modAbsPath
	} else if !filepath.IsAbs(out) {
		out = filepath.Join(modAbsPath, out)
	}

	boundFilePaths, err := binder.BindTemplFiles(modAbsPath, modName)
	if err != nil {
		return err
	}
	for _, path := range boundFilePaths {
		fmt.Printf("templrx: bound %s\n", path)
	}

	pkgs, err := load(modAbsPath)
	if err != nil {
		return err
	}
	compiled, err := compiler.Compile(pkgs, bundler.Shims{})
	if err != nil {
		return err
	}
	// If something (e.g. a templ watcher) rewrote *_templ.go while we were
	// loading, the bundle would silently miss components.
	if stale, err := binder.BindTemplFiles(modAbsPath, modName); err != nil {
		return err
	} else if len(stale) > 0 {
		return fmt.Errorf("%s changed while templrx generate was running; run it again", strings.Join(stale, ", "))
	}
	for _, ext := range compiled.Externals {
		created, err := scaffoldExternal(modAbsPath, ext)
		if err != nil {
			return err
		}
		if created != "" {
			fmt.Printf("templrx: created %s\n", created)
		}
	}

	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	js, err := bundler.Build(bundler.Options{ModuleRoot: modAbsPath, ComponentsJS: compiled.JS, Minify: opts.Minify})
	if err != nil {
		return err
	}
	dts, err := generateDTS(compiled.Externals)
	if err != nil {
		return err
	}

	bundlePath := filepath.Join(out, bundleName)
	if err := writeIfChanged(bundlePath, js); err != nil {
		return err
	}
	if err := writeIfChanged(filepath.Join(out, typesName), []byte(dts)); err != nil {
		return err
	}
	if err := ensureTSConfig(modAbsPath, out); err != nil {
		return err
	}
	fmt.Printf("templrx: %d templrx component(s), %d external component(s) -> %s (%d KB)\n",
		len(compiled.Components), len(compiled.Externals), bundlePath, len(js)/1024)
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
	stdout, err := cmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("go list -m: %w: %s", err, stderr.Bytes())
	}
	modAbsPath, modName, _ = strings.Cut(strings.TrimSpace(string(stdout)), "\t")
	// Outside a module (no go.mod in dir or its parents), go list -m does not
	// fail but returns a pseudo module command-line-arguments with an empty
	// directory.
	if modAbsPath == "" {
		return "", "", fmt.Errorf("%s is not inside a Go module", dir)
	}
	return modAbsPath, modName, nil
}

func load(root string) ([]*packages.Package, error) {
	cfg := &packages.Config{
		Dir:  root,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedModule,
	}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, err
	}
	// go/packages reports some module problems (e.g. "updates to go.mod
	// needed") as an empty result instead of an error.
	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no Go packages could be loaded from %s; check that `go build ./...` works there (e.g. run `go mod tidy`)", root)
	}
	var errs []error
	for _, p := range pkgs {
		for _, e := range p.Errors {
			errs = append(errs, e)
		}
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("loading packages: %w", errors.Join(errs...))
	}
	return pkgs, nil
}

func writeIfChanged(path string, data []byte) error {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return nil
	}
	return os.WriteFile(path, data, 0o644)
}

// scaffoldExternal writes a starting point for the TypeScript implementation
// of ext when the file does not exist yet, so that calling templrx.Impl in
// templ is the first step. It returns the path of the created file, or "".
func scaffoldExternal(root string, ext compiler.External) (string, error) {
	path := filepath.Join(root, filepath.FromSlash(ext.Src))
	if _, err := os.Stat(path); err == nil {
		return "", nil
	}
	if filepath.Ext(path) != ".ts" {
		return "", fmt.Errorf("%s: the TypeScript implementation of %s does not exist", path, ext.Name)
	}
	name := ext.Name[strings.LastIndex(ext.Name, ".")+1:]
	src := fmt.Sprintf(`import { defineExternal } from "templrx";
import type { %[1]s } from "templrx:types";

export default defineExternal<%[1]s>((host, props, { onUpdate, onUnmount }) => {
	// TODO: implement %[1]s. Make the contents of host.
});
`, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, []byte(src), 0o644)
}

func ensureTSConfig(root, out string) error {
	path := filepath.Join(root, "tsconfig.json")
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	rel, _ := filepath.Rel(root, filepath.Join(out, typesName))
	cfg := fmt.Sprintf(`{
  "compilerOptions": {
    "target": "ES2022",
    "module": "ESNext",
    "moduleResolution": "Bundler",
    "lib": ["ES2022", "DOM", "DOM.Iterable"],
    "strict": true,
    "noEmit": true,
    "skipLibCheck": true
  },
  "include": ["**/*.ts", %q],
  "exclude": ["node_modules"]
}
`, filepath.ToSlash(rel))
	fmt.Printf("templrx: created %s\n", path)
	return os.WriteFile(path, []byte(cfg), 0o644)
}
