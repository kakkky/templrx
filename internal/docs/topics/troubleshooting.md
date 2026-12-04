---
description: Read when templrx generate fails, when a component does not work in the browser, or when the browser console shows a templrx error. Lists messages and fixes.
---
# Troubleshooting

## templrx generate errors

**`no Go packages could be loaded from DIR`**
The go command could not load the module (often go.mod needs updating). Run `go mod tidy` and
check that `go build ./...` works.

**`loading packages: ...`**
The code does not compile. Run `templ generate` first, then fix the Go errors.

**`X is not supported in browser components`** / **`package P is not supported ...`**
A component (or a function it calls) uses Go that cannot run in the browser. See `go-subset`.
Move that work to the server and pass the result as a prop.

**`templrx.State must be assigned with := at the top level of a component`**
`State` / `Persist` is inside `if`, `for`, or a closure. Move the declaration to the top of the
component body.

**`templrx.Persist cannot store T: ...`**
The value is not JSON-serializable. Use `State`, or store plain data.

**`FILES changed while templrx generate was running; run it again`**
Something (e.g. `templ generate --watch`) rewrote `*_templ.go` concurrently. Stop it and use
`templrx dev`.

## Render errors

**`props of NAME: a func prop cannot be sent from the server`**
The outermost component on a page has a func argument. Render it inside another component, or
pass data instead.

**`Rerender needs a component that uses templrx`**
`Rerender` was given a plain templ component. Pass one that uses `State`, an event binder, ...

## In the browser

**Console: `component NAME is not in the bundle; run templrx generate`**
The served `templrx.gen.js` is older than the templates. Regenerate and rebuild/redeploy.

**The component renders but clicks do nothing**
Check that `@templrx.Head(...)` is in `<head>` and the script URL is served.

**Server-rendered children of a component disappear after the first click**
`{ children... }` of the outermost component is only kept inside a `templrx.Slot`. Wrap it in a
slot.

**A lazy frame stays on its placeholder**
The response must be HTML containing the matching `templrx.Frame`. See `navigation`.

**A Persist value flashes its initial value after reload**
Expected: the server renders the initial value; the stored one appears at hydration.
