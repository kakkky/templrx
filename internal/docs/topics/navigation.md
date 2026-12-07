---
description: Read when working on page structure - templrx.Head in the layout, and regions that navigate on their own (Turbo Frames from hotwire-go).
---
# Navigation

## Head

```templ
<head>
	@templrx.Head("/static/templrx.gen.js")
</head>
```

Loads the bundle and enables morphing for same-page refreshes, which keeps the state of templrx
components after a redirect back.

## Frames

templrx does not provide Frames. For a region that navigates on its own (links and forms inside
it load the next page, but only the region is swapped in), use `turbo.Frame` from
[hotwire-go](https://github.com/kakkky/hotwire-go):

```templ
import "github.com/kakkky/hotwire-go/turbo"

@turbo.Frame("comments") {
	… <a href="/posts/1?page=2">Older</a>
}
```

Turbo is already in the bundle that `templrx.Head` loads, so nothing else is needed. The server
renders the full page, and the Frame with the same id is taken from the response.

A Frame cannot be placed inside a templrx component: what it loads is not component state. Put
templrx components inside a Frame instead. Content that changes after a form belongs in a templrx
component (sent with `Rerender`) or a Slot.

## Rules

`Head` and `Respond` are server-only. They cannot be used inside templrx components (the compiler
reports an error).
