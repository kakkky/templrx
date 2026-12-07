# PoC notes

Decisions made while building the PoC (2026-12-04), on top of [brainstorm.md](./brainstorm.md).
Everything here is open to change.

## Package layout

- Public: `templrx` (the whole user API in `templrx.go`), `templrx/webapi` (browser APIs; event
  types for now), `templrx/runtime`, `cmd/templrx` (entry point only).
- `templrx/runtime` is public only because code generated into the user's module calls it and
  cannot import `internal/` (same reason as `github.com/a-h/templ/runtime`). It is documented as
  not for direct use.
- Everything else is `internal/`: `command` (CLI and orchestration), `toolchain` (runs templ and
  go), `generator` (instrument, compile, bundle, d.ts; with `compiler/` and `bundler/`), `docs`.
  See `docs/architecture.md`.

## hotwire-go

- templrx builds its Turbo-related server pieces on hotwire-go (`turbo` package): the meta tags in
  `Head`, `Frame` / `LazyFrame`, and the Turbo Stream of `Rerender`. hotwire-go v0.4.0 moved the Redis
  broker into `turbo/redisbroker`, so importing templrx does not pull in go-redis.
- The Turbo JS itself stays vendored in the bundle (not hotwire-go's CDN `ScriptImport`), because
  the runtime imports Turbo's `morphChildren`. Keep the vendored version equal to hotwire-go's
  `turboVersion` (both 8.0.23).
- Delivery (SSE, brokers, sessions) is not templrx's job: templrx is about reactive UI and the
  responses to forms. An earlier `Hub` wrapping hotwire-go's SSE broadcasting was removed.
- Ownership model: plain templ (server), components (Go in the browser, from props and state),
  slots (server-owned regions inside components), Externals (TypeScript). A component never
  re-renders slot or External contents.
- (Since changed: the API below was reworked after the PoC. `Persist` is now
  `PersistedState(key, initial)` in `localStorage`, Slots are placed with `@slot` and keyed with
  `slot.Key(k)`, `External` is now `{{ templrx.Impl(src) }}` without children, `Rerender` sends only
  name and props through a custom `rerender` action (no `data-rx-keep`), and `Frame` / `LazyFrame`
  were removed in favor of hotwire-go's `turbo.Frame`. See `docs/tasks.md` on main.)
- `NewSlot[K](id)` defines a slot once as a typed value shared by templ and handlers. `SlotKey(s, k)`
  turns a key into the element id `<slot id>-<k>`, so ids are never written by hand, keys are type
  checked, and ids from different slots cannot collide. `SlotKey` is deliberately not called `Key`:
  keys for Go-rendered lists (child state identity) are `templrx.Keyed`, a separate concept.
- Server updates: `Respond(w, r, updates...)` writes Turbo Streams (or redirects back to the
  referrer when the request does not come from Turbo). Updates are `Append` / `Prepend` (slot),
  `Replace` / `Remove` (element in a slot, by key), and `Rerender(component)` (new props for a
  component, state kept). This removes the need to re-read a whole list after a form.
- `Rerender` builds `<turbo-stream action="replace" method="morph" targets="templrx-component[data-name=…][data-props]">`;
  the runtime cancels Turbo's morph and re-renders with the new props. Slots inside the payload are
  rendered empty with `data-rx-keep`, so they keep the browser's contents. A full page refresh
  (morph) instead syncs slot contents from the new page.
- Inside a slot the same rules apply as on the page around components, since both belong to the
  server: a component in a slot works like one placed directly on the page. The enclosing component
  neither renders, nor handles events of, nor mounts Externals in what is inside its slots.
- The Go-held list with local reordering (and the Sortable External) was dropped from the example:
  with the list in a slot, Go cannot see the items. Reordering would need `Before` / `After`
  updates or a server round trip per move.
- `Frame` and `LazyFrame` are server-only. Using them inside a browser component is a
  compile error, because content Turbo loads into a frame is not Go state and would be morphed away
  by the next render.
- Responses fetched by `LazyFrame` / `Frame` must be HTML. A bare fragment rendered by templ is sniffed
  as `text/plain` and ignored by Turbo, so the example renders full pages (which is the intended
  style anyway).

## webapi from Web IDL

- Event names map to event types not in Web IDL but in `@webref/events`; both come from W3C
  webref and are vendored in `internal/webapigen/data` (MIT).
- 133 event handlers are generated (every event that fires at elements). Event names have no
  word separators, so `collector.go` splits them with a word list (tested for all of them).
- Reading an input's value goes through the element type
  (`e.Target().(webapi.HTMLInputElement).Value()`) instead of a hand-written shortcut, to stay
  faithful to the platform.
- The runtime receives each event type only once a handler for it is rendered. Bubbling events are
  handled on the way up (after listeners inside, e.g. Externals); events that do not bubble
  (`focus`, `mouseenter`) are caught in the capture phase. Handlers get the browser's event object
  itself.

## Deviations from the brainstorm

- `State` is a generic function `func State[T any](initial T) T`, not a type alias. A type alias
  and a function cannot share the name `State`, and the alias was not needed for the call syntax.
- Event handlers take either `func()` or `func(webapi.XxxEvent)` via a union constraint
  (`F func() | func(webapi.MouseEvent)`), answering the open question about argument-less handlers.
- State is not serialized into the HTML. The initial value is re-evaluated in the browser from the
  serialized props, which gives the same result as on the server.
- `Persist` matches the usual meaning of "persist": the value is stored in `sessionStorage`, so it
  survives navigation and reloads in the same tab (it first only lived in memory, like Astro's
  `transition:persist`, which surprised readers expecting storage). Keys are the component path
  (root name + child names and call order) plus the call index. The compiler rejects values that do
  not survive JSON (functions, channels, interfaces, non-string/integer map keys) and generates a
  decoder (e.g. objects back to `Map`). The value is saved on assignment and after every render,
  so in-place mutations are saved too.
- The server renders `Persist`'s initial value; a stored value replaces it at hydration, so a
  reload can briefly show the initial value. Sending the stored value to the server (cookie) would
  fix it but makes the state server-visible.
- Renders are batched into a macrotask (`setTimeout 0`). This lets Turbo read a form during the
  submit event before a handler's state change (e.g. clearing the input) is rendered.
- The idiomorph bundled in Turbo is used through Turbo's exported `morphChildren`; no separate
  idiomorph copy.
- Turbo page-refresh morphs skip templrx roots (`turbo:before-morph-element` is cancelled) and the
  roots re-render themselves with the new props instead. That is how state survives a form round
  trip.
- Nested browser components render inside their root, and each can render again on its own when
  only its state changed. Child state is identified by component name and call order within the
  parent, or by key with `templrx.Keyed`.
- A root component cannot take `func` props or children from the server (there is nothing to
  serialize). Inside another browser component, both work.
- `templ.Attributes` is a JS `Map`; Go maps in general are JS `Map`s, decoded from JSON props by a
  decoder generated from the parameter types.
- The server encodes props with a reflection-based encoder that keeps Go field names and ignores
  `json` tags, because compiled code accesses fields by their Go names.
- `templrx dev` polls the file tree (no watcher dependency) and does not reload the browser yet.
- The CLI uses urfave/cli v3 and is documented for people and coding agents alike (following
  https://zenn.dev/shunsuke_suzuki/articles/make-cli-ai-friendly): topic guides with frontmatter
  in `internal/docs/topics`, embedded and served by `templrx docs list` (JSON) / `docs show`;
  `--help`, `--version`, and every error point to them; `dev` warns agents not to run it in the
  foreground; one skill (`skills/templrx`) reads the docs through the CLI.

## Verified in the example

Hydration of server HTML, `State` / `Persist` / `OnClick` / `OnInput` / `OnSubmit`, nested
stateful components, plain templ components compiled on demand, Go helpers with `slices`,
`strconv`, `strings`, `unicode/utf8`, an External with children calling back into Go (native drag
and drop; verified before the example moved its list into a slot and dropped it), TS type generation (checked with `tsc`), form round trips keeping state, Persist across
navigation, idempotent regeneration, the minified bundle, a lazy frame, frame navigation, and slot
updates: append / replace / remove answered as Turbo Streams with new counts via `Rerender`, rows
added later hydrating their `DeleteButton`, the canvas External redrawing on `onUpdate`, and a
page refresh syncing slot contents while keeping the filter.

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
- A root component's `{ children... }` outside a `Slot` renders nothing in the browser, so the
  server-rendered children disappear on the first re-render. It should become a compile error.

## Known gaps

- `_templ.go` positions (not `.templ` positions) in compiler errors.
- Strings are JS strings: `len` returns UTF-8 bytes but indexing and slicing use UTF-16 units.
- Struct copies are shallow; `append`/slicing copy instead of sharing backing arrays.
- No goroutines, channels, type switches.
- The single bundle includes Turbo (~118 KB minified in the example).
