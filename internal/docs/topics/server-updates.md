---
description: Read when a handler should answer a form without a redirect - templrx.Respond, Rerender, Slots (NewSlot, Render, Key) and Append, Prepend, Replace, Remove.
---
# Server updates

Answer a form submission with only what changed:

```go
templrx.Respond(w, r,
	templrx.Append(components.TodoList, components.TodoRow(t)),
	templrx.Rerender(components.TodoBoard(counts)),
)
```

`Respond` writes the `templrx.Action`s as Turbo Streams. Requests that do not come from
templrx.gen.js (JavaScript disabled, or a GET form) are redirected with 303 to the path and query
of the referring page, or to `/`. A redirect back (303) also works for any form; templrx
components keep their state either way.

## Rerender: new props for a templrx component

`templrx.Rerender(component)` re-renders every root of that templrx component on the page with
the given props. Only the name and the props are sent (a Turbo Stream custom action `rerender`);
the client side renders by itself. State keeps its values, and the contents of Slots are not
affected. The component must be a templrx component.

## Slots: regions owned by the server

A Slot is a hole in a component whose contents belong to the server, like the page around
templrx components. The templrx component never re-renders it.

```go
// Define once, share between templ and handlers. int is the key type (integers or strings).
var TodoList = templrx.NewSlot[int]("todo-list")
```

```templ
templ TodoBoard(counts TodoCounts) {
	<ul>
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

Actions:

- `Append(slot, c)` / `Prepend(slot, c)`: add `c` at the end / beginning.
- `Replace(slot, key, c)`: replace the element with that key. Give `c` the same `Key`.
- `Remove(slot, key)`: remove the element with that key.

`slot.Key(key)` renders an `id` derived from the Slot and the key (`todo-list-3`), so
handlers never write DOM ids. Keys must be unique within the Slot.

templrx components inside a Slot are roots: they work like components placed directly on the
page, including ones added later by `Append`. Their props come from the server, so they cannot
take funcs.

## Which one to use

- Data that a templrx component computes with (counts, settings): props + `Rerender`.
- Lists the server adds to and removes from: a Slot + `Append` / `Replace` / `Remove`.
- Big changes: redirect back.

templrx does not push over SSE or WebSockets. To push, deliver the same Turbo Streams yourself,
e.g. with github.com/kakkky/hotwire-go.
