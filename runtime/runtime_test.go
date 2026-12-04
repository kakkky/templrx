package runtime

import (
	"strings"
	"testing"
)

func TestEncodeProps(t *testing.T) {
	type item struct {
		Title string `json:"title"`
		Done  bool
		tags  []string
	}
	got, err := encodeProps([]any{1, "a\"b", []item{{Title: "x", tags: []string{"t"}}}, map[string]int{"b": 2, "a": 1}, nil}, false)
	if err != nil {
		t.Fatal(err)
	}
	want := `[1,"a\"b",[{"Title":"x","Done":false,"tags":["t"]}],{"a":1,"b":2},null]`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestEncodePropsFunc(t *testing.T) {
	if _, err := encodeProps([]any{func() {}}, false); err == nil || !strings.Contains(err.Error(), "func prop") {
		t.Errorf("err = %v", err)
	}
	got, err := encodeProps(map[string]any{"f": func() {}, "v": 1}, true)
	if err != nil || got != `{"v":1}` {
		t.Errorf("got %s, %v", got, err)
	}
}
