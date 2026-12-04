# Architecture

How the repository is laid out, how the packages depend on each other, and in which order to read
(or build) them.

## Layout

```
templrx/
├── cmd/templrx/main.go          entry point only: calls command.Run
│
├── doc.go                       package templrx: the user API
├── templrx.go                     State, Persist, On* → External → Head, Frame, Lazy
│                                  → NewSlot, Slot, SlotKey → Respond, Rerender, Append, ...
├── webapi/                      browser APIs for Go running in the browser (event types for now)
├── runtime/                     called by instrumented *_templ.go and by package templrx
│   ├── doc.go
│   └── runtime.go                 Component, External, ServerOwned (+ props encoding)
│
└── internal/
    ├── command/                 the CLI (urfave/cli) and the orchestration of its steps
    ├── toolchain/               runs the external tools: templ generate, go build
    ├── generator/               templrx generate; the only place that reads and writes files
    │   ├── generator.go           Run: instrument → load → compile → bundle → d.ts
    │   ├── instrument.go          injects templrx's server-side code into *_templ.go
    │   ├── dts.go                 writes templrx.gen.d.ts from External signatures
    │   ├── compiler/              Go (type-checked) → one JS module
    │   └── bundler/               JS → templrx.gen.js with esbuild, plus the JS it bundles:
    │       ├── templrx.js           the browser side of templrx (import "templrx")
    │       ├── builtin.js           Go builtins and value semantics
    │       ├── shim/                Go packages and templ's runtime in JS
    │       └── vendor/turbo.js
    └── docs/                    the guides shown by `templrx docs`
```

## Dependencies

```
cmd/templrx → command ─┬→ toolchain
                       ├→ generator ─┬→ compiler
                       │             └→ bundler
                       └→ docs

user code ─→ templrx ─┬→ webapi
                      └→ runtime ←── instrumented *_templ.go
```

- `command` decides what runs in which order (`build`: templ generate → templrx generate →
  go build; `dev`: the same, per changed file kind). `toolchain` and `generator` do not know
  each other.
- `compiler` and `bundler` do not know each other either. The list of functions the JS shims
  export comes from `bundler` and is handed to `compiler` by `generator`.
- `runtime` is public only because instrumented code lives in the user's module and cannot import
  `internal/` (the same reason `github.com/a-h/templ/runtime` exists).

## Reading (and building) order

Each step leaves something that works on its own.

1. `templrx.go`, `webapi/`, `runtime/`: the API. Server-side rendering already works.
2. `internal/generator/instrument.go`: marks components that run in the browser in
   `*_templ.go`.
3. `internal/generator/compiler/` and `internal/generator/bundler/*.js`: Go compiled to JS and
   the JS it calls into.
4. `internal/generator/bundler/bundler.go`: one `templrx.gen.js`.
5. `internal/generator/dts.go`: TS types of Externals.
6. `internal/generator/generator.go`: ties 2–5 together.
7. `internal/toolchain/`, `internal/command/`, `cmd/templrx/`: the CLI.

## Plans

### webapi and WebIDL

`webapi` is where browser APIs for Go live. The plan (see `brainstorm.md`) is to generate them
from WebIDL, like Rust's web-sys:

- One public package. WebIDL types reference each other across specs (HTML elements extend DOM's
  `Element`, `Document` returns HTML elements), so per-spec packages would form import cycles.
  Files are split per spec instead (`dom_gen.go`, `html_gen.go`, `fetch_gen.go`, ...).
- The generator itself lives in `internal/webidl/` and runs with `go generate`.
- It also emits a table for the compiler (attribute vs. method, JS names) into
  `internal/generator/compiler/`.
- The event binders (`OnClick`, ...) in `templrx.go` can be generated from the same data.
