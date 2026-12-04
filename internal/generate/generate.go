// Package generate implements `templrx generate`: rewrite the files produced
// by `templ generate`, compile browser components to JS, bundle them, and
// generate the TS types of Externals.
package generate

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/kakkky/templrx/internal/bundle"
	"github.com/kakkky/templrx/internal/compiler"
	"github.com/kakkky/templrx/internal/jsruntime"
	"github.com/kakkky/templrx/internal/rewrite"
	"github.com/kakkky/templrx/internal/tsgen"
)

const (
	bundleName     = "templrx.gen.js"
	typesName      = "templrx.gen.d.ts"
	componentsName = "templrx.components.gen.js"
)

type Options struct {
	// Dir is any directory inside the target Go module.
	Dir string
	// Out is the directory for templrx.gen.js and templrx.gen.d.ts. Relative
	// paths are resolved against the module root. Defaults to the module root.
	Out    string
	Minify bool
	// Log receives progress messages. May be nil.
	Log func(format string, args ...any)
}

type Result struct {
	Rewritten  []string
	Components int
	Externals  int
	BundlePath string
	BundleSize int
}

func Run(opts Options) (*Result, error) {
	logf := opts.Log
	if logf == nil {
		logf = func(string, ...any) {}
	}
	root, modPath, err := findModule(opts.Dir)
	if err != nil {
		return nil, err
	}
	out := opts.Out
	if out == "" {
		out = root
	} else if !filepath.IsAbs(out) {
		out = filepath.Join(root, out)
	}

	res := &Result{}
	if res.Rewritten, err = rewriteAll(root, modPath); err != nil {
		return nil, err
	}

	pkgs, err := load(root)
	if err != nil {
		return nil, err
	}
	compiled, err := compiler.Compile(pkgs, jsruntime.Shims{})
	if err != nil {
		return nil, err
	}
	// If something (e.g. a templ watcher) rewrote *_templ.go while we were
	// loading, the bundle would silently miss components.
	if stale, err := rewriteAll(root, modPath); err != nil {
		return nil, err
	} else if len(stale) > 0 {
		return nil, fmt.Errorf("%s changed while templrx generate was running; run it again", strings.Join(stale, ", "))
	}
	res.Components = len(compiled.Components)
	res.Externals = len(compiled.Externals)
	for _, ext := range compiled.Externals {
		created, err := scaffoldExternal(root, ext)
		if err != nil {
			return nil, err
		}
		if created != "" {
			logf("created %s", created)
		}
	}

	if err := os.MkdirAll(out, 0o755); err != nil {
		return nil, err
	}
	// The compiled components are written to a file so they can be read and
	// debugged; the bundle starts from it.
	componentsPath := filepath.Join(out, componentsName)
	if err := writeIfChanged(componentsPath, []byte(compiled.JS)); err != nil {
		return nil, err
	}
	js, err := bundle.Build(bundle.Options{ModuleRoot: root, Entry: componentsPath, Minify: opts.Minify})
	if err != nil {
		return nil, err
	}
	dts, err := tsgen.Generate(compiled.Externals)
	if err != nil {
		return nil, err
	}

	res.BundlePath = filepath.Join(out, bundleName)
	res.BundleSize = len(js)
	if err := writeIfChanged(res.BundlePath, js); err != nil {
		return nil, err
	}
	if err := writeIfChanged(filepath.Join(out, typesName), []byte(dts)); err != nil {
		return nil, err
	}
	if err := ensureTSConfig(root, out, logf); err != nil {
		return nil, err
	}
	return res, nil
}

func findModule(dir string) (root, modPath string, err error) {
	dir, err = filepath.Abs(dir)
	if err != nil {
		return "", "", err
	}
	for d := dir; ; d = filepath.Dir(d) {
		b, err := os.ReadFile(filepath.Join(d, "go.mod"))
		if err == nil {
			sc := bufio.NewScanner(bytes.NewReader(b))
			for sc.Scan() {
				if p, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "module "); ok {
					return d, strings.Trim(strings.TrimSpace(p), `"`), nil
				}
			}
			return "", "", fmt.Errorf("%s: no module directive", filepath.Join(d, "go.mod"))
		}
		if filepath.Dir(d) == d {
			return "", "", fmt.Errorf("no go.mod found in %s or its parents", dir)
		}
	}
}

func rewriteAll(root, modPath string) ([]string, error) {
	var rewritten []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != root && (name == "vendor" || name == "node_modules" || name == "testdata" || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			if path != root {
				if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
					return filepath.SkipDir // another module
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, "_templ.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relDir, _ := filepath.Rel(root, filepath.Dir(path))
		pkgPath := modPath
		if relDir != "." {
			pkgPath += "/" + filepath.ToSlash(relDir)
		}
		out, err := rewrite.File(path, src, pkgPath, relDir)
		if err != nil {
			return err
		}
		if !bytes.Equal(out, src) {
			if err := os.WriteFile(path, out, 0o644); err != nil {
				return err
			}
			rewritten = append(rewritten, path)
		}
		return nil
	})
	return rewritten, err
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

// scaffoldExternal writes a starting point for the TypeScript of ext when the
// file does not exist yet, so that declaring an External in templ is the
// first step. It returns the path of the created file, or "".
func scaffoldExternal(root string, ext compiler.External) (string, error) {
	path := filepath.Join(root, filepath.FromSlash(ext.Src))
	if _, err := os.Stat(path); err == nil {
		return "", nil
	}
	if filepath.Ext(path) != ".ts" {
		return "", fmt.Errorf("%s: External source does not exist", path)
	}
	name := ext.Name[strings.LastIndex(ext.Name, ".")+1:]
	src := fmt.Sprintf(`import { defineExternal } from "templrx";
import type { %[1]s } from "templrx:types";

export default defineExternal<%[1]s>((host, props, { onUpdate, onUnmount }) => {
	// TODO: implement %[1]s. Render into host (or attach behavior to its children).
});
`, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, []byte(src), 0o644)
}

func ensureTSConfig(root, out string, logf func(string, ...any)) error {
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
	logf("created %s", path)
	return os.WriteFile(path, []byte(cfg), 0o644)
}
