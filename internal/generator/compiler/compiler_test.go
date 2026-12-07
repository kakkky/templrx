package compiler_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/kakkky/templrx/internal/generator/binder"
	"github.com/kakkky/templrx/internal/generator/bundler"
	"github.com/kakkky/templrx/internal/generator/compiler"
)

// load copies testdata/app/<pkg> to a temporary module, binds its *_templ.go
// files there, and loads it.
func load(t *testing.T, pkg string) []*packages.Package {
	t.Helper()
	repo, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, pkg), os.DirFS(filepath.Join("testdata/app", pkg))); err != nil {
		t.Fatal(err)
	}
	gomod, err := os.ReadFile("testdata/app/go.mod")
	if err != nil {
		t.Fatal(err)
	}
	gomod = []byte(strings.Replace(string(gomod), "=> ../../../../..", "=> "+repo, 1))
	gosum, err := os.ReadFile("testdata/app/go.sum")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), gomod, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.sum"), gosum, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := binder.BindTemplFiles(root, "example.com/app"); err != nil {
		t.Fatal(err)
	}
	pkgs, err := packages.Load(&packages.Config{
		Dir:  root,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedModule,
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
	var names []string
	for _, c := range out.Components {
		names = append(names, c.Name)
	}
	if want := []string{"example.com/app/ok.Counter", "example.com/app/ok.Panel.Toggle", "example.com/app/ok.Dashboard", "example.com/app/ok.Search"}; !slices.Equal(names, want) {
		t.Fatalf("components = %v, want %v", names, want)
	}
	if len(out.Externals) != 1 || out.Externals[0].Name != "example.com/app/ok.Chart" || out.Externals[0].Src != "ok/chart.ts" {
		t.Fatalf("externals = %+v", out.Externals)
	}
	for _, want := range []string{
		"function ok$Counter(start, items, tags)",
		"const count = $templrx.state(() => start);",
		"count.value = ok$double(count.value);",
		"function ok$Label(it)",                                   // reachable plain templ component
		"function ok$double(n)",                                   // reachable helper
		`$templrx.registerComponent("example.com/app/ok.Counter"`, // hydration entry
		"new Map(Object.entries(x)",                               // map props are decoded
		`const picked = $templrx.persistedState("picked", () => tags, (x) => x == null ? null : new Map(`, // persisted maps are decoded from storage
		"\n$templrx.defineElements();\n",                                 // the module is the bundle entry
		`$templrx.eventAttrs("input", ((e) =>`,                           // generated event handlers
		`q.value = $b.webAPIAssert(e.target, "HTMLInputElement").value;`, // webapi getters and type assertions
		`$templrx.eventAttrs("pointerdown", ((e$1) =>`,                   // parameters get unique JS names
		`e$1.preventDefault();`,                                          // webapi methods
		`[b, ok] = $b.webAPIIs(t, "HTMLButtonElement");`,                 // comma-ok assertions
		`(b.disabled = true);`,                                           // webapi setters
		"function ok$Panel$Toggle(p, ids)",                               // method components take the receiver first
		"ok$Rows.Render(",                                                // a Slot is placed with its Render method
		"ok$Rows.Key(id)",                                                // and keys its elements with Key
		`$github_com_kakkky_templrx_runtime.ExternalComponent("example.com/app/ok.Chart", "./chart.ts", new Map(`, // external components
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

func TestCompileRejectsUnstorablePersistedState(t *testing.T) {
	_, err := compiler.Compile(load(t, "badpersist"), bundler.Shims{})
	if err == nil || !strings.Contains(err.Error(), "templrx.PersistedState cannot store func(): functions cannot be stored") {
		t.Fatalf("err = %v", err)
	}
}

func TestCompileRejectsClientSideCallsOutsideComponents(t *testing.T) {
	_, err := compiler.Compile(load(t, "badcall"), bundler.Shims{})
	if err == nil || !strings.Contains(err.Error(), "templrx.OnClick must be called in the body of a templ component, not in clickAttrs") {
		t.Fatalf("err = %v", err)
	}
}

func TestCompileRejectsFuncPropsOfRoots(t *testing.T) {
	_, err := compiler.Compile(load(t, "badfunc"), bundler.Shims{})
	if err == nil {
		t.Fatal("err = nil")
	}
	msgs := strings.Split(err.Error(), "\n")
	if len(msgs) != 2 {
		t.Fatalf("got %d errors, want 2 (Page and the Item in the Slot):\n%v", len(msgs), err)
	}
	for _, want := range []string{"onChange of Editor is a func", "onRemove of Item is a func"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err does not contain %q:\n%v", want, err)
		}
	}
}
