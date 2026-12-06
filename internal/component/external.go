package component

import (
	"context"
	"fmt"
	"html"
	"io"
)

// ExternalComponent is the server side of an external component. It writes an
// empty <templrx-external-component> element, and the client side finds the
// TypeScript implementation by data-name and mounts it on the element. The
// TypeScript implementation makes the contents of the element.
type ExternalComponent struct {
	name  string
	props props[map[string]any]
}

// NewExternalComponent creates an external component with the name name and
// the props values, keyed by the names of the props.
func NewExternalComponent(name string, values map[string]any) *ExternalComponent {
	return &ExternalComponent{name: name, props: props[map[string]any]{value: values}}
}

// Render writes the element, with the name and the props for a root, and only
// the name for a child.
func (e *ExternalComponent) Render(ctx context.Context, w io.Writer) error {
	if ctx.Value(childKey{}) != nil {
		// Child: the props come from the parent templrx component, so only the
		// name.
		_, err := io.WriteString(w, `<templrx-external-component data-name="`+html.EscapeString(e.name)+`"></templrx-external-component>`)
		return err
	}
	// Root: also write the props the client side mounts it with.
	encoded, err := e.props.encode()
	if err != nil {
		return fmt.Errorf("templrx: props of %s: %w", e.name, err)
	}
	_, err = io.WriteString(w, `<templrx-external-component data-name="`+html.EscapeString(e.name)+`" data-props='`+encoded+`'></templrx-external-component>`)
	return err
}
