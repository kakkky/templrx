package templrx

import (
	"context"
	"io"

	"github.com/a-h/templ"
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
		_, err := io.WriteString(w, `<meta name="turbo-refresh-method" content="morph">`+
			`<meta name="turbo-refresh-scroll" content="preserve">`+
			`<style>templrx-component,templrx-external{display:contents}</style>`+
			`<script type="module" src="`+templ.EscapeString(src)+`"></script>`)
		return err
	})
}
