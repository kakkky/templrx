package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func runApp(t *testing.T, args ...string) (string, error) {
	t.Helper()
	app := newApp()
	var out bytes.Buffer
	app.Writer = &out
	app.ErrWriter = &out
	err := app.Run(context.Background(), append([]string{"templrx"}, args...))
	return out.String(), err
}

func TestDocsList(t *testing.T) {
	out, err := runApp(t, "docs", "list")
	if err != nil {
		t.Fatal(err)
	}
	var topics []struct{ Name, Description string }
	if err := json.Unmarshal([]byte(out), &topics); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if len(topics) == 0 || topics[0].Description == "" {
		t.Errorf("topics = %+v", topics)
	}
}

func TestDocsShow(t *testing.T) {
	out, err := runApp(t, "docs", "show", "overview")
	if err != nil || !strings.HasPrefix(out, "# Overview") {
		t.Fatalf("err = %v\n%s", err, out)
	}
}

// Help and version route readers to the documentation.
func TestDocsAreDiscoverable(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"--version"}} {
		out, err := runApp(t, args...)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, "templrx docs list") {
			t.Errorf("%v does not mention `templrx docs list`:\n%s", args, out)
		}
	}
}
