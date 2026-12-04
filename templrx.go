// Package templrx makes templ components reactive.
//
// A templ component that calls any function of this package (State, Persist,
// OnClick, ...) becomes a component that also runs in the browser. Run
// `templrx generate` after `templ generate` to compile those components to
// JavaScript and to inject the hydration markers into the generated Go code.
//
// On the server every function here is inert: State returns its initial value
// and the event functions only emit marker attributes.
package templrx

// State declares a piece of component state and returns its initial value.
//
// Assigning to the returned variable re-renders the component in the browser:
//
//	{{ count := templrx.State(0) }}
//	<button { templrx.OnClick(func() { count++ })... }>{ count }</button>
//
// State must be called at the top level of a component body (not inside if,
// for, or a closure).
func State[T any](initial T) T {
	return initial
}

// Persist is like State, but the value is kept in the browser tab's
// sessionStorage: it survives page navigation and reloads in the same tab, and
// starts from initial in a new tab.
//
// The value must survive a JSON round trip: no functions, channels, or
// interfaces, and map keys must be strings or integers. The server always
// renders the initial value, so the stored value appears once the component
// hydrates.
func Persist[T any](initial T) T {
	return initial
}
