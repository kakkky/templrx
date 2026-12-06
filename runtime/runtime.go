package runtime

import (
	"github.com/a-h/templ"

	"github.com/kakkky/templrx/internal/component"
)

// Component wraps the output of c in a <templrx-component> element. In the
// browser, templrx.gen.js finds the element and runs it as the component
// named by data-name.
//
// A root (a component not inside another one) writes its props to
// data-props, and templrx.gen.js runs the component with them. A child is
// called while its parent runs and gets its props from the parent, so it
// writes only its name.
func Component(name string, props []any, c templ.Component) templ.Component {
	return component.NewComponent(name, props, c)
}

// ExternalComponent writes the empty <templrx-external-component> element of
// an external component. In the browser, templrx.gen.js finds the element and
// mounts the TypeScript implementation named by data-name. props are the
// arguments of the templ component, keyed by their names.
//
// src is not used when rendering. `templrx generate` reads it from the call to
// find the TypeScript file.
func ExternalComponent(name, src string, props map[string]any) templ.Component {
	return component.NewExternalComponent(name, props)
}
