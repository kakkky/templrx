---
description: Start here. What templrx is, the four kinds of page regions (who renders what), and which topic to read next.
---
# Overview

templrx makes [templ](https://templ.guide) components interactive by compiling them from Go to
JavaScript. Pages are still rendered on the server by templ; only the components that use templrx
also run in the browser. Server round trips use plain forms and links, answered with HTML.

## The four kinds of regions

| Region | Rendered by | Changed by |
| --- | --- | --- |
| Plain templ | the server | navigation, `templrx.Frame`, `templrx.LazyFrame` |
| Component (uses `templrx.State`, `templrx.OnClick`, ...) | Go compiled to JS, in the browser | user events (state), new props from the server (`templrx.Rerender`) |
| Slot (`templrx.Slot`) inside a component | the server | `templrx.Append` / `Prepend` / `Replace` / `Remove` |
| External (`templrx.External`) | TypeScript | the TS code; new props trigger `onUpdate` |

A component never re-renders what is inside a slot or an External.

## Topics

- `getting-started`: add templrx to a templ project
- `components`: state, events, props, nesting
- `server-updates`: answer forms without a redirect; slots
- `navigation`: `Head`, `Frame`, `LazyFrame`
- `externals`: components written in TypeScript
- `cli`: `templrx generate`, `build`, `dev`, `docs`
- `go-subset`: which Go runs in the browser
- `troubleshooting`: error messages and fixes

Run `templrx docs show <topic>` to read one.
