// Package event handles the marker that the server writes on elements with
// event handlers.
package event

import "github.com/a-h/templ"

// Attr returns the attribute data-rx-on-{eventName} that the server-side
// render writes on an element with a handler for the event eventName.
//
// The attribute is the marker by which the client side finds handlers, and on
// the client side, eventAttrs of templrx.js writes the same attribute. The
// server writes it too, to reduce the DOM differences caused by the markers of
// event handlers on hydration.
func Attr(eventName string) templ.Attributes {
	return templ.Attributes{"data-rx-on-" + eventName: ""}
}
