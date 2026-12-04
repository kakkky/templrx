package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kakkky/templrx/internal/generator/compiler"
)

func TestScaffoldExternal(t *testing.T) {
	root := t.TempDir()
	ext := compiler.External{Name: "example.com/app/ui.Chart", Src: "ui/chart.ts"}

	created, err := scaffoldExternal(root, ext)
	if err != nil {
		t.Fatal(err)
	}
	if created != filepath.Join(root, "ui", "chart.ts") {
		t.Fatalf("created = %q", created)
	}
	b, err := os.ReadFile(created)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`import type { Chart } from "templrx:types";`, `defineExternal<Chart>(`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("scaffold does not contain %q\n%s", want, b)
		}
	}

	// An existing file is never touched.
	if err := os.WriteFile(created, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if again, err := scaffoldExternal(root, ext); err != nil || again != "" {
		t.Fatalf("again = %q, %v", again, err)
	}
	if b, _ := os.ReadFile(created); string(b) != "mine" {
		t.Errorf("existing file was overwritten: %q", b)
	}
}

func TestLoadFailsWhenNothingLoads(t *testing.T) {
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(filepath.Join(repo, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	// templ is only an indirect dependency here, so the go command wants
	// go.mod updated, and go/packages returns no packages and no error.
	root := t.TempDir()
	files := map[string]string{
		"go.mod":  "module example.com/broken\n\ngo 1.26.0\n\nrequire github.com/kakkky/templrx v0.0.0\n\nreplace github.com/kakkky/templrx => " + repo + "\n",
		"go.sum":  string(sum),
		"main.go": "package main\n\nimport _ \"github.com/a-h/templ\"\n\nfunc main() {}\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, err = load(root)
	if err == nil || !strings.Contains(err.Error(), "no Go packages could be loaded") {
		t.Fatalf("err = %v", err)
	}
}
