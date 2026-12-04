package runtime

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/a-h/templ"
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

func TestWriteStringMatchesEncodingJSON(t *testing.T) {
	for _, s := range []string{"", "plain", `q"uote\back`, "it's", "<a href=\"x\">&amp;</a>", "\n\r\t\x00\x1f", "日本語", "\u2028\u2029", "bad\xffutf8", "emoji 🙂"} {
		want, _ := json.Marshal(s)
		var b strings.Builder
		writeString(&b, s)
		if got := b.String(); got != strings.ReplaceAll(string(want), "'", `\u0027`) {
			t.Errorf("writeString(%q) = %s, encoding/json: %s", s, got, want)
		}
	}
}

func TestComponentPropsAttribute(t *testing.T) {
	var b strings.Builder
	c := Component("app.Item", []any{"it's <b>&</b>", []int{1, 2}}, templ.Raw("x"))
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	want := `<templrx-component data-name="app.Item" data-props='["it\u0027s \u003cb\u003e\u0026\u003c/b\u003e",[1,2]]'>x</templrx-component>`
	if b.String() != want {
		t.Errorf("got  %s\nwant %s", b.String(), want)
	}
}
