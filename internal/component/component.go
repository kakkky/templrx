// Package component is the server side of templrx components.
//
// templrx components form a tree of roots and their children. A templrx
// component rendered inside another templrx component is a child, and the
// others are roots. When rendering on the server, a root puts a value that
// marks children into the ctx it renders its contents with, and the templrx
// components inside see it and know they are children. The contents of a Slot
// remove that value with ToRoot, so the templrx components inside become new
// roots.
//
//	templ component
//	├── templrx component              // Root
//	│   ├── templrx component          // Child
//	│   │   └── templrx component      // Child
//	│   └── Slot
//	│       └── templrx component      // Root
//	└── templrx component              // Root
package component

import (
	"context"
	"fmt"
	"html"
	"io"

	"github.com/a-h/templ"
)

// childKey is the key of the value in ctx that marks children.
type childKey struct{}

// Component is the server side of a templrx component. It wraps the output in
// a <templrx-component> element.
type Component struct {
	name  string
	props props[[]any]
	inner templ.Component
}

// NewComponent creates a templrx component with the name name, the props
// values, and the contents inner.
func NewComponent(name string, values []any, inner templ.Component) *Component {
	return &Component{name: name, props: props[[]any]{value: values}, inner: inner}
}

// Name returns the name by which the client side identifies the component.
// templrx.Rerender uses it to choose the targets.
func (b *Component) Name() string {
	return b.name
}

// Element returns the element of this templrx component. An element has only
// the name and the props, and does not render the contents.
// templrx.Rerender uses it to send only the name and the props to the client
// side.
func (b *Component) Element() *Component {
	return &Component{name: b.name, props: b.props, inner: templ.NopComponent}
}

// Render wraps the contents, writing the name and the props for a root, and
// only the name for a child.
func (b *Component) Render(ctx context.Context, w io.Writer) error {
	if ctx.Value(childKey{}) != nil {
		// Child: the props come from the parent, so only the name.
		if _, err := io.WriteString(w, `<templrx-component data-name="`+html.EscapeString(b.name)+`">`); err != nil {
			return err
		}
	} else {
		// Root: also write the props the browser needs to start running it.
		encoded, err := b.props.encode()
		if err != nil {
			return fmt.Errorf("templrx: props of %s: %w", b.name, err)
		}
		if _, err := io.WriteString(w, `<templrx-component data-name="`+html.EscapeString(b.name)+`" data-props='`+encoded+`'>`); err != nil {
			return err
		}
		// templrx components inside the root are its children.
		ctx = context.WithValue(ctx, childKey{}, true)
	}
	if err := b.inner.Render(ctx, w); err != nil {
		return err
	}
	_, err := io.WriteString(w, `</templrx-component>`)
	return err
}

// ToRoot renders c with the templrx components in it turned into roots.
func ToRoot(c templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return c.Render(context.WithValue(ctx, childKey{}, nil), w)
	})
}
