package templrx_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/kakkky/templrx"
	"github.com/kakkky/templrx/runtime"
)

var list = templrx.NewSlot[int]("todo-list")

func streamRequest() *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/todos", nil)
	r.Header.Set("Accept", "text/vnd.turbo-stream.html, text/html")
	return r
}

func TestRespond(t *testing.T) {
	board := runtime.Component("example.com/app.Board", []any{2}, templrx.Slot(list))
	tests := []struct {
		name    string
		updates []templrx.Update
		want    []string
	}{
		{
			name:    "Append adds to the slot",
			updates: []templrx.Update{templrx.Append(list, templ.Raw("<li>new</li>"))},
			want:    []string{`<turbo-stream action="append" target="todo-list"><template><li>new</li></template></turbo-stream>`},
		},
		{
			name:    "Prepend adds to the slot",
			updates: []templrx.Update{templrx.Prepend(list, templ.Raw("<li>new</li>"))},
			want:    []string{`<turbo-stream action="prepend" target="todo-list">`},
		},
		{
			name:    "Replace addresses the element by key",
			updates: []templrx.Update{templrx.Replace(list, 3, templ.Raw("<li>3</li>"))},
			want:    []string{`<turbo-stream action="replace" target="todo-list-3"><template><li>3</li></template></turbo-stream>`},
		},
		{
			name:    "Remove addresses the element by key",
			updates: []templrx.Update{templrx.Remove(list, 3)},
			want:    []string{`<turbo-stream action="remove" target="todo-list-3"><template></template></turbo-stream>`},
		},
		{
			name:    "Rerender sends props and keeps slot contents",
			updates: []templrx.Update{templrx.Rerender(board)},
			want: []string{
				`targets="templrx-component[data-name=&#34;example.com/app.Board&#34;][data-props]"`,
				`method="morph"`,
				`data-props="[2]"`,
				`<templrx-slot id="todo-list" data-rx-keep></templrx-slot>`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			if err := templrx.Respond(w, streamRequest(), tt.updates...); err != nil {
				t.Fatal(err)
			}
			if got := w.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/vnd.turbo-stream.html") {
				t.Errorf("Content-Type = %q", got)
			}
			for _, want := range tt.want {
				if !strings.Contains(w.Body.String(), want) {
					t.Errorf("body does not contain %q\n%s", want, w.Body.String())
				}
			}
		})
	}
}

func TestRespondRedirectsWithoutTurbo(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/todos", nil)
	r.Header.Set("Referer", "/todos?filter=done")
	w := httptest.NewRecorder()
	if err := templrx.Respond(w, r, templrx.Remove(list, 1)); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/todos?filter=done" {
		t.Errorf("got %d %q", w.Code, w.Header().Get("Location"))
	}
}

func TestRespondRejectsPlainComponents(t *testing.T) {
	w := httptest.NewRecorder()
	err := templrx.Respond(w, streamRequest(), templrx.Rerender(templ.Raw("<b>plain</b>")))
	if err == nil || !strings.Contains(err.Error(), "Rerender needs a component that uses templrx") {
		t.Fatalf("err = %v", err)
	}
	if w.Body.Len() != 0 {
		t.Errorf("nothing must be written on error, got %q", w.Body.String())
	}
}

func TestSlot(t *testing.T) {
	item := runtime.Component("example.com/app.Item", []any{1}, templ.Raw("x"))
	board := runtime.Component("example.com/app.Board", nil, templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return templrx.Slot(list).Render(templ.WithChildren(ctx, item), w)
	}))
	var b strings.Builder
	if err := board.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	// Components inside a slot hydrate on their own, so they carry props.
	want := `<templrx-slot id="todo-list"><templrx-component data-name="example.com/app.Item" data-props="[1]">x</templrx-component></templrx-slot>`
	if !strings.Contains(b.String(), want) {
		t.Errorf("got %s", b.String())
	}
}

func TestSlotKey(t *testing.T) {
	if got := templrx.SlotKey(list, 3)["id"]; got != "todo-list-3" {
		t.Errorf("got %v", got)
	}
}
