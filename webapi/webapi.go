// Package webapi provides browser APIs to Go code that runs in the browser:
// the events that event handlers receive and the elements they come from.
//
//	templrx.OnInput(func(e webapi.InputEvent) {
//		title = e.Target().(webapi.HTMLInputElement).Value()
//	})
//
// The interfaces are generated from the Web IDL of the web platform (see
// internal/webapigen). The values only exist in the browser; on the server,
// handlers are never called.
package webapi

//go:generate go run ../internal/webapigen -root ..
