package templrx

import (
	"context"
	"io"

	"github.com/a-h/templ"
	"github.com/kakkky/hotwire-go/turbo"
)

// Head loads the templrx bundle. Put it inside <head> of your layout:
//
//	<head>
//		@templrx.Head("/static/templrx.gen.js")
//	</head>
//
// src is the URL where templrx.gen.js is served.
func Head(src string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		// A redirect back to the same page is applied with morphing, so
		// components on it keep their state.
		for _, c := range []templ.Component{turbo.MetaRefreshMethodMorph(), turbo.MetaRefreshScrollPreserve()} {
			if err := c.Render(ctx, w); err != nil {
				return err
			}
		}
		_, err := io.WriteString(w, `<style>templrx-component,templrx-external,templrx-slot{display:contents}</style>`+
			`<script type="module" src="`+templ.EscapeString(src)+`"></script>`)
		return err
	})
}
