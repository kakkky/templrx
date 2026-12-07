// Package binder adds code to the *_templ.go files produced by
// `templ generate` that binds the HTML rendered on the server to the code on
// the client side.
//
// The output of templ only renders HTML, so on its own the client side does
// not know what to run on which element. binder gives the templ components
// that render something run on the client side two things:
//
//   - a name: points to the code to run on the client side
//   - props: the values passed to that code when it runs
//
// How they are given differs between templrx components and external
// components. The sections below describe each.
//
// Within templrx generate, binder runs after templ generate and before the
// compiler type-checks the packages. The compiler finds what to compile by
// the calls binder added (runtime.Component, runtime.ExternalComponent).
//
// # templrx components
//
// A templ component that calls a templrx feature handling client-side state
// or events (State and the like) becomes a templrx component. binder wraps
// the component it returns with runtime.Component, giving it a name and
// props.
//
//	return templrxruntime.Component("example.com/app.Counter", []any{start}, templruntime.GeneratedTemplate(...))
//
// The name and the props work as follows.
//
//   - name (package path.function name, or package path.type name.method
//     name for a method): the client side looks up the compiled component by
//     this name
//   - props (the arguments of the function, or the receiver and the
//     arguments for a method): written to data-props for a root, and the
//     client side starts running it with them
//
// # External components
//
// A templ component that calls templrx.Impl becomes an external component. Its
// TypeScript implementation makes the contents, so binder replaces the whole
// component it returns with runtime.ExternalComponent and discards the body
// templ generated.
//
//	return templrxruntime.ExternalComponent("example.com/app.Chart", "./chart.ts", map[string]any{"values": values})
//
// The name, the src, and the props work as follows.
//
//   - name: the same as for templrx components
//   - src: as written in Impl. The compiler resolves it relative to the
//     .templ file
//   - props: a map keyed by the names of the parameters. Unnamed and _
//     parameters are left out. A method also puts its receiver if it has a
//     name
//
// Anything else in the component (elements, children, State, and so on) is
// discarded with the body. If Impl is called more than once, the first one is
// used. A non-string-literal argument of Impl is an error.
package binder
