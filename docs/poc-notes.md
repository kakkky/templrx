# PoC notes

Decisions made while building the PoC (2026-12-04), on top of [brainstorm.md](./brainstorm.md).
Everything here is open to change.

## Package layout

- Public: `templrx` (State, Persist, On*, External, Head), `templrx/dom` (event types),
  `templrx/runtime`, `cmd/templrx`.
- `templrx/runtime` is public only because code generated into the user's module calls it and
  cannot import `internal/` (same reason as `github.com/a-h/templ/runtime`). It is documented as
  not for direct use.
- Everything else is `internal/`: `rewrite` (injects into `_templ.go`), `compiler` (Go → JS),
  `jsruntime` (embedded JS runtime, shims, vendored Turbo), `bundle` (esbuild), `tsgen`,
  `generate` (orchestration).

## hotwire-go

- templrx builds its Turbo-related server pieces on hotwire-go (`turbo` package): the meta tags in
  `Head`, `Frame` / `Lazy`, and the Turbo Stream of `Rerender`. hotwire-go v0.4.0 moved the Redis
  broker into `turbo/redisbroker`, so importing templrx does not pull in go-redis.
- The Turbo JS itself stays vendored in the bundle (not hotwire-go's CDN `ScriptImport`), because
  the runtime imports Turbo's `morphChildren`. Keep the vendored version equal to hotwire-go's
  `turboVersion` (both 8.0.23).
- Delivery (SSE, brokers, sessions) is not templrx's job: templrx is about reactive UI. An earlier
  `Hub` that wrapped hotwire-go's SSE broadcasting was removed. Push with hotwire-go directly:
  `turbo.Broadcast(ctx, sb, ch, templrx.Rerender(c))`.
- `Rerender(component)` broadcasts nothing; it only builds
  `<turbo-stream action="replace" method="morph" targets="templrx-component[data-name=…][data-props]">`.
  The runtime cancels Turbo's morph of the root and re-renders with the new props, so state is kept.
  Components are addressed by name, so no DOM ids are involved; only hydrated roots receive it.
- The server changes a component only by sending new props (`Rerender`). Turbo Stream actions
  that edit DOM (append, remove, ...) are for the DOM around components; inside a component they
  would be undone by the next render. Appending HTML that contains a component hydrates it, and
  removing it tears it down (checked in the browser).
- `Frame` and `Lazy` are server-only. Using them inside a browser component is a
  compile error, because content Turbo loads into a frame is not Go state and would be morphed away
  by the next render.
- Responses fetched by `Lazy` / `Frame` must be HTML. A bare fragment rendered by templ is sniffed
  as `text/plain` and ignored by Turbo, so the example renders full pages (which is the intended
  style anyway).

## Deviations from the brainstorm

- `State` is a generic function `func State[T any](initial T) T`, not a type alias. A type alias
  and a function cannot share the name `State`, and the alias was not needed for the call syntax.
- Event binders take either `func()` or `func(dom.XxxEvent)` via a union constraint
  (`F func() | func(dom.MouseEvent)`), answering the open question about argument-less handlers.
- State is not serialized into the HTML. The initial value is re-evaluated in the browser from the
  serialized props, which gives the same result as on the server.
- Persisted state is keyed by the component path (root name + child names and call order) and lives
  in the JS module, so it survives Turbo navigation but not a full reload.
- Renders are batched into a macrotask (`setTimeout 0`). This lets Turbo read a form during the
  submit event before a handler's state change (e.g. clearing the input) is rendered.
- The idiomorph bundled in Turbo is used through Turbo's exported `morphChildren`; no separate
  idiomorph copy.
- Turbo page-refresh morphs skip templrx roots (`turbo:before-morph-element` is cancelled) and the
  roots re-render themselves with the new props instead. That is how state survives a form round
  trip.
- Nested browser components are rendered by their root; the root owns the event handler table.
  Child state is identified by component name and call order within the parent (no keys yet).
- A root component cannot take `func` props or children from the server (there is nothing to
  serialize). Inside another browser component, both work.
- `templ.Attributes` is a JS `Map`; Go maps in general are JS `Map`s, decoded from JSON props by a
  decoder generated from the parameter types.
- The server encodes props with a reflection-based encoder that keeps Go field names and ignores
  `json` tags, because compiled code accesses fields by their Go names.
- `templrx dev` polls the file tree (no watcher dependency) and does not reload the browser yet.

## Verified in the example

Hydration of server HTML, `State` / `Persist` / `OnClick` / `OnInput` / `OnSubmit`, nested
stateful components, plain templ components compiled on demand, Go helpers with `slices`,
`strconv`, `strings`, `unicode/utf8`, an External with children calling back into Go (native drag
and drop), TS type generation (checked with `tsc`), form round trips keeping state, Persist across
navigation, idempotent regeneration, the minified bundle, a form answered with `Rerender`, a lazy
frame, and frame navigation. (An earlier SSE push also kept another tab's filter and half-typed
input; it is the same `Rerender` path.)

## Open ideas

- Sending only a difference to a component (e.g. one new chat message) instead of all its props.
  Candidate: the component handles server messages in Go, like Elm subscriptions or LiveView's
  `push_event`:

  ```templ
  {{ msgs := templrx.State(initial) }}
  {{ templrx.OnMessage(func(m Message) { msgs = append(msgs, m) }) }}
  ```

  Undecided: how the message type is shared between server and browser, and how a message is
  addressed (component name, key).
- Addressing a single instance (keys) for `Rerender`; today every instance with the same name
  receives the props.
- `Rerender` ships the server-rendered HTML too, though the browser only reads `data-props`.

## Known gaps

- `_templ.go` positions (not `.templ` positions) in compiler errors.
- Strings are JS strings: `len` returns UTF-8 bytes but indexing and slicing use UTF-16 units.
- Struct copies are shallow; `append`/slicing copy instead of sharing backing arrays.
- No keys for lists; no goroutines, channels, type switches.
- The single bundle includes Turbo (~118 KB minified in the example).
