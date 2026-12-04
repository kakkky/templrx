---
description: Read when writing or changing a templ component that runs in the browser - State, Persist, event handlers, props, and nesting rules.
---
# Components

A component is a plain templ function. Calling any of `templrx.State`, `templrx.Persist`, or an
event handler (`templrx.OnClick`, ...) inside it makes it run in the browser too. Callers do not
need to know.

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
- State is not sent from the server. The initial value is computed again in the browser.
- State is kept when the server answers a form (redirect back or `templrx.Respond`). It resets
  when the component is created again (e.g. navigating to another page and back).

## Persist

`{{ x := templrx.Persist(initial) }}` is State stored in the tab's `sessionStorage`. It survives
navigation and reloads in the same tab and starts from `initial` in a new tab.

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
- Nullable strings and numbers read as `""` / `0`.

After a handler runs the component that rendered it re-renders, even if no state changed. Re-renders happen right
after the event finishes dispatching, so a form submission still sends the values from before a
handler cleared them.

## Props

Props are the function arguments.

- The outermost component on the page gets its props from the server as JSON. They must be
  serializable: no funcs (an error is returned while rendering).
- Struct fields keep their Go names in the browser; `json` tags are ignored.
- A component rendered by another component gets its props directly as values, funcs included.

## Nesting

Components can render other components. A child's state is kept by its name and call order
within the parent, so in a list that is reordered or filtered, state stays at its position, not
with its item. Give such children a key with `templrx.Keyed` to keep state with the item:

```templ
for _, t := range todos {
	@templrx.Keyed(t.ID, TodoItem(t))
}
```

Keys must be unique among the components rendered by the same component.

A child whose own state changes re-renders alone, so a list of child components with their own
state stays cheap to update. To change what the parent shows, assign to the parent's state (e.g.
through a func prop); changing a value the parent owns in place (through a pointer prop) does not
re-render the parent.

When the parent re-renders, a child is not rendered again if its props are the same as last time
and it has no children. This applies to props that are basic values (numbers, strings, bools) or
structs of basic values; children with funcs, slices, maps, or nested structs as props always
render.

Plain templ components and Go helper functions called by a component are compiled too. See
`go-subset` for what they may use.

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
