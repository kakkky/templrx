---
description: Start here. What templrx is, the four kinds of page regions (who renders what), and which topic to read next.
---
# Overview

templrx makes [templ](https://templ.guide) components interactive by compiling them from Go to
JavaScript. Pages are still rendered on the server by templ; only templrx components also run on
the client side. Server round trips use plain forms and links, answered with HTML.

## The four kinds of regions

| Region | Rendered by | Changed by |
| --- | --- | --- |
| Plain templ | the server | navigation (or a Turbo Frame from hotwire-go) |
| templrx component (calls `templrx.State`, `templrx.OnClick`, ...) | Go compiled to JS, on the client side | user events (state), new props from the server (`templrx.Rerender`) |
| Slot (`templrx.NewSlot`) inside a templrx component | the server | `templrx.Append` / `Prepend` / `Replace` / `Remove` |
| external component (calls `templrx.Impl`) | TypeScript | the TS code; new props trigger `onUpdate` |

A templrx component never re-renders what is inside a Slot or an external component.

## Roots and children

A templrx component (or external component) rendered inside another templrx component is a
child: its parent calls it on the client side too and passes its props, funcs included. Any other
one is a root: it hydrates on its own from the props the server wrote as JSON. A component placed
in a Slot is a root even inside a templrx component.

## Topics

- `getting-started`: add templrx to a templ project
- `components`: state, events, props, nesting
- `server-updates`: answer forms without a redirect; Slots
- `navigation`: `Head`, and Turbo Frames from hotwire-go
- `externals`: external components written in TypeScript
- `cli`: `templrx generate`, `build`, `dev`, `docs`
- `go-subset`: which Go runs on the client side
- `troubleshooting`: error messages and fixes

Run `templrx docs show <topic>` to read one.
