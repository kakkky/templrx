package component_test

import (
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/kakkky/templrx/internal/component"
)

func TestExternalComponent_Render(t *testing.T) {
	tests := []struct {
		name      string
		component templ.Component
		want      string
		wantErr   string
	}{
		{
			name:      "root writes name and props by name",
			component: component.NewExternalComponent("test.External", map[string]any{"done": 1, "total": 2}),
			want:      `<templrx-external-component data-name="test.External" data-props='{"done":1,"total":2}'></templrx-external-component>`,
		},
		{
			name:      "child writes only name",
			component: component.NewComponent("test.Component", []any{1}, component.NewExternalComponent("test.External", map[string]any{"done": 1})),
			want:      `<templrx-component data-name="test.Component" data-props='[1]'><templrx-external-component data-name="test.External"></templrx-external-component></templrx-component>`,
		},
		{
			name:      "func prop of child is not written",
			component: component.NewComponent("test.Component", []any{1}, component.NewExternalComponent("test.External", map[string]any{"onChange": func() {}})),
			want:      `<templrx-component data-name="test.Component" data-props='[1]'><templrx-external-component data-name="test.External"></templrx-external-component></templrx-component>`,
		},
		{
			name:      "external component in a Slot is a root",
			component: component.NewComponent("test.Component", []any{1}, component.ToRoot(component.NewExternalComponent("test.External", map[string]any{"done": 1}))),
			want:      `<templrx-component data-name="test.Component" data-props='[1]'><templrx-external-component data-name="test.External" data-props='{"done":1}'></templrx-external-component></templrx-component>`,
		},
		{
			name:      "func prop of root is an error",
			component: component.NewExternalComponent("test.External", map[string]any{"onChange": func() {}}),
			wantErr:   "templrx: props of test.External: a func prop",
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
