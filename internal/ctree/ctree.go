// Package ctree handles the position in the tree of templrx components
// (ctree).
//
// ctree is the tree of templrx components made of roots and their children. A
// templrx component rendered inside another templrx component is a child, and
// the others are roots. When rendering on the server, a root puts a value that
// marks children into the ctx it renders its contents with, and the templrx
// components inside see it and know they are children. The contents of a Slot
// remove that value, so the templrx components inside become new roots.
//
//	templ component
//	├── templrx component              // Root
//	│   ├── templrx component          // Child
//	│   │   └── templrx component      // Child
//	│   └── Slot
//	│       └── templrx component      // Root
//	└── templrx component              // Root
package ctree

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// childComponentKey is the key of the value in ctx that marks children.
type childComponentKey struct{}

// IsChildComponent reports whether a templrx component rendered with ctx is a
// child.
func IsChildComponent(ctx context.Context) bool {
	return ctx.Value(childComponentKey{}) != nil
}

// ToChildComponent renders c with the templrx components in it turned into
// children. A root uses it to render its contents.
func ToChildComponent(c templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return c.Render(context.WithValue(ctx, childComponentKey{}, true), w)
	})
}

// ToRootComponent renders c with the templrx components in it turned into
// roots.
func ToRootComponent(c templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return c.Render(context.WithValue(ctx, childComponentKey{}, nil), w)
	})
}
