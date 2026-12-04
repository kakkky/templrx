// Package webapi provides browser APIs to Go code that runs in the browser.
// For now it holds the typed events that event handlers receive.
//
// The values only exist in the browser. On the server, handlers are never
// called.
//
// TODO: generate the bindings from WebIDL (see docs/architecture.md).
package webapi

// Event is the base of every DOM event.
type Event interface {
	PreventDefault()
	StopPropagation()
	// Type returns the event name such as "click".
	Type() string
}

// MouseEvent is passed to click handlers.
type MouseEvent interface {
	Event
	ClientX() float64
	ClientY() float64
	ShiftKey() bool
	AltKey() bool
	CtrlKey() bool
	MetaKey() bool
}

// InputEvent is passed to input handlers.
type InputEvent interface {
	Event
	// Value returns the value of the event target (input, textarea, select).
	Value() string
	// Checked returns the checked state of the event target (checkbox, radio).
	Checked() bool
}

// KeyboardEvent is passed to keyboard handlers.
type KeyboardEvent interface {
	Event
	Key() string
	Code() string
	Value() string
	ShiftKey() bool
	AltKey() bool
	CtrlKey() bool
	MetaKey() bool
}

// FocusEvent is passed to focus and blur handlers.
type FocusEvent interface {
	Event
	Value() string
}

// SubmitEvent is passed to submit handlers.
type SubmitEvent interface {
	Event
}
