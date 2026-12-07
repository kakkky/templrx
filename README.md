# templrx

**Reactive templ components, written in Go, running on the client side.**

templrx makes [templ](https://templ.guide) components interactive without writing JavaScript.
A templ component that declares state with `templrx.State` becomes a templrx component: it is
compiled from Go to JavaScript and hydrated on the client side. Everything else stays plain server-rendered templ, and your handlers do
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
- **SSR first.** Pages are rendered on the server by templ as before. Only templrx components also
  run on the client side, and they hydrate the HTML the server already sent.
- **No JSON APIs.** Talk to the server with plain HTML forms and links. Responses are HTML, applied
  with morphing ([Turbo](https://turbo.hotwired.dev) is bundled and hidden), and components keep
  their state across it.
- **Small server updates.** A handler answers a form with just what changed: a row appended to a
  list, one row replaced, new props for a component. No redirect, no re-reading the whole list.
- **Drop-in.** Add `templrx generate` after `templ generate` and one line to your layout.
- **TypeScript when you need it.** Wrap JS libraries as *external components*; their props types
  are generated from the Go signature.

## Documentation

The guides ship inside the CLI and always match the installed version:

```sh
go tool templrx docs list          # topics as JSON (name, description)
go tool templrx docs show overview # one topic as Markdown
```

The same files live in [`internal/docs/topics`](./internal/docs/topics). For coding agents there is
one skill, [`skills/templrx`](./skills/templrx/SKILL.md), which reads the docs through the CLI.

## Requirements

- Go 1.26+
- templ v0.3.1118 (the generated code shape is tied to templ's output)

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

A templrx component is a plain templ component. Calling `State`, `PersistedState`, or an event
handler in its body makes it a templrx component that also runs on the client side; callers do not
need to know. Methods (`templ (p Panel) Toggle()`) work too, with the receiver as part of the
props.

```templ
templ NewTodoForm(maxLength int) {
	{{ title := templrx.State("") }}
	{{ length := utf8.RuneCountInString(title) }}
	<form method="post" action="/todos" { templrx.OnSubmit(func() { title = "" })... }>
		<input name="title" value={ title } { templrx.OnInput(func(e webapi.InputEvent) { title = e.Target().(webapi.HTMLInputElement).Value() })... }/>
		<span>{ strconv.Itoa(length) }/{ strconv.Itoa(maxLength) }</span>
		<button disabled?={ strings.TrimSpace(title) == "" }>Add</button>
	</form>
}
```

- **Props** are the arguments. For a root (a templrx component not inside another one, or one in a
  Slot) the server encodes them into the page for hydration, so they must be JSON values (no funcs);
  unexported struct fields are written too, so keep values the page must not see out of them. A
  child gets its props, funcs included, from its parent on the client side.
- **State** is declared with `{{ x := templrx.State(initial) }}` at the top level of the component
  and changed with plain assignment. Assigning re-renders the component.
- **`templrx.PersistedState(key, initial)`** is state kept in `localStorage` under `key`: it
  survives navigation, reloads, and closing the tab. Its value must be JSON-serializable (checked
  at compile time), and keys must not overlap.
- **Events**: one handler per DOM event (`OnClick`, `OnInput`, `OnPointerDown`, `OnFocus`, ... 133
  in all), generated from the web platform's data. Handlers are `func()` or take the typed event
  from package [`webapi`](./webapi), whose methods map to the browser's properties and methods
  (`e.Target().(webapi.HTMLInputElement).Value()`; `e.CurrentTarget()` is the element with the
  handler). After a handler runs, the component re-renders even if no state changed, so the DOM
  always reflects Go state.
- Plain Go helpers and plain templ components used by a templrx component are compiled too. Call
  `State`, `PersistedState`, and event handlers in the body of the templ component itself;
  `templrx generate` reports calls in helper functions.

### Server round trips

Use forms and links. Answer a form either with a redirect back (303), after which the page is
morphed and templrx components keep their state, or with actions (see below).

### Partial navigation

templrx does not provide Frames. For a region that navigates on its own, use `turbo.Frame` from
[hotwire-go](https://github.com/kakkky/hotwire-go); Turbo is already in the bundle that
`templrx.Head` loads:

```templ
@turbo.Frame("comments") {
	… <a href="/posts/1?page=2">Older</a>   // only this Frame is replaced
}
```

Put templrx components inside a Frame, not the other way around.

### Who owns what

A page has four kinds of regions:

- **Plain templ**, rendered by the server. Changed by navigation (and Turbo Frames).
- **templrx components**, rendered by Go on the client side from props and state. Changed by user
  events (state) and by the server (new props).
- **Slots**, holes inside a templrx component whose contents belong to the server. Changed by the
  server, item by item.
- **External components**, rendered by TypeScript.

A templrx component never re-renders the contents of a Slot or of an external component placed in
it.

### Slots and server updates

Define a Slot once and share it between templ and handlers. The key type is an integer or a
string type:

```go
// TodoList is the list of todos owned by the server, keyed by todo ID.
var TodoList = templrx.NewSlot[int]("todo-list")
```

Place it in a templrx component with `@TodoList { ... }`. The caller passes the initial contents as
children:

```templ
templ TodoBoard(counts TodoCounts) {
	{{ filter := templrx.PersistedState("todo-filter", "all") }}
	… filter buttons, counts …
	<ul data-filter={ filter }>
		@TodoList {
			{ children... }
		}
	</ul>
}

templ TodoRow(t TodoItem) {
	<li { TodoList.Key(t.ID)... }>{ t.Title }</li>
}
```

```templ
@components.TodoBoard(counts) {
	for _, t := range todos {
		@components.TodoRow(t)
	}
}
```

Answer forms with `templrx.Respond` and `templrx.Action`s:

```go
templrx.Respond(w, r,
	templrx.Append(components.TodoList, components.TodoRow(t)),     // or Prepend
	templrx.Rerender(components.TodoBoard(counts)),                 // new props, state kept
)
templrx.Respond(w, r, templrx.Replace(components.TodoList, t.ID, components.TodoRow(t)))
templrx.Respond(w, r, templrx.Remove(components.TodoList, id))
```

- `Append`, `Prepend`, `Replace`, and `Remove` change the Slot. `Key` gives each element an id
  derived from the Slot and the key, so `Replace` and `Remove` address it without hand-written ids,
  and `NewSlot[int]` makes the key type checked.
- `Rerender(component)` re-renders every root of a templrx component with new props. Only the name
  and the props are sent (a Turbo Stream custom action); state is kept and Slots inside keep their
  contents.
- A Slot follows the same rules as the rest of the page, because both belong to the server.
  templrx components in it (e.g. a delete button in each row) are roots and work like components
  anywhere on the page, including rows added later.
- Requests that do not come from templrx.gen.js (JavaScript disabled) are redirected (303) to the
  path of the referring page.

Turbo-related pieces are built on [hotwire-go](https://github.com/kakkky/hotwire-go); you do not use
it directly. templrx does not deliver anything over SSE or WebSockets.

### External components (TypeScript)

When you need a JS library or a browser API that templrx does not expose, implement the templ
component in TypeScript with `templrx.Impl`:

```templ
templ ProgressRing(done int, total int) {
	{{ templrx.Impl("./progress_ring.ts") }}
}
```

```ts
import { defineExternal } from "templrx";
import type { ProgressRing } from "templrx:types"; // generated from the Go signature

export default defineExternal<ProgressRing>((host, props, { onUpdate, onUnmount }) => {
	// mount: make the contents of host
	onUpdate(() => {/* props.done / props.total changed: redraw */});
	onUnmount(() => {/* clean up */});
});
```

- Write the templ declaration first: when the `.ts` file does not exist yet, `templrx generate`
  creates a starting point that already imports the generated props type.
- External components are called like any templ component, and the props are passed by name. As a
  child of a templrx component, Go closures are passed as JS functions; as a root, the props come
  from the server and cannot include funcs.
- The TypeScript implementation makes all the contents of the `<templrx-external-component>`
  element, which are never morphed. Anything else written in the templ component is not rendered.
- `props` always holds the latest values; `onUpdate(prev => …)` runs when non-function props change.
- npm packages are resolved from `node_modules` by esbuild and bundled (not exercised by the example yet).

### CLI

```
templrx generate [--out DIR] [--minify] [DIR]   bind *_templ.go, compile, bundle, generate TS types
templrx build [--out DIR] [-- GO_BUILD_ARGS]    templ generate → templrx generate --minify → go build
templrx dev [--out DIR] PACKAGE                 watch .templ/.go/.ts, regenerate, restart the server
templrx docs list | show TOPIC                  built-in documentation
```

Run `templrx <command> --help` for details, or `templrx docs show cli`.

`templrx generate` writes:

| File | What |
| --- | --- |
| `*_templ.go` | templ's output, bound to the client side: templrx components and external components get a name and props (idempotent) |
| `templrx.gen.js` | one ES module: compiled templrx components, the runtime, Turbo, and the TypeScript of external components |
| `templrx.gen.d.ts` | types for `"templrx"` and `"templrx:types"` |
| `tsconfig.json` | created once at the module root if missing |
| external component `.ts` | a starting point, created only if the file given to `templrx.Impl` is missing |

## How it works

1. `templ generate` produces `*_templ.go` as usual.
2. `templrx generate` binds them (`internal/generator/binder`): it wraps the return value of every
   templrx component with `runtime.Component`, which writes `<templrx-component data-name=…
   data-props=…>` around it on the server (a child writes only `data-name`), and replaces the
   return value of every templ component calling `templrx.Impl` with `runtime.ExternalComponent`,
   which writes an empty `<templrx-external-component>`.
3. It loads the module with full type information and compiles the templrx components, and every
   function they reach, from Go to JS. Go values map to plain JS values (numbers, strings, arrays,
   `Map`, objects). The standard library and templ's runtime are replaced with small JS shims.
4. On the client side, each root hydrates: it runs the compiled component with the decoded props,
   morphs the result into the DOM, and delegates events to the Go closures.

Slots and server updates use Turbo Streams; the runtime keeps templrx components from re-rendering
Slot contents, and `Rerender` is a custom Turbo Stream action carrying new props. These pieces are built on
[hotwire-go](https://github.com/kakkky/hotwire-go).

## Supported Go in templrx components

Supported: basic types, structs, slices, arrays, maps, pointers to structs, closures, methods on
module types, generics (erased), `if`/`for`/`range`/`switch`/`defer`, labeled `break`/`continue`,
and these packages: `fmt` (Sprint/Sprintf/Errorf), `strconv`, `strings`, `slices`, `errors`, `math`,
`unicode/utf8`.

Not yet: goroutines and channels, type switches, type assertions other than to `webapi`
interfaces, `fallthrough`, `goto`, interfaces implemented by module types, other packages. Unsupported code is reported by `templrx generate`
with its position.

Semantic differences to keep in mind: `append` and slice expressions copy instead of sharing a
backing array; integers are JS numbers (no overflow wrapping, 53-bit precision).

## Example

[`examples/todo-app`](./examples/todo-app) is a small todo app with a layered layout, showing
state, persisted state, a Slot owned by the server updated item by item, templrx components
hydrating inside the Slot, an external component drawing on a canvas, and a Turbo Frame (from
hotwire-go) that navigates on its own.

```sh
cd examples/todo-app
make run
```

## Tests

`go test ./...` covers the Go side. The client-side runtime is tested end to end in
[`e2e`](./e2e): a small app with components for nesting, keys, and patching, and the example app,
driven in headless Chrome (Go, Node 22+, and Google Chrome; `CHROME` overrides the binary).

```sh
cd e2e
npm install
npm test
```

[`benchmark`](./benchmark) compares templrx with other frameworks.

## Status and roadmap

This is a PoC. See [docs/brainstorm.md](./docs/brainstorm.md) for the design direction,
[docs/poc-notes.md](./docs/poc-notes.md) for the decisions made while building the PoC, and
[docs/architecture.md](./docs/architecture.md) for the repository layout and where to start
reading.

Next up: goroutines (structured to the component lifetime), more of the browser
API in `webapi` (`Document`, `Window`, `Storage`, ...), and browser reload in `templrx dev`.
