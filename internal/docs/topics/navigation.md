---
description: Read when working on page structure - templrx.Head in the layout, templrx.Frame for regions that navigate on their own, templrx.LazyFrame for content loaded when it scrolls into view.
---
# Navigation

## Head

```templ
<head>
	@templrx.Head("/static/templrx.gen.js")
</head>
```

Loads the bundle and enables morphing for same-page refreshes, which keeps component state after
a redirect back.

## Frame

```templ
@templrx.Frame("comments") {
	… <a href="/posts/1?page=2">Older</a>
}
```

Links and forms inside a Frame load the next page as usual, but only the Frame with the same id
is taken from the response. The server renders the full page; nothing special is needed.

## LazyFrame

```templ
@templrx.LazyFrame("stats", "/stats") {
	<p>Loading…</p>
}
```

Loads `/stats` when the region scrolls into view and shows the Frame with id `stats` from the
response. The response must be HTML (`Content-Type: text/html`): render a full page that contains
`@templrx.Frame("stats")`. A bare fragment is sniffed as text/plain and ignored.

It loads once. Content that changes after a form belongs in a component (sent with `Rerender`)
or a slot, not in a LazyFrame.

## Rules

`Frame`, `LazyFrame`, and `Head` are server-only. They cannot be used inside components that run in
the browser (the compiler reports an error): what a Frame loads is not component state. Put
components inside a Frame instead.
