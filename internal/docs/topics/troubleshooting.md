---
description: Read when templrx generate fails, when a component does not work on the client side, or when the browser console shows a templrx error. Lists messages and fixes.
---
# Troubleshooting

## templrx generate errors

**`no Go packages could be loaded from DIR`**
The go command could not load the module (often go.mod needs updating). Run `go mod tidy` and
check that `go build ./...` works.

**`loading packages: ...`**
The code does not compile. Run `templ generate` first, then fix the Go errors.

**`X is not supported in templrx components`** / **`package P is not supported in templrx components`**
A templrx component (or a function it calls) uses Go that cannot run on the client side. See
`go-subset`. Move that work to the server and pass the result as a prop.

**`templrx.State must be assigned with := at the top level of a component`**
`State` / `PersistedState` is inside `if`, `for`, or a closure. Move the declaration to the top of
the component body.

**`templrx.OnClick must be called in the body of a templ component, not in FUNC`**
`State`, `PersistedState`, or an event handler is called in a helper function. Only calls written
in the body of a templ component make it a templrx component; call it there.

**`PARAM of COMP is a func, which can be passed only inside a templrx component (and not in a Slot): the props of a root are sent from the server`**
A func is passed to a templrx component or an external component where it is a root. Render it
inside another templrx component (outside of Slots), or pass data instead.

**`templrx.PersistedState cannot store T: ...`**
The value is not JSON-serializable. Use `State`, or store plain data.

**`the argument of templrx.Impl must be a string literal`**
Write the path of the TypeScript file as a literal: `{{ templrx.Impl("./chart.ts") }}`.

**`FILES changed while templrx generate was running; run it again`**
Something (e.g. `templ generate --watch`) rewrote `*_templ.go` concurrently. Stop it and use
`templrx dev`.

## Render errors

**`props of NAME: a func prop cannot be sent from the server`**
A root has a func prop that `templrx generate` could not follow (e.g. a forwarded func
parameter). Render it inside another templrx component, or pass data instead.

**`Rerender needs a templrx component`**
`Rerender` was given a plain templ component. Pass a templrx component (one that calls `State`,
an event handler, ...), and check that `templrx generate` ran.

## In the browser

**Console: `component NAME is not in the bundle; run templrx generate`**
The served `templrx.gen.js` is older than the templates. Regenerate and rebuild/redeploy.

**The component renders but clicks do nothing**
Check that `@templrx.Head(...)` is in `<head>` and the script URL is served.

**Server-rendered children of a templrx component disappear after the first click**
`{ children... }` of a root is only kept inside a Slot. Wrap it in a Slot.

**A PersistedState value flashes its initial value after reload**
Expected: the server renders the initial value; the stored one appears at hydration.
