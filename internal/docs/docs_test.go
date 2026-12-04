package docs

import (
	"strings"
	"testing"
)

func TestList(t *testing.T) {
	topics, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(topics) == 0 {
		t.Fatal("no topics")
	}
	for _, tp := range topics {
		if tp.Description == "" || strings.TrimSpace(tp.Body()) == "" {
			t.Errorf("%s: empty description or body", tp.Name)
		}
		if !strings.HasPrefix(tp.Body(), "# ") {
			t.Errorf("%s: body should start with a title", tp.Name)
		}
	}
}

func TestShow(t *testing.T) {
	tp, err := Show("getting-started")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(tp.Body(), "description:") {
		t.Error("frontmatter leaked into the body")
	}
	if _, err := Show("nope"); err == nil || !strings.Contains(err.Error(), "available: ") {
		t.Errorf("err = %v", err)
	}
}
