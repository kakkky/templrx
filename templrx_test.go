package templrx_test

import (
	"strings"
	"testing"

	"github.com/kakkky/templrx"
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
