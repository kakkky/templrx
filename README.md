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
- **Small server updates.** A handler answers a form with just what changed: a row appended to a
  list, one row replaced, new props for a component. No redirect, no re-reading the whole list.
- **Drop-in.** Add `templrx generate` after `templ generate` and one line to your layout.
- **TypeScript when you need it.** Wrap JS libraries as *Externals*; their props types are generated
  from the Go signature.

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
		<input name="title" value={ title } { templrx.OnInput(func(e webapi.InputEvent) { title = e.Target().(webapi.HTMLInputElement).Value() })... }/>
		<span>{ strconv.Itoa(length) }/{ strconv.Itoa(maxLength) }</span>
		<button disabled?={ strings.TrimSpace(title) == "" }>Add</button>
	</form>
}
```

- **Props** are the function arguments. The server encodes them into the page for hydration.
- **State** is declared with `{{ x := templrx.State(initial) }}` at the top level of the component
  and changed with plain assignment. Assigning re-renders the component.
- **`templrx.Persist(initial)`** is state kept in the tab's `sessionStorage`: it survives page
  navigation and reloads in the same tab. Its value must be JSON-serializable (checked at compile
  time).
- **Events**: one handler per DOM event (`OnClick`, `OnInput`, `OnPointerDown`, `OnFocus`, ... 133
  in all), generated from the web platform's data. Handlers are `func()` or take the typed event
  from package [`webapi`](./webapi), whose methods map to the browser's properties and methods
  (`e.Target().(webapi.HTMLInputElement).Value()`). After a handler runs, the component re-renders
  even if no state changed, so the DOM always reflects Go state.
- Plain Go helpers and plain templ components used by a browser component are compiled too.

### Server round trips

Use forms and links. Answer a form either with a redirect back (303), after which the page is
morphed and components keep their state, or with updates (see below).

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

### Who owns what

A page has four kinds of regions:

- **Plain templ**, rendered by the server. Changed by navigation, `Frame`, and `Lazy`.
- **Components**, rendered by Go in the browser from props and state. Changed by user events
  (state) and by the server (new props).
- **Slots**, regions inside a component whose contents belong to the server. Changed by the server,
  item by item.
- **Externals**, rendered by TypeScript.

A component never re-renders the contents of a slot or of an External placed in it.

### Slots and server updates

Define a slot once and share it between templ and handlers:

```go
// TodoList is the server-owned list of todos, keyed by todo ID.
var TodoList = templrx.NewSlot[int]("todo-list")
```

Place it in a component. The caller passes the initial contents as children:

```templ
templ TodoBoard(counts TodoCounts) {
	{{ filter := templrx.Persist("all") }}
	… filter buttons, counts …
	<ul data-filter={ filter }>
		@templrx.Slot(TodoList) {
			{ children... }
		}
	</ul>
}

templ TodoRow(t TodoItem) {
	<li { templrx.SlotKey(TodoList, t.ID)... }>{ t.Title }</li>
}
```

```templ
@components.TodoBoard(counts) {
	for _, t := range todos {
		@components.TodoRow(t)
	}
}
```

Answer forms with `templrx.Respond`:

```go
templrx.Respond(w, r,
	templrx.Append(components.TodoList, components.TodoRow(t)),     // or Prepend
	templrx.Rerender(components.TodoBoard(counts)),                 // new props, state kept
)
templrx.Respond(w, r, templrx.Replace(components.TodoList, t.ID, components.TodoRow(t)))
templrx.Respond(w, r, templrx.Remove(components.TodoList, id))
```

- `Append`, `Prepend`, `Replace`, and `Remove` change the slot. `SlotKey` gives each element an id
  derived from the slot and the key, so `Replace` and `Remove` address it without hand-written ids,
  and `NewSlot[int]` makes the key type checked.
- `Rerender(component)` sends new props to every instance of a component. It re-renders in place
  and keeps its state; slots inside it keep their contents.
- A slot follows the same rules as the rest of the page, because both belong to the server.
  Components in it (e.g. a delete button in each row) work like components anywhere on the page,
  including rows added later.
- Requests that do not come from the templrx runtime (JavaScript disabled) are redirected back.

Turbo-related pieces are built on [hotwire-go](https://github.com/kakkky/hotwire-go); you do not use
it directly. templrx does not deliver anything over SSE or WebSockets.

### Externals (TypeScript)

When you need a JS library or a browser API that templrx does not expose, declare an External:

```templ
templ ProgressRing(done int, total int) {
	@templrx.External("./progress_ring.ts")
}
```

```ts
import { defineExternal } from "templrx";
import type { ProgressRing } from "templrx:types"; // generated from the Go signature

export default defineExternal<ProgressRing>((host, props, { onUpdate, onUnmount }) => {
	// mount: draw into host (or attach behavior to its children)
	onUpdate(() => {/* props.done / props.total changed: redraw */});
	onUnmount(() => {/* clean up */});
});
```

- Write the templ declaration first: when the `.ts` file does not exist yet, `templrx generate`
  creates a starting point that already imports the generated props type.
- Externals are called like any component. Go closures are passed as JS functions.
- Without children, the contents of the box belong to TS and are never morphed. With children,
  Go renders them and TS only attaches behavior.
- `props` always holds the latest values; `onUpdate(prev => …)` runs when non-function props change.
- npm packages are resolved from `node_modules` by esbuild and bundled (not exercised by the example yet).

### CLI

```
templrx generate [--out DIR] [--minify] [DIR]   instrument *_templ.go, compile, bundle, generate TS types
templrx build [--out DIR] [-- GO_BUILD_ARGS]    templ generate → templrx generate --minify → go build
templrx dev [--out DIR] PACKAGE                 watch .templ/.go/.ts, regenerate, restart the server
templrx docs list | show TOPIC                  built-in documentation
```

Run `templrx <command> --help` for details, or `templrx docs show cli`.

`templrx generate` writes:

| File | What |
| --- | --- |
| `*_templ.go` | templ's output, with hydration markers injected into browser components (idempotent) |
| `templrx.gen.js` | one ES module: compiled components, the runtime, Turbo, and External TS |
| `templrx.gen.d.ts` | types for `"templrx"` and `"templrx:types"` |
| `tsconfig.json` | created once at the module root if missing |
| External `.ts` | a starting point, created only if the file declared by `templrx.External` is missing |

## How it works

1. `templ generate` produces `*_templ.go` as usual.
2. `templrx generate` wraps the return value of every component that uses templrx with
   `runtime.Component`, which writes `<templrx-component data-name=… data-props=…>` around it on the
   server.
3. It loads the module with full type information and compiles the browser components, and every
   function they reach, from Go to JS. Go values map to plain JS values (numbers, strings, arrays,
   `Map`, objects). The standard library and templ's runtime are replaced with small JS shims.
4. In the browser, the custom element hydrates: it runs the compiled component with the decoded
   props, morphs the result into the DOM, and delegates events to the Go closures.

Slots and server updates use Turbo Streams; the runtime keeps components from re-rendering slot
contents and turns `Rerender` into new props. These pieces are built on
[hotwire-go](https://github.com/kakkky/hotwire-go).

## Supported Go in browser components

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
state, persisted state, a server-owned slot updated item by item, components hydrating inside the
slot, an External drawing on a canvas, a lazy frame, and a frame that navigates on its own.

```sh
cd examples/todo-app
make run
```

## Tests

`go test ./...` covers the Go side. The browser runtime is tested end to end in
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
