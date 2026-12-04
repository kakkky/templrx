---
description: Read when a handler should answer a form without a redirect - templrx.Respond, Rerender, slots (NewSlot, Slot, SlotKey) and Append, Prepend, Replace, Remove.
---
# Server updates

Answer a form submission with only what changed:

```go
templrx.Respond(w, r,
	templrx.Append(components.TodoList, components.TodoRow(t)),
	templrx.Rerender(components.TodoBoard(counts)),
)
```

`Respond` writes the updates as Turbo Streams. Requests that do not come from the templrx runtime
(JavaScript disabled) are redirected back to the referring page. A redirect back (303) also works
for any form; components keep their state either way.

## Rerender: new props for a component

`templrx.Rerender(component)` sends new props to every instance of that component on the page.
They re-render in the browser and keep their state. The component must use templrx.

## Slots: server-owned regions

A slot is a region inside a component whose contents belong to the server, like the page around
components. The component never re-renders it.

```go
// Define once, share between templ and handlers. int is the key type.
var TodoList = templrx.NewSlot[int]("todo-list")
```

```templ
templ TodoBoard(counts TodoCounts) {
	<ul>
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

Updates:

- `Append(slot, c)` / `Prepend(slot, c)`: add `c` at the end / beginning.
- `Replace(slot, key, c)`: replace the element with that key. Give `c` the same `SlotKey`.
- `Remove(slot, key)`: remove the element with that key.

`SlotKey(slot, key)` renders an `id` derived from the slot and the key (`todo-list-3`), so
handlers never write DOM ids. Keys must be unique within the slot.

Components inside a slot work like components placed directly on the page, including ones added
later by `Append`.

## Which one to use

- Data that a component computes with (counts, settings): props + `Rerender`.
- Lists the server adds to and removes from: a slot + `Append` / `Replace` / `Remove`.
- Big changes: redirect back.

templrx does not push over SSE or WebSockets. To push, deliver the same Turbo Streams yourself,
e.g. with github.com/kakkky/hotwire-go.
