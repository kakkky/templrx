package compiler_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/kakkky/templrx/internal/generator"
	"github.com/kakkky/templrx/internal/generator/bundler"
	"github.com/kakkky/templrx/internal/generator/compiler"
)

// load loads testdata/app/<pkg> with its _templ.go files instrumented in memory.
func load(t *testing.T, pkg string) []*packages.Package {
	t.Helper()
	root, err := filepath.Abs("testdata/app")
	if err != nil {
		t.Fatal(err)
	}
	overlay := map[string][]byte{}
	files, _ := filepath.Glob(filepath.Join(root, pkg, "*_templ.go"))
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out, err := generator.Instrument(f, src, "example.com/app/"+pkg, pkg)
		if err != nil {
			t.Fatal(err)
		}
		overlay[f] = out
	}
	pkgs, err := packages.Load(&packages.Config{
		Dir:     root,
		Overlay: overlay,
		Mode:    packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
	}, "./"+pkg)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) == 0 {
		t.Fatal("no packages loaded")
	}
	for _, p := range pkgs {
		for _, e := range p.Errors {
			t.Fatal(e)
		}
	}
	return pkgs
}

func TestCompile(t *testing.T) {
	out, err := compiler.Compile(load(t, "ok"), bundler.Shims{})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Components) != 2 || out.Components[0].Name != "example.com/app/ok.Counter" {
		t.Fatalf("components = %+v", out.Components)
	}
	for _, want := range []string{
		"function ok$Counter(start, items, tags)",
		"const count = $templrx.state(() => start);",
		"count.value = ok$double(count.value);",
		"function ok$Label(it)",                                                          // reachable plain templ component
		"function ok$double(n)",                                                          // reachable helper
		`$templrx.registerComponent("example.com/app/ok.Counter"`,                        // hydration entry
		"new Map(Object.entries(x)",                                                      // map props are decoded
		"const picked = $templrx.persist(() => tags, (x) => x == null ? null : new Map(", // persisted maps are decoded from storage
		"\n$templrx.defineElements();\n",                                                 // the module is the bundle entry
		`$templrx.eventAttrs("input", ((e) =>`,                                           // generated event handlers
		`q.value = $b.webAPIAssert(e.target, "HTMLInputElement").value;`,                 // webapi getters and type assertions
		`$templrx.eventAttrs("pointerdown", ((e$1) =>`,                                   // parameters get unique JS names
		`e$1.preventDefault();`,                                                          // webapi methods
		`[b, ok] = $b.webAPIIs(t, "HTMLButtonElement");`,                                 // comma-ok assertions
		`(b.disabled = true);`,                                                           // webapi setters
	} {
		if !strings.Contains(out.JS, want) {
			t.Errorf("output does not contain %q\n%s", want, out.JS)
		}
	}
}

func TestCompileRejectsConditionalState(t *testing.T) {
	_, err := compiler.Compile(load(t, "bad"), bundler.Shims{})
	if err == nil || !strings.Contains(err.Error(), "templrx.State must be assigned with := at the top level of a component") {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(err.Error(), "bad_templ.go:") {
		t.Errorf("error has no position: %v", err)
	}
}

func TestCompileRejectsUnstorablePersist(t *testing.T) {
	_, err := compiler.Compile(load(t, "badpersist"), bundler.Shims{})
	if err == nil || !strings.Contains(err.Error(), "templrx.Persist cannot store func(): functions cannot be stored") {
		t.Fatalf("err = %v", err)
	}
}
