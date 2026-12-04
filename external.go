package templrx

import (
	"github.com/a-h/templ"

	"github.com/kakkky/templrx/runtime"
)

// External declares a component implemented in TypeScript.
//
//	templ MarkdownEditor(value string, onChange func(doc string)) {
//		@templrx.External("./markdown_editor.ts")
//	}
//
// The arguments of the enclosing templ function become the props of the TS
// implementation. src is relative to the .templ file.
//
// `templrx generate` rewrites this call so that it carries the name and the
// props. Without it, only the box and the children are rendered.
func External(src string) templ.Component {
	return runtime.External("", src, true, nil)
}
