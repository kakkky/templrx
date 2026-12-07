package templrx_test

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/kakkky/templrx"
	"github.com/kakkky/templrx/internal/component"
	"github.com/kakkky/templrx/internal/testdata/testcomponents"
)

func TestHead(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "loads the bundle after the Turbo meta tags and the style",
			src:  "/templrx.gen.js",
			want: `<meta name="turbo-refresh-method" content="morph">` +
				`<meta name="turbo-refresh-scroll" content="preserve">` +
				`<style>templrx-component,templrx-external-component,templrx-slot{display:contents}</style>` +
				`<script type="module" src="/templrx.gen.js"></script>`,
		},
		{
			name: "src is escaped",
			src:  `/a"b.js`,
			want: `<meta name="turbo-refresh-method" content="morph">` +
				`<meta name="turbo-refresh-scroll" content="preserve">` +
				`<style>templrx-component,templrx-external-component,templrx-slot{display:contents}</style>` +
				`<script type="module" src="/a&#34;b.js"></script>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			if err := templrx.Head(tt.src).Render(t.Context(), &b); err != nil {
				t.Fatal(err)
			}
			if got := b.String(); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestSlot_Render(t *testing.T) {
	tests := []struct {
		name      string
		component templ.Component
		want      string
	}{
		{
			name:      "wraps the children in a templrx-slot with the id and keys",
			component: testcomponents.ListWithSlot([]int{1, 2}),
			want:      `<templrx-slot id="list"><li id="list-1"></li><li id="list-2"></li></templrx-slot>`,
		},
		{
			name:      "component in a slot is a root even inside another component",
			component: testcomponents.NestedWithSlot(),
			want:      `<templrx-component data-name="test.Outer" data-props='[1]'><templrx-slot id="list"><templrx-component data-name="test.Inner" data-props='[2]'>x</templrx-component></templrx-slot></templrx-component>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			if err := tt.component.Render(t.Context(), &b); err != nil {
				t.Fatal(err)
			}
			if got := b.String(); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

type namedKey int

func TestSlot_Key(t *testing.T) {
	tests := []struct {
		name  string
		attrs templ.Attributes
		want  templ.Attributes
	}{
		{
			name:  "id is the slot id and the key",
			attrs: templrx.NewSlot[int]("list").Key(3),
			want:  templ.Attributes{"id": "list-3"},
		},
		{
			name:  "string key",
			attrs: templrx.NewSlot[string]("list").Key("a"),
			want:  templ.Attributes{"id": "list-a"},
		},
		{
			name:  "key of a named type",
			attrs: templrx.NewSlot[namedKey]("list").Key(namedKey(7)),
			want:  templ.Attributes{"id": "list-7"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !maps.Equal(tt.attrs, tt.want) {
				t.Errorf("got %v, want %v", tt.attrs, tt.want)
			}
		})
	}
}

func TestKeyed(t *testing.T) {
	tests := []struct {
		name      string
		component templ.Component
		want      string
	}{
		{
			name:      "key is not written on the server",
			component: templrx.Keyed(1, component.NewComponent("test.Component", []any{1}, templ.Raw("x"))),
			want:      `<templrx-component data-name="test.Component" data-props='[1]'>x</templrx-component>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			if err := tt.component.Render(t.Context(), &b); err != nil {
				t.Fatal(err)
			}
			if got := b.String(); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestRespond(t *testing.T) {
	list := templrx.NewSlot[int]("list")
	tests := []struct {
		name         string
		headers      map[string]string
		actions      []templrx.Action
		wantCode     int
		wantLocation string
		wantBody     string
		wantErr      string
	}{
		{
			name:     "Append adds to the end of the slot",
			headers:  map[string]string{"Accept": "text/vnd.turbo-stream.html, text/html"},
			actions:  []templrx.Action{templrx.Append(list, templ.Raw("<li>new</li>"))},
			wantCode: http.StatusOK,
			wantBody: `<turbo-stream action="append" target="list"><template><li>new</li></template></turbo-stream>`,
		},
		{
			name:     "Prepend adds to the beginning of the slot",
			headers:  map[string]string{"Accept": "text/vnd.turbo-stream.html, text/html"},
			actions:  []templrx.Action{templrx.Prepend(list, templ.Raw("<li>new</li>"))},
			wantCode: http.StatusOK,
			wantBody: `<turbo-stream action="prepend" target="list"><template><li>new</li></template></turbo-stream>`,
		},
		{
			name:     "Replace targets the element by key",
			headers:  map[string]string{"Accept": "text/vnd.turbo-stream.html, text/html"},
			actions:  []templrx.Action{templrx.Replace(list, 3, templ.Raw("<li>3</li>"))},
			wantCode: http.StatusOK,
			wantBody: `<turbo-stream action="replace" target="list-3"><template><li>3</li></template></turbo-stream>`,
		},
		{
			name:     "Remove targets the element by key",
			headers:  map[string]string{"Accept": "text/vnd.turbo-stream.html, text/html"},
			actions:  []templrx.Action{templrx.Remove(list, 3)},
			wantCode: http.StatusOK,
			wantBody: `<turbo-stream action="remove" target="list-3"><template></template></turbo-stream>`,
		},
		{
			name:     "templrx component added to a slot is a root",
			headers:  map[string]string{"Accept": "text/vnd.turbo-stream.html, text/html"},
			actions:  []templrx.Action{templrx.Append(list, component.NewComponent("test.Item", []any{1}, templ.Raw("x")))},
			wantCode: http.StatusOK,
			wantBody: `<turbo-stream action="append" target="list"><template><templrx-component data-name="test.Item" data-props='[1]'>x</templrx-component></template></turbo-stream>`,
		},
		{
			name:     "Rerender sends only the name and props to the roots",
			headers:  map[string]string{"Accept": "text/vnd.turbo-stream.html, text/html"},
			actions:  []templrx.Action{templrx.Rerender(component.NewComponent("test.Board", []any{2}, testcomponents.ListWithSlot([]int{1})))},
			wantCode: http.StatusOK,
			wantBody: `<turbo-stream action="rerender" targets="templrx-component[data-name=&#34;test.Board&#34;][data-props]"><template>` +
				`<templrx-component data-name="test.Board" data-props='[2]'></templrx-component>` +
				`</template></turbo-stream>`,
		},
		{
			name:    "actions are written in order",
			headers: map[string]string{"Accept": "text/vnd.turbo-stream.html, text/html"},
			actions: []templrx.Action{
				templrx.Remove(list, 1),
				templrx.Append(list, templ.Raw("<li>2</li>")),
			},
			wantCode: http.StatusOK,
			wantBody: `<turbo-stream action="remove" target="list-1"><template></template></turbo-stream>` +
				`<turbo-stream action="append" target="list"><template><li>2</li></template></turbo-stream>`,
		},
		{
			name:    "Rerender of a component that is not a templrx component is an error and writes nothing",
			headers: map[string]string{"Accept": "text/vnd.turbo-stream.html, text/html"},
			actions: []templrx.Action{templrx.Remove(list, 1), templrx.Rerender(templ.Raw("<b>plain</b>"))},
			wantErr: "Rerender needs a templrx component",
		},
		{
			name:         "request not from templrx.gen.js is redirected to the path and query of the referer",
			headers:      map[string]string{"Accept": "text/html", "Referer": "http://example.com/page?tab=1"},
			actions:      []templrx.Action{templrx.Remove(list, 1)},
			wantCode:     http.StatusSeeOther,
			wantLocation: "/page?tab=1",
		},
		{
			name:         "referer whose path starts with // is not followed",
			headers:      map[string]string{"Accept": "text/html", "Referer": "http://example.com//evil.example/page"},
			actions:      []templrx.Action{templrx.Remove(list, 1)},
			wantCode:     http.StatusSeeOther,
			wantLocation: "/",
		},
		{
			name:         "request without a referer is redirected to /",
			headers:      map[string]string{"Accept": "text/html"},
			actions:      []templrx.Action{templrx.Remove(list, 1)},
			wantCode:     http.StatusSeeOther,
			wantLocation: "/",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/page", nil)
			for k, v := range tt.headers {
				r.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			err := templrx.Respond(w, r, tt.actions...)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
				}
				if w.Body.Len() != 0 {
					t.Errorf("body = %q, want empty", w.Body.String())
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if w.Code != tt.wantCode {
				t.Errorf("code = %d, want %d", w.Code, tt.wantCode)
			}
			if got := w.Header().Get("Location"); got != tt.wantLocation {
				t.Errorf("Location = %q, want %q", got, tt.wantLocation)
			}
			if tt.wantCode == http.StatusOK {
				if got := w.Header().Get("Content-Type"); got != "text/vnd.turbo-stream.html; charset=utf-8" {
					t.Errorf("Content-Type = %q", got)
				}
				if got := w.Body.String(); got != tt.wantBody {
					t.Errorf("got  %s\nwant %s", got, tt.wantBody)
				}
			}
		})
	}
}
