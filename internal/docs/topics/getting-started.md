---
description: Read when adding templrx to a project that already uses templ, or when setting up the build (go get, the layout line, generating and serving templrx.gen.js).
---
# Getting started

Requirements: Go 1.26+, templ v0.3.1118.

## 1. Add the module and the CLI

```sh
go get github.com/kakkky/templrx
go get -tool github.com/kakkky/templrx/cmd/templrx
go get -tool github.com/a-h/templ/cmd/templ
```

## 2. Load the bundle in your layout

```templ
templ Layout() {
	<html>
		<head>
			@templrx.Head("/static/templrx.gen.js")
		</head>
		<body>{ children... }</body>
	</html>
}
```

`Head` also emits the Turbo meta tags that keep the state of templrx components across form
round trips.

## 3. Write a component

```templ
templ Counter(start int) {
	{{ count := templrx.State(start) }}
	<button { templrx.OnClick(func() { count++ })... }>{ strconv.Itoa(count) }</button>
}
```

Use it like any templ component: `@Counter(0)`. Handlers do not change.

## 4. Generate, then serve the bundle

Always run templ first, then templrx:

```sh
go tool templ generate
go tool templrx generate -o ./static
```

Serve `./static/templrx.gen.js` with your existing static file setup (`http.FileServer`, `embed`,
...). A Makefile target or a `//go:generate` line works well:

```go
//go:generate go tool templrx generate -o ./static
```

`templrx generate` binds `*_templ.go` in place (adds the code that connects them to the client
side). Do not run `templ generate --watch` alongside
it; use `templrx dev` instead (see `cli`).

## Example

`examples/todo-app` in the templrx repository is a complete app using every feature.
