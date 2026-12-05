package runtime

import (
	"math"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestComponent(t *testing.T) {
	type value struct {
		Name string `json:"name"`
		Flag bool
		tags []string
	}
	n := 1

	tests := []struct {
		name      string
		component templ.Component
		want      string
		wantErr   string
	}{
		{
			name:      "root writes name and props",
			component: Component("test.Component", []any{1, "a"}, templ.Raw("x")),
			want:      `<templrx-component data-name="test.Component" data-props='[1,"a"]'>x</templrx-component>`,
		},
		{
			name:      "child writes only name",
			component: Component("test.Outer", []any{1}, Component("test.Inner", []any{2}, templ.Raw("x"))),
			want:      `<templrx-component data-name="test.Outer" data-props='[1]'><templrx-component data-name="test.Inner">x</templrx-component></templrx-component>`,
		},
		{
			name:      "struct fields keep declared names including unexported ones",
			component: Component("test.Component", []any{value{Name: "x", tags: []string{"t"}}}, templ.Raw("")),
			want:      `<templrx-component data-name="test.Component" data-props='[{"Name":"x","Flag":false,"tags":["t"]}]'></templrx-component>`,
		},
		{
			name:      "map keys are sorted and written as strings",
			component: Component("test.Component", []any{map[int]string{2: "a", 10: "b"}}, templ.Raw("")),
			want:      `<templrx-component data-name="test.Component" data-props='[{"10":"b","2":"a"}]'></templrx-component>`,
		},
		{
			name:      "nil values are null and an empty slice is not",
			component: Component("test.Component", []any{nil, []int(nil), []int{}, map[string]int(nil), (*int)(nil)}, templ.Raw("")),
			want:      `<templrx-component data-name="test.Component" data-props='[null,null,[],null,null]'></templrx-component>`,
		},
		{
			name:      "pointer is written as the value it points to",
			component: Component("test.Component", []any{&n}, templ.Raw("")),
			want:      `<templrx-component data-name="test.Component" data-props='[1]'></templrx-component>`,
		},
		{
			name:      "floats are shortest and NaN and Inf are null",
			component: Component("test.Component", []any{0.1, 1e6, math.NaN(), math.Inf(1)}, templ.Raw("")),
			want:      `<templrx-component data-name="test.Component" data-props='[0.1,1e+06,null,null]'></templrx-component>`,
		},
		{
			name:      "quote and HTML characters in strings are escaped",
			component: Component("test.Component", []any{"it's <b>&</b>"}, templ.Raw("")),
			want:      `<templrx-component data-name="test.Component" data-props='["it\u0027s \u003cb\u003e\u0026\u003c/b\u003e"]'></templrx-component>`,
		},
		{
			name:      "func prop of root is an error",
			component: Component("test.Component", []any{func() {}}, templ.Raw("")),
			wantErr:   "func prop",
		},
		{
			name:      "unsupported prop type is an error",
			component: Component("test.Component", []any{make(chan int)}, templ.Raw("")),
			wantErr:   "unsupported prop type",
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
