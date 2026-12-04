package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kakkky/templrx/internal/compiler"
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
