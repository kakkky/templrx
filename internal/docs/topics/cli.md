---
description: Read when running or scripting the templrx command - generate, build, dev, docs, their flags, and the files they write.
---
# CLI

Install as a tool dependency and run with `go tool templrx`:

```sh
go get -tool github.com/kakkky/templrx/cmd/templrx
```

## templrx generate [--out DIR] [--minify] [MODULE_DIR]

Run after `templ generate`. Rewrites `*_templ.go`, compiles browser components to JS, bundles,
and writes the TS types. Writes:

| File | Notes |
| --- | --- |
| `*_templ.go` | rewritten in place; idempotent |
| `DIR/templrx.gen.js` | one ES module; serve it as a static file |
| `DIR/templrx.components.gen.js` | your components compiled to JS, before bundling; read it to debug. Not needed at runtime |
| `DIR/templrx.gen.d.ts` | types for `"templrx"` and `"templrx:types"` |
| `tsconfig.json` | created at the module root only if missing |
| External `.ts` | starting point, only if the file is missing |

`--out` / `-o` defaults to the module root. Files are only rewritten when their content changes.

## templrx build [--out DIR] [-- GO_BUILD_ARGS...]

`templ generate`, then `templrx generate --minify`, then `go build GO_BUILD_ARGS` (default
`./...`). Example: `templrx build -o assets/dist -- -o bin/server ./cmd/server`.

## templrx dev [--out DIR] PACKAGE

Watches `.templ`, `.go`, and `.ts`, regenerates, rebuilds PACKAGE, and restarts it. Runs until
interrupted. It does not reload the browser yet.

Coding agents: do not run `templrx dev` in the foreground; it never exits. Run
`templrx generate` to check a change.

## templrx docs list / templrx docs show TOPIC

`list` prints the topics as JSON (`name`, `description`). `show` prints one topic.
