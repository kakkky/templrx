// Package templrx makes templ components reactive.
//
// A templ component that calls any function of this package (State, PersistedState,
// OnClick, ...) becomes a component that also runs in the browser. Run
// `templrx generate` after `templ generate` to compile those components to
// JavaScript and to inject the hydration markers into the generated Go code.
//
// On the server every function here is inert: State returns its initial value
// and the event functions only emit marker attributes.
package templrx
