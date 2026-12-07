package component_test

import (
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/kakkky/templrx/internal/component"
)

func TestComponent_Render(t *testing.T) {
	tests := []struct {
		name      string
		component templ.Component
		want      string
		wantErr   string
	}{
		{
			name:      "root writes name and props",
			component: component.NewComponent("test.Component", []any{1, "a"}, templ.Raw("x")),
			want:      `<templrx-component data-name="test.Component" data-props='[1,"a"]'>x</templrx-component>`,
		},
		{
			name:      "child writes only name",
			component: component.NewComponent("test.Outer", []any{1}, component.NewComponent("test.Inner", []any{2}, templ.Raw("x"))),
			want:      `<templrx-component data-name="test.Outer" data-props='[1]'><templrx-component data-name="test.Inner">x</templrx-component></templrx-component>`,
		},
		{
			name:      "func prop of root is an error",
			component: component.NewComponent("test.Component", []any{func() {}}, templ.Raw("")),
			wantErr:   "templrx: props of test.Component: a func prop",
		},
		{
			name:      "func prop of child is not written",
			component: component.NewComponent("test.Outer", []any{1}, component.NewComponent("test.Inner", []any{func() {}}, templ.Raw("x"))),
			want:      `<templrx-component data-name="test.Outer" data-props='[1]'><templrx-component data-name="test.Inner">x</templrx-component></templrx-component>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			err := tt.component.Render(t.Context(), &b)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := b.String(); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestComponent_Element(t *testing.T) {
	tests := []struct {
		name      string
		component *component.Component
		want      string
	}{
		{
			name:      "writes the name and props without the content",
			component: component.NewComponent("test.Component", []any{1}, templ.Raw("x")),
			want:      `<templrx-component data-name="test.Component" data-props='[1]'></templrx-component>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			if err := tt.component.Element().Render(t.Context(), &b); err != nil {
				t.Fatal(err)
			}
			if got := b.String(); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestToRoot(t *testing.T) {
	tests := []struct {
		name      string
		component templ.Component
		want      string
	}{
		{
			name:      "templrx component inside a root becomes a root",
			component: component.NewComponent("test.Outer", []any{1}, component.ToRoot(component.NewComponent("test.Inner", []any{2}, templ.Raw("x")))),
			want:      `<templrx-component data-name="test.Outer" data-props='[1]'><templrx-component data-name="test.Inner" data-props='[2]'>x</templrx-component></templrx-component>`,
		},
		{
			name:      "templrx component outside of any root stays a root",
			component: component.ToRoot(component.NewComponent("test.Inner", []any{2}, templ.Raw("x"))),
			want:      `<templrx-component data-name="test.Inner" data-props='[2]'>x</templrx-component>`,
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
