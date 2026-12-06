package component

import (
	"math"
	"strings"
	"testing"
)

func TestProps_encode(t *testing.T) {
	type value struct {
		Name string `json:"name"`
		Flag bool
		tags []string
	}
	n := 1

	tests := []struct {
		name    string
		props   []any
		want    string
		wantErr string
	}{
		{
			name:  "bools, integers, and strings",
			props: []any{true, -1, uint8(2), "a"},
			want:  `[true,-1,2,"a"]`,
		},
		{
			name:  "array is written as a JSON array",
			props: []any{[2]int{1, 2}},
			want:  `[[1,2]]`,
		},
		{
			name:  "struct fields keep declared names including unexported ones",
			props: []any{value{Name: "x", tags: []string{"t"}}},
			want:  `[{"Name":"x","Flag":false,"tags":["t"]}]`,
		},
		{
			name:  "map keys are sorted and written as strings",
			props: []any{map[int]string{2: "a", 10: "b"}},
			want:  `[{"10":"b","2":"a"}]`,
		},
		{
			name:  "nil values are null and an empty slice is not",
			props: []any{nil, []int(nil), []int{}, map[string]int(nil), (*int)(nil), (func())(nil)},
			want:  `[null,null,[],null,null,null]`,
		},
		{
			name:  "pointer is written as the value it points to",
			props: []any{&n},
			want:  `[1]`,
		},
		{
			name:  "floats are shortest and NaN and Inf are null",
			props: []any{0.1, 1e6, math.NaN(), math.Inf(1)},
			want:  `[0.1,1e+06,null,null]`,
		},
		{
			name:  "quote and HTML characters in strings are escaped",
			props: []any{"it's <b>&</b>"},
			want:  `["it\u0027s \u003cb\u003e\u0026\u003c/b\u003e"]`,
		},
		{
			name:    "func is an error",
			props:   []any{func() {}},
			wantErr: "a func prop",
		},
		{
			name:    "func nested in a struct is an error",
			props:   []any{struct{ F func() }{F: func() {}}},
			wantErr: "a func prop",
		},
		{
			name:    "unsupported type is an error",
			props:   []any{make(chan int)},
			wantErr: "unsupported prop type",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := props[[]any]{value: tt.props}.encode()
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}
