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
// TODO: Not implemented. The spec is not settled yet; the work is:
//
//   - replace the component returned by a templ component calling
//     templrx.Impl("./x.ts") with runtime.ExternalComponent
//   - give them a name and props
//   - resolve the .ts path against the directory of the *_templ.go file
package binder
