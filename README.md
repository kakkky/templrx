# templrx

**Reactive templ components, written in Go, running in the browser.**

templrx makes [templ](https://templ.guide) components interactive without writing JavaScript.
A component that declares state with `templrx.State` is compiled from Go to JavaScript and
hydrated in the browser. Everything else stays plain server-rendered templ, and your handlers do
not change.

```templ
templ Counter(start int) {
	{{ count := templrx.State(start) }}
	<button { templrx.OnClick(func() { count++ })... }>
		Clicked { strconv.Itoa(count) } times
	</button>
}
```

> [!WARNING]
> templrx is a proof of concept. APIs, generated code, and the supported Go subset will change.
> Do not use it in production yet.

## Why

- **One language, one type system.** Components, their state, and their event handlers are Go.
  The compiler checks the contract between a component and its callers.
- **SSR first.** Pages are rendered on the server by templ as before. Only the components that use
  templrx run in the browser, and they hydrate the HTML the server already sent.
- **No JSON APIs.** Talk to the server with plain HTML forms and links. Responses are HTML, applied
  with morphing ([Turbo](https://turbo.hotwired.dev) is bundled and hidden), and components keep
  their state across it.
- **Live updates without client code.** Push new props to every open page from a handler; components
  re-render and keep their local state.
- **Drop-in.** Add `templrx generate` after `templ generate` and one line to your layout.
- **TypeScript when you need it.** Wrap JS libraries as *Externals*; their props types are generated
  from the Go signature.

## Requirements

- Go 1.26+
- templ v0.3.1070 (the generated code shape is tied to templ's output)

## Getting started

Add templrx and its CLI to your module:

```sh
go get github.com/kakkky/templrx
go get -tool github.com/kakkky/templrx/cmd/templrx
```

Load the bundle in your layout:

```templ
templ Layout() {
	<html>
		<head>
			@templrx.Head("/static/templrx.gen.js")
		</head>
		<body>{ children... }</body>
	</html>
}
```

Generate, then serve `templrx.gen.js` like any other static file:

```sh
templ generate
go tool templrx generate -o ./static
```

That's it. Handlers keep calling `Page(...).Render(ctx, w)`.

## Guide

### Components

A component is a plain templ function. Using any templrx function in it makes it a component
that runs in the browser; callers do not need to know.

```templ
templ NewTodoForm(maxLength int) {
	{{ title := templrx.State("") }}
	{{ length := utf8.RuneCountInString(title) }}
	<form method="post" action="/todos" { templrx.OnSubmit(func() { title = "" })... }>
		<input name="title" value={ title } { templrx.OnInput(func(e dom.InputEvent) { title = e.Value() })... }/>
		<span>{ strconv.Itoa(length) }/{ strconv.Itoa(maxLength) }</span>
		<button disabled?={ strings.TrimSpace(title) == "" }>Add</button>
	</form>
}
```

- **Props** are the function arguments. The server encodes them into the page for hydration.
- **State** is declared with `{{ x := templrx.State(initial) }}` at the top level of the component
  and changed with plain assignment. Assigning re-renders the component.
- **`templrx.Persist(initial)`** is state that survives page navigation in the same tab.
- **Events**: `OnClick`, `OnDblClick`, `OnInput`, `OnChange`, `OnSubmit`, `OnKeyDown`, `OnKeyUp`,
  `OnFocus`, `OnBlur`. Handlers are `func()` or take a typed event from package
  [`dom`](./dom). After a handler runs, the component re-renders even if no state changed, so the
  DOM always reflects Go state.
- Plain Go helpers and plain templ components used by a browser component are compiled too.

### Server round trips

Use forms and links. After a form redirects back (303), the page is morphed and components that are
still on the page keep their state while receiving new props from the server.

### Partial navigation and lazy loading

```templ
@templrx.Frame("comments") {
	… <a href="/posts/1?page=2">Older</a>   // only this Frame is replaced
}

@templrx.Lazy("stats", "/stats") {
	<p>Loading…</p>                           // replaced by Frame("stats") from /stats
}
```

The server keeps rendering full pages; the browser takes the Frame with the same id out of the
response. Frames are server-side markup: put browser components inside a Frame, not the other way
around.

### Live updates

```go
hub := templrx.NewHub() // templrx.WithStreamBroker(redisbroker.NewStreamBroker(rdb)) for several processes
mux.Handle(hub.Path(), hub.Handler())
handler := hub.Middleware(mux)

// in a handler or a worker
hub.Push(ctx, "todos", components.TodoBoard(vm))
```

```templ
@templrx.Subscribe(ctx, "todos")
```

`Push` sends new props to every instance of the component on pages subscribed to the channel. The
components re-render in place and keep their state, exactly like after a form round trip. Updates
travel over server-sent events; subscriptions are signed and bound to the browser session.

`Push` is built on `templrx.Rerender(component)`, a Turbo Stream that sends new props to the
component. Use it directly to answer a form submission without a redirect
(`turbo.StreamHeader(w)` then `templrx.Rerender(c).Render(ctx, w)`).

Sending new props is the only way the server changes a component: its DOM is derived from props
and state. Around components, any Turbo Stream action of
[hotwire-go](https://github.com/kakkky/hotwire-go) works with DOM ids, and appended HTML may
contain components, which hydrate on insertion.

### Externals (TypeScript)

When you need a JS library or a browser API that templrx does not expose, declare an External:

```templ
templ Sortable(onMove func(fromID, toID int)) {
	@templrx.External("./sortable.ts") {
		{ children... }
	}
}
```

```ts
import { defineExternal } from "templrx";
import type { Sortable } from "templrx:types"; // generated from the Go signature

export default defineExternal<Sortable>((host, props, { onUpdate, onUnmount }) => {
	// mount: set up the library on host (or host's children)
	// props.onMove(1, 2) calls the Go closure and re-renders
	onUnmount(() => {/* clean up */});
});
```

- Externals are called like any component. Go closures are passed as JS functions.
- Without children, the contents of the box belong to TS and are never morphed. With children,
  Go renders them and TS only attaches behavior.
- `props` always holds the latest values; `onUpdate(prev => …)` runs when non-function props change.
- npm packages are resolved from `node_modules` by esbuild and bundled (not exercised by the example yet).

### CLI

```
templrx generate [-o dir] [-minify] [dir]   rewrite *_templ.go, compile, bundle, generate TS types
templrx build [-o dir] [-- go build args]   templ generate → templrx generate -minify → go build
templrx dev [-o dir] package                watch .templ/.go/.ts, regenerate, restart the server
```

`templrx generate` writes:

| File | What |
| --- | --- |
| `*_templ.go` | templ's output, with hydration markers injected into browser components (idempotent) |
| `templrx.gen.js` | one ES module: compiled components, the runtime, Turbo, and External TS |
| `templrx.gen.d.ts` | types for `"templrx"` and `"templrx:types"` |
| `tsconfig.json` | created once at the module root if missing |

## How it works

1. `templ generate` produces `*_templ.go` as usual.
2. `templrx generate` wraps the return value of every component that uses templrx with
   `runtime.Boundary`, which writes `<templrx-component data-name=… data-props=…>` around it on the
   server.
3. It loads the module with full type information and compiles the browser components, and every
   function they reach, from Go to JS. Go values map to plain JS values (numbers, strings, arrays,
   `Map`, objects). The standard library and templ's runtime are replaced with small JS shims.
4. In the browser, the custom element hydrates: it runs the compiled component with the decoded
   props, morphs the result into the DOM, and delegates events to the Go closures.

Turbo-related server pieces (meta tags, frames, streams, SSE, signed subscriptions) are built on
[hotwire-go](https://github.com/kakkky/hotwire-go). You never use Turbo concepts directly.

## Supported Go in browser components

Supported: basic types, structs, slices, arrays, maps, pointers to structs, closures, methods on
module types, generics (erased), `if`/`for`/`range`/`switch`/`defer`, labeled `break`/`continue`,
and these packages: `fmt` (Sprint/Sprintf/Errorf), `strconv`, `strings`, `slices`, `errors`, `math`,
`unicode/utf8`.

Not yet: goroutines and channels, type switches and assertions, `fallthrough`, `goto`, interfaces
implemented by module types, other packages. Unsupported code is reported by `templrx generate`
with its position.

Semantic differences to keep in mind: `append` and slice expressions copy instead of sharing a
backing array; integers are JS numbers (no overflow wrapping, 53-bit precision).

## Example

[`examples/todo-app`](./examples/todo-app) is a small todo app with a layered layout, showing
state, persisted state, nested components, plain templ components compiled on demand, an External
written in TypeScript, form round trips, live updates across tabs, a lazy frame, and a frame that
navigates on its own.

```sh
cd examples/todo-app
make run
```

## Status and roadmap

This is a PoC. See [docs/brainstorm.md](./docs/brainstorm.md) for the design direction and
[docs/poc-notes.md](./docs/poc-notes.md) for the decisions made while building the PoC.

Next up: keys for lists, goroutines (structured to the component lifetime), event functions
generated from WebIDL, typed browser API bindings, and browser reload in `templrx dev`.
