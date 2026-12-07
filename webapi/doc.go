// Package webapi defines the Web API (https://developer.mozilla.org/docs/Web/API)
// as Go interfaces. The interfaces are generated from the Web IDL of the web
// platform (see internal/webapigen). The values only exist on the client side,
// and handlers are never called on the server.
//
// For now, it defines only a part of the Web API, listed below. The members
// are also limited to those that Go types can express. Use an external
// component (templrx.Impl) for the APIs that are not here.
//
// # Events
//
// The events that event handlers receive (PointerEvent, KeyboardEvent,
// InputEvent, ...). Pass a function that takes the event to OnXxx to use them:
//
//	templrx.OnKeyDown(func(e webapi.KeyboardEvent) {
//		if e.Key() == "Enter" {
//			n++
//		}
//	})
//
// Only events that fire at elements are covered. Events that fire only at
// window or document (popstate, beforeunload, visibilitychange, ...) have no
// OnXxx, and their own types (PopStateEvent, BeforeUnloadEvent, ...) are not
// defined either.
//
// # Elements
//
// The main elements handled as the targets of events (HTMLInputElement,
// HTMLSelectElement, ...). Assert the Target of an event to use them:
//
//	templrx.OnInput(func(e webapi.InputEvent) {
//		v = e.Target().(webapi.HTMLInputElement).Value()
//	})
//
// Only Element, Node, EventTarget, and the following HTML elements, mostly
// around forms, are covered: HTMLElement, HTMLAnchorElement,
// HTMLButtonElement, HTMLFormElement, HTMLInputElement, HTMLOptionElement,
// HTMLSelectElement, and HTMLTextAreaElement. Handle other elements
// (HTMLDialogElement, ...) as HTMLElement.
package webapi

//go:generate go run ../internal/webapigen -root ..
