// Package docs embeds the topic guides shown by `templrx docs`. The same
// Markdown files are read by people on GitHub and by coding agents through the
// CLI, so there is a single source of truth.
package docs

import (
	"bufio"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

//go:embed topics/*.md
var files embed.FS

// Topic is one guide. Description says when to read it; it is written for
// someone deciding which topic to open.
type Topic struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	body        string
}

// Body returns the Markdown without the frontmatter.
func (t Topic) Body() string {
	return t.body
}

// List returns every topic sorted by name.
func List() ([]Topic, error) {
	entries, err := fs.ReadDir(files, "topics")
	if err != nil {
		return nil, err
	}
	topics := make([]Topic, 0, len(entries))
	for _, e := range entries {
		t, err := load(e.Name())
		if err != nil {
			return nil, err
		}
		topics = append(topics, t)
	}
	sort.Slice(topics, func(i, j int) bool { return topics[i].Name < topics[j].Name })
	return topics, nil
}

// Show returns the topic with the given name.
func Show(name string) (Topic, error) {
	t, err := load(name + ".md")
	if err != nil {
		topics, _ := List()
		names := make([]string, len(topics))
		for i, t := range topics {
			names[i] = t.Name
		}
		return Topic{}, fmt.Errorf("no topic %q; available: %s", name, strings.Join(names, ", "))
	}
	return t, nil
}

func load(file string) (Topic, error) {
	b, err := files.ReadFile(path.Join("topics", file))
	if err != nil {
		return Topic{}, err
	}
	t := Topic{Name: strings.TrimSuffix(file, ".md")}
	text := string(b)
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return Topic{}, fmt.Errorf("%s: missing frontmatter", file)
	}
	front, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return Topic{}, fmt.Errorf("%s: unterminated frontmatter", file)
	}
	sc := bufio.NewScanner(strings.NewReader(front))
	for sc.Scan() {
		if v, ok := strings.CutPrefix(sc.Text(), "description:"); ok {
			t.Description = strings.Trim(strings.TrimSpace(v), `"`)
		}
	}
	if t.Description == "" {
		return Topic{}, fmt.Errorf("%s: frontmatter has no description", file)
	}
	t.body = strings.TrimLeft(body, "\n")
	return t, nil
}
