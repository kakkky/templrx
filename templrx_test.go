package templrx_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/kakkky/templrx"
	"github.com/kakkky/templrx/internal/testdata/testcomponents"
	"github.com/kakkky/templrx/runtime"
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
				`<style>templrx-component,templrx-external,templrx-slot{display:contents}</style>` +
				`<script type="module" src="/templrx.gen.js"></script>`,
		},
		{
			name: "src is escaped",
			src:  `/a"b.js`,
			want: `<meta name="turbo-refresh-method" content="morph">` +
				`<meta name="turbo-refresh-scroll" content="preserve">` +
				`<style>templrx-component,templrx-external,templrx-slot{display:contents}</style>` +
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
			component: templrx.Keyed(1, runtime.Component("test.Component", []any{1}, templ.Raw("x"))),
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
