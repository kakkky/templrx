---
description: Read when writing or changing a templrx component (a templ component that runs on the client side) - State, PersistedState, event handlers, props, roots and children, and nesting rules.
---
# Components

A templrx component is a plain templ component. Calling any of `templrx.State`,
`templrx.PersistedState`, or an event handler (`templrx.OnClick`, ...) in its body makes it run on
the client side too. Callers do not need to know.

Methods work too: `templ (p Panel) Toggle()` is a templrx component named
`<package path>.Panel.Toggle`, and its receiver is part of its props (the first one).

Call these functions directly in the body of the templ component. `templrx generate` reports an
error for calls in other functions (e.g. a helper returning `templ.Attributes`), because only calls
written in the body make the component a templrx component.

## State

```templ
templ Filter() {
	{{ selected := templrx.State("all") }}
	<button { templrx.OnClick(func() { selected = "done" })... }>{ selected }</button>
}
```

- Declare with `{{ x := templrx.State(initial) }}` and change with plain assignment.
  Assigning re-renders the component, with the components it renders. Its parent and siblings
  are not rendered again.
- Call `State` at the top level of the component body: not inside `if`, `for`, or a closure.
  The compiler rejects other placements.
- State is not sent from the server. The initial value is computed again on the client side.
- State is kept when the server answers a form (redirect back or `templrx.Respond`). It resets
  when the component is created again (e.g. navigating to another page and back).

## PersistedState

`{{ x := templrx.PersistedState("key", initial) }}` is State stored in the browser's `localStorage`
under `key`. It survives navigation, reloads, and closing the tab; without a stored value it starts
from `initial`.

- `key` must not overlap with the key of another `PersistedState`.
- The value must survive JSON: no funcs, channels, or interfaces; map keys must be strings or
  integers. The compiler checks this.
- The server always renders `initial`, so after a reload the stored value appears when the
  component hydrates.

## Events

Spread an event handler into the element's attributes:

```templ
<input { templrx.OnInput(func(e webapi.InputEvent) { q = e.Target().(webapi.HTMLInputElement).Value() })... }/>
<form { templrx.OnSubmit(func() { title = "" })... }>
<li { templrx.OnPointerDown(func(e webapi.PointerEvent) { e.PreventDefault() })... }>
```

There is one handler per DOM event that fires at elements (`OnClick`, `OnInput`, `OnKeyDown`,
`OnPointerDown`, `OnFocus`, `OnDragStart`, ...), generated from the web platform's data. Each takes
`func()` or a func receiving the event type of that event from `github.com/kakkky/templrx/webapi`
(`OnClick` gets a `webapi.PointerEvent`, `OnKeyDown` a `webapi.KeyboardEvent`, ...).

`webapi` mirrors the browser:

- Attributes are methods: `e.Key()`, `e.ClientX()`; writable ones also have `SetXxx(v)`.
- Methods keep their names: `e.PreventDefault()`, `e.StopPropagation()`.
- Read the element through a type assertion: `e.Target().(webapi.HTMLInputElement).Value()`, or
  `el, ok := e.Target().(webapi.HTMLButtonElement)`. The assertion checks the browser object's
  type.
- `e.CurrentTarget()` is the element the handler is on, as in the DOM.
- Nullable strings and numbers read as `""` / `0`.

After a handler runs the component that rendered it re-renders, even if no state changed. Re-renders happen right
after the event finishes dispatching, so a form submission still sends the values from before a
handler cleared them.

## Props

Props are the arguments of the templ component (and the receiver of a method).

- A root gets its props from the server as JSON in `data-props`. They must be serializable: no
  funcs. `templrx generate` reports a func passed where the component is a root (outside any
  templrx component, or in a Slot); a func that cannot be followed statically fails while
  rendering.
- Struct fields keep their Go names on the client side; `json` tags are ignored. Unexported
  fields are written too, so do not put values in a view model that the page must not see.
- A child gets its props directly from its parent as values, funcs included. It writes only its
  name on the server.

## Nesting

templrx components can render other templrx components. A child's state is kept by its name and
call order within the parent, so in a list that is reordered or filtered, state stays at its
position, not with its item. Give such children a key with `templrx.Keyed` to keep state with the
item:

```templ
for _, t := range todos {
	@templrx.Keyed(t.ID, TodoItem(t))
}
```

Keys are integers or strings and must be unique among the components rendered by the same
component.

A child whose own state changes re-renders alone, so a list of child components with their own
state stays cheap to update. To change what the parent shows, assign to the parent's state (e.g.
through a func prop); changing a value the parent owns in place (through a pointer prop) does not
re-render the parent.

When the parent re-renders, a child is not rendered again if its props are the same as last time
and it has no children. This applies to props that are basic values (numbers, strings, bools) or
structs of basic values; children with funcs, slices, maps, or nested structs as props always
render.

Plain templ components and Go helper functions called by a templrx component are compiled too.
See `go-subset` for what they may use.

## Performance

A state change runs the whole function of the component that owns the state and compares the
output with the last one; only what changed reaches the DOM (changed values are written in place,
added or removed elements are inserted or removed). The cost grows with the size of that
component's output, not with the size of the change.

- Keep state in the smallest component that needs it. State of one row belongs in a row
  component: a change to it renders that row only.
- In a large list, render rows as child components. A row whose props did not change is not
  rendered again when the list re-renders, as long as its props are basic values or structs of
  them; a func prop (e.g. an `onRemove` callback) makes the row render every time.
- Give list items an `id` (or render them with `templrx.Keyed`), so that reordered or removed
  items are matched instead of rewritten.
- A change to the list component's own state (e.g. which row is selected) still renders every
  row; for a few hundred rows this is a few milliseconds.
