package templrx

import (
	"context"
	"io"

	"github.com/a-h/templ"
	"github.com/kakkky/hotwire-go/turbo"
)

// State declares a piece of component state and returns its initial value.
//
// A templ component that calls State becomes a templrx component and is
// treated as a component that runs on the client side. `templrx generate`
// compiles the Go code in the component to JavaScript, and the component is
// hydrated and runs in the browser.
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

// PersistedState declares a piece of component state and returns its initial
// value. The value is stored under key in the browser's localStorage, so it
// survives navigation, reloads, and closing the tab. Without a stored value, it
// starts from initial.
//
// A templ component that calls PersistedState becomes a templrx component and
// is treated as a component that runs on the client side. `templrx generate`
// compiles the Go code in the component to JavaScript, and the component is
// hydrated and runs in the browser.
//
// Assigning to the returned variable re-renders the component in the browser:
//
//	{{ theme := templrx.PersistedState("theme", "light") }}
//	<button { templrx.OnClick(func() { theme = "dark" })... }>{ theme }</button>
//
// PersistedState must be called at the top level of a component body (not
// inside if, for, or a closure).
//
// key must not overlap with the key of another PersistedState.
//
// The value is stored in localStorage as JSON, so it must survive a JSON round
// trip: no functions, channels, or interfaces, and map keys must be strings or
// integers.
//
// The server always renders initial, so the stored value appears once the
// component hydrates.
func PersistedState[T any](key string, initial T) T {
	return initial
}

// Head loads the templrx bundle. Put it inside <head> of your layout:
//
//	<head>
//		@templrx.Head("/templrx.gen.js")
//	</head>
//
// src is the URL where templrx.gen.js is served. `templrx generate` writes
// templrx.gen.js to the directory given by --out (the module root by default),
// so pass the URL that serves that file.
func Head(src string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		// Turbo settings. Both apply when a form submission redirects back to
		// the same page (a page refresh).
		//   - turbo-refresh-method=morph: by default the whole <body> is
		//     replaced and every <templrx-component> is recreated, so components
		//     hydrate again from data-props and lose the values of their State.
		//     Morphing applies only the differences and keeps the existing
		//     elements, so components keep running with their state.
		//   - turbo-refresh-scroll=preserve: together with morphing, makes the
		//     page after a submission look updated in place rather than
		//     reloaded. Without it, the page scrolls back to the top.
		for _, c := range []templ.Component{turbo.MetaRefreshMethodMorph(), turbo.MetaRefreshScrollPreserve()} {
			if err := c.Render(ctx, w); err != nil {
				return err
			}
		}
		// templrx elements only mark the boundaries of components, so keep them
		// out of the layout.
		style := `<style>templrx-component,templrx-external,templrx-slot{display:contents}</style>`
		script := `<script type="module" src="` + templ.EscapeString(src) + `"></script>`
		_, err := io.WriteString(w, style+script)
		return err
	})
}
