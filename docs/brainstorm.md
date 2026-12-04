# templrx brainstorm notes

As of 2026-12-04. These notes cover requirements and direction; design details are not settled yet.

## Table of contents

1. [Goals](#1-goals)
2. [Problems](#2-problems)
3. [Philosophy](#3-philosophy)
4. [Developer experience (tentative)](#4-developer-experience-tentative)
   1. [Components](#41-components)
   2. [Pages and handlers](#42-pages-and-handlers)
   3. [Writing TS (External)](#43-writing-ts-external)
5. [How it works (tentative)](#5-how-it-works-tentative)
   1. [Overview](#51-overview)
   2. [Flow](#52-flow)
   3. [Parts of templrx](#53-parts-of-templrx)
      1. [templrx generate (compiler)](#531-templrx-generate-compiler)
      2. [Browser runtime](#532-browser-runtime)
      3. [API for templ](#533-api-for-templ)
      4. [CLI](#534-cli)
6. [Open questions](#6-open-questions)
7. [Rejected ideas](#7-rejected-ideas)
8. [References and alternatives](#8-references-and-alternatives)
9. [Naming](#9-naming)

## 1. Goals

- A new frontend framework for Go. Aim to be "the one you use for the web in Go"
- Can be added to any existing project
- SSR first. Adopt hotwire as a philosophy and use it internally, but do not expose it to users
- Components first. No JSON exchange needed
- Aim for the ideal shape even if it is technically hard

The trigger was Next.js's [route-go](https://nextjs.org/docs/app/api-reference/file-conventions/route-go). If Go is coming into Next.js, then conversely, bring the frontend into Go.

## 2. Problems

Lessons from kakkky.dev (templ + hotwire-go).

- Knowledge about a single UI part is scattered across templ, handler, Stimulus controller, registry, and layout, and the contracts between them are strings without type checking
- JS has no types
- Client-side state management is awkward (syncing the DOM by hand)

## 3. Philosophy

- UI is presentation. Components know nothing about the DB or the server (no Server Components / Server Actions)
- Communication with the server is plain Go handlers and HTML forms / links. Responses are HTML
- The experience should feel like "Go running on the frontend"
- Build on the hotwire (HTML over the wire) idea, but users should not be aware of hotwire. Turbo concepts like frame / stream / Stimulus are hidden inside templrx

## 4. Developer experience (tentative)

### 4.1 Components

- A component is a plain templ function. Using templrx features (`templrx.State`, `templrx.OnClick`, etc.) makes it a component that runs in the browser. Without them, it is just rendered on the server as before
- There is only one kind of component. Callers do not distinguish them (`@TagFilter(tags)` and `@Footer()` are called the same way)
- Props are function arguments
- State is declared with `{{ x := templrx.State(initialValue) }}` and changed with plain assignment. Assigning updates the screen
  - `{{ }}` is templ's existing syntax for writing Go statements (https://templ.guide/syntax-and-usage/raw-go)
  - The return value has the original type (`templrx.State[T]` is the type alias `type State[T any] = T`, Go 1.24+). Assignment and `append` work as usual
  - Same idea as Svelte 5's `let x = $state(0)`. We do not adopt React's setter style
  - State that survives navigation uses `templrx.Persist(initialValue)`
  - Calling `templrx.State` inside `if` or `for` is a compile error. Since call sites are statically fixed, there is no need for rules like React hooks' "don't change the call order"
- Logic goes in closures or plain Go functions. Functions that take values and return values are also easy to test
- Events are bound with `{ templrx.OnClick(func() { ... })... }` (templ attribute spreading)
  - One function per Web standard event (`templrx.OnClick`, `templrx.OnInput`, `templrx.OnSubmit`, `templrx.OnKeyDown`, etc.)
  - Handlers can receive typed event values (`templrx.OnInput(func(e dom.InputEvent) { q = e.Value() })`)
  - There are dozens of events, so these functions are generated from WebIDL (which maps event names to event types) rather than maintained by hand
  - `e.PreventDefault()` and the like are called inside the Go handler. Debounce and similar can be written with goroutines and `time`

```templ
// tag_filter.templ
templ TagFilter(tags []Tag) {
	{{ selected := templrx.State([]string{}) }}
	<form action="/articles" method="get">
		for _, t := range tags {
			<button
				type="button"
				aria-pressed={ strconv.FormatBool(slices.Contains(selected, t.Slug)) }
				{ templrx.OnClick(func() { selected = toggle(selected, t.Slug) })... }
			>
				{ t.Name }
			</button>
		}
		for _, s := range selected {
			<input type="hidden" name="tag" value={ s }/>
		}
		<button>Filter</button>
	</form>
}

func toggle(selected []string, slug string) []string {
	if i := slices.Index(selected, slug); i >= 0 {
		return slices.Delete(selected, i, i+1)
	}
	return append(selected, slug)
}
```

### 4.2 Pages and handlers

- Pages are plain templ too. Components that use templrx and those that don't are placed side by side the same way
- Handlers do not change at all. `templ.Handler(...)` or `component.Render(ctx, w)` stay as they are
- Add one line, `@templrx.Head(...)`, to the layout. It loads the templrx JS (including Turbo) and emits the Turbo config meta tags (morph, etc.)

```templ
// layout.templ
templ Layout() {
	<html>
		<head>
			<link rel="stylesheet" href="/static/styles.css"/>
			@templrx.Head("/static/templrx.gen.js")
		</head>
		<body>{ children... }</body>
	</html>
}
```

```templ
// articles_page.templ
templ ArticlesPage(articles []Article, tags []Tag) {
	@Layout() {
		<h1>Articles</h1>
		@TagFilter(tags)
		@ArticleList(articles)
		@Footer()
	}
}
```

```go
// handler.go (same as before introducing templrx)
func (h *Handler) Articles(w http.ResponseWriter, r *http.Request) {
	tags, _ := h.repo.ListTags(r.Context())
	articles, _ := h.repo.FindByTags(r.Context(), r.URL.Query()["tag"])
	ArticlesPage(articles, tags).Render(r.Context(), w)
}
```

### 4.3 Writing TS (External)

- When you need to write TS, make it an **External**. An External is "a component whose implementation lives outside Go (in TS)"
  - The name comes from Kotlin / ReScript's `external` (a declaration whose implementation is on the JS side). It fits both things with visuals (an editor) and behavior-only things (a tooltip)
  - The implementation language is determined by the `src` extension. Initially only `.ts` / `.js` are supported; `.wasm` and others will be considered when needed
- When TS is needed
  - Using JS libraries (CodeMirror, ECharts, etc. The typical case)
  - Using browser APIs that templrx has not made available from Go
  - Fine-grained imperative DOM manipulation such as canvas
  - Bringing in existing TS assets
- Users only need to learn two concepts
  - Component: written in templ
  - External: implementation written in TS. Can also receive children
  - (Escape hatch) Call JS directly without types (`syscall/js` style)

Declaration (templ):

```templ
templ MarkdownEditor(value string, onChange func(doc string)) {
	@templrx.External("./markdown_editor.ts")
}
```

- Declared as a plain templ function whose body points to the TS implementation. Go is the parent, and Go decides where the TS lives
- The arguments of the function calling `templrx.External` become the props as-is
  - Prop names are the argument names. Go arguments start with lowercase, so they are natural TS names too (`value`, `onChange`)
  - TS receives them by name as an object, so argument order does not matter
  - Renaming an argument makes the old name on the TS side a type error
- The body may contain only `@templrx.External(...)` (anything else is a compile error)
- What templrx does
  - Generate TS types: from the function signature (Go is the source of truth). `string` → `string`, numeric types → `number`, `[]T` → `T[]`, struct → object, `func(T)` → `(v: T) => void`
  - Pass values: Go values are passed to TS as props. A `func` is passed as a JS function; when called, its arguments are converted back to Go values and the function runs
  - Lifecycle management: calls mount (the body), `onUpdate`, and `onUnmount`
- Only types representable in both Go and TS are allowed
  - Allowed: `string`, numeric types, `bool`, slices, string-keyed maps, structs, `func`
  - Not allowed: channels. `interface{}` / `any` are on hold
  - Need individual rules: `time.Time`, pointers, etc.

Usage (templ):

```templ
templ PostForm(initial string) {
	{{ body := templrx.State(initial) }}
	<form method="post">
		@MarkdownEditor(body, func(doc string) { body = doc })
		<input type="hidden" name="body" value={ body }/>
		<button>Save</button>
	</form>
}
```

- Called the same way as a regular component. The caller does not care whether it is implemented in TS

Implementation (TS):

```ts
import type { MarkdownEditor } from "templrx:types"

export default defineExternal<MarkdownEditor>((host, props, { onUnmount }) => {
	const view = new EditorView({
		doc: props.value,
		parent: host,
		extensions: [
			basicSetup,
			markdown(),
			EditorView.updateListener.of(u => {
				if (u.docChanged) props.onChange(u.state.doc.toString())
			}),
		],
	})
	onUnmount(() => view.destroy())
})
```

- `host` is the box templrx outputs at the External's position (`<templrx-external>`). TS renders the library into it
- Lifecycle
  - Uses the rendering lifecycle vocabulary (mount → update → unmount)
  - mount: the function body. Runs once when the External appears on screen
  - update: registered with `onUpdate(prev => ...)`. Called when props change, receiving the previous values `prev`
  - unmount: registered with `onUnmount(() => ...)`. Called when it leaves the screen (same as React's `useEffect` cleanup)
  - Register only the stages you need. Without `onUpdate`, prop changes are not reflected in the library (it stays as created with the mount-time values)
  - Registered functions are not run on the spot; they are handed to the runtime (like `addEventListener`)
- `props` always returns the latest values (backed by getters). Same as React class components' `this.props` and Lit
  - `func` arguments are recreated on every parent re-render, so this avoids the trap of holding on to mount-time values (stale closures)
- The runtime decides when to call; TS decides what to do. Go only provides the trigger through rendering
  - mount: the parent component rendered the External for the first time
  - update: the parent's state changed, it re-rendered, and the passed arguments differ from last time
  - unmount: the parent stopped rendering the External (removed by `if`, page navigation, etc.)
- Since Go closures become JS functions directly, TS can call them directly for events. No serialization (JSON) in between (an advantage the WASM approach does not have)
- The runtime makes the External box a custom element so that morph does not touch its contents

Externals that receive children (the use case of Svelte actions):

Use this when you want to attach only behavior via a JS library to elements rendered by Go (tooltips, sorting, animations, etc.). It reuses templ's children mechanism as-is.

Declaration (templ):

```templ
templ Tooltip(text string) {
	@templrx.External("./tooltip.ts") {
		{ children... }
	}
}
```

Usage (templ):

```templ
@Tooltip("Share this article") {
	<button type="button">Share</button>
}
```

HTML returned by the server (sketch):

```html
<templrx-external data-name="Tooltip" data-props='{"text":"Share this article"}'>
	<button type="button">Share</button>
</templrx-external>
```

Implementation (TS):

```ts
import tippy from "tippy.js"
import type { Tooltip } from "templrx:types"

export default defineExternal<Tooltip>((host, props, { onUpdate, onUnmount }) => {
	const t = tippy(host.firstElementChild!, { content: props.text })
	onUpdate(prev => {
		if (props.text !== prev.text) t.setContent(props.text)
	})
	onUnmount(() => t.destroy())
})
```

- Children are rendered by Go (templ) and are inside `host` from the start. TS only attaches behavior to them
- `host` is `display: contents` so it does not affect layout. Therefore, pass the child element, not `host`, to the library
- When `text` changes on the Go side, `onUpdate` is called and the tooltip text is replaced
- Who owns the contents of `host` depends on whether there are children
  - No children (MarkdownEditor): the contents belong to TS (the library). Morph does not touch them
  - With children (Tooltip): the contents belong to Go. Morph updates the children normally. TS does not rewrite the children
- Principle: state of what Go renders is held and changed by Go components. An External only reports what the user did to Go via event props
  - For Externals without children (an editor), the inner DOM belongs to the library. But values used in Go (the body text, etc.) are synced to Go state via `onChange`
- Even when a library moves children, like sorting (SortableJS), the source of truth for the order is Go state
  - If the library only moves the DOM without fixing the state, the next re-render puts it back in state order
  - So the move is reported to Go via `onMove`, Go reorders the state, and re-render + morph aligns the DOM
  - In Vue / React (virtual DOM), the DOM moved by the library must first be reverted. templrx's morph compares the real DOM with the new HTML directly, so it will likely match without reverting (needs verification)

```templ
templ Sortable(onMove func(from, to int)) {
	@templrx.External("./sortable.ts") {
		{ children... }
	}
}

templ TodoList(initial []string) {
	{{ items := templrx.State(initial) }}
	@Sortable(func(from, to int) { items = move(items, from, to) }) {
		for _, it := range items {
			<li>{ it }</li>
		}
	}
}
```

```ts
export default defineExternal<Sortable>((host, props, { onUnmount }) => {
	const s = Sortable.create(host, {
		onEnd(e) {
			props.onMove(e.oldIndex!, e.newIndex!) // reorder in Go state and reflect via morph
		},
	})
	onUnmount(() => s.destroy())
})
```

- Pure value transformations (highlighting, markdown) are done on the server with Go libraries, or as an External that renders the result

Distribution:

- Externals can be distributed as Go modules. Commonly used libraries can be used with just `go get`, without the user writing TS
- Libraries built as Web Components can be used directly as tags. React / Vue-only libraries cannot
- Future: the compiler reads npm `.d.ts` files and calls them directly without an External

Division of roles with browser APIs:

- Browser APIs: called directly from Go with types. Go bindings are generated from WebIDL (the official type definitions of browser APIs), the same approach as Rust's web-sys
  - Since the definitions come from official specs, there is no "grow an ecosystem" problem like with npm libraries
  - Start by hand-writing only frequently used APIs, and switch to generation later
- npm libraries: write TS in an External
- Anything that fits neither: the untyped escape hatch

## 5. How it works (tentative)

### 5.1 Overview

```
What users write   .templ (components) / handlers / .ts glue for libraries
───────────────────────────────────────────────
templrx            templrx generate (compiler) / browser runtime / API for templ
───────────────────────────────────────────────
Built on           templ / Turbo, idiomorph (browser) / hotwire-go's turbo (server-side helpers)
```

- Built on templ and hotwire. Neither is forked
- Only two things are added when introducing it to an existing templ project
  - `templrx generate` in the build pipeline (same feel as adding the Tailwind CLI)
  - One line of `@templrx.Head(...)` in the layout
- Handlers, static file serving, and routing stay the same

### 5.2 Flow

1. Initial render: the handler renders templ as usual. The generated code, modified by `templrx generate`, writes boundary markers, props, and state at the positions of templrx components
2. Startup (hydration): the runtime inside `templrx.gen.js` finds the markers, runs the component functions compiled to JS with the restored props and state, and binds closures to the DOM
3. Interaction: event → closure → assignment to state → re-run the component function → apply with morph. No server communication
4. Server communication: form / link → handler → HTML → Turbo applies it. State is kept for the same component

```mermaid
sequenceDiagram
	actor U as User
	participant R as templrx runtime (browser)
	participant C as Component (JS)
	participant T as Turbo (browser)
	participant S as Handler (server)

	Note over U,S: 1. Initial render
	U->>S: GET /articles
	S->>S: Render with templ (generated code writes props and state)
	S-->>R: HTML

	Note over U,S: 2. Startup (hydration)
	R->>C: Restore props and state, run function
	C-->>R: Bind closures to DOM

	Note over U,S: 3. Interaction (no server communication)
	U->>R: Click
	R->>C: Call closure
	C->>C: Assign to state
	C->>C: Re-run function
	C-->>R: New HTML
	R->>R: Apply with morph

	Note over U,S: 4. Server communication
	U->>T: Submit form
	T->>S: Request
	S-->>T: HTML (or redirect)
	T->>T: Apply with morph / replace
	T-->>R: DOM changed
	R->>C: Mount new components, keep state for same ones
```

### 5.3 Parts of templrx

#### 5.3.1 templrx generate (compiler)

Reads templ's generated code and produces both the server and browser outputs. At its core is a Go-to-JS compiler; bundling is delegated to esbuild.

- The command name pairs with `templ generate` (`templ generate` → `templrx generate`). It "generates" the modifications to generated code, the JS, and the TS types all together

Server side (modifies `_templ.go`):

- Functions that use templrx features (`templrx.State`, `templrx.OnClick`, `templrx.External`, etc.) are identified as "components that run in the browser"
- At the start of rendering in that function's generated code, inject code that writes boundary markers, props, and state. Since it writes during rendering, no post-processing (middleware, etc.) is needed
- Accept as natural that introducing templrx rewrites templ's generated output
- Error if `templrx.State` is called inside `if` / `for`

Browser side (produces `templrx.gen.js`):

- Compiles components to JS. A custom compiler, using GopherJS as a reference. No WASM (output is too large)
- Limit the target to component code to keep output small
- Inject screen update logic at assignments to state
- Also handle goroutines / channels. Stop them with a ctx tied to the component's lifetime (structured concurrency). reflect is deferred
- Replace the templ runtime with a templrx alternative implementation for compilation
  - The real one depends on `reflect`, `net/http`, `html/template`, etc. and is heavy
  - The generated code calls about 25 APIs, mostly "escape and write to buffer" (counted in kakkky.dev)
  - Risk: `templruntime` is a fairly internal API and may change between versions. State the supported range explicitly and keep up
- Bundle External TS, the templrx runtime, Turbo, and idiomorph into a single file
- Generate TS types (`templrx:types`) from External function signatures

#### 5.3.2 Browser runtime

- Handles hydration and re-render + morph
- State across navigation follows the mainstream (React / Svelte)
  - Same component (same position and key): keep it; otherwise recreate. Initial values are used only on mount
  - Escape hatches: key (force recreate), `templrx.Persist(initialValue)` (keep across navigation)
- Component boundaries and External boxes are custom elements. Even inside HTML that Turbo inserts later, the browser calls mount when they enter the DOM and unmount when they leave

#### 5.3.3 API for templ

- What users use inside templ: `templrx.State`, `templrx.Persist`, events such as `templrx.OnClick`, `templrx.External`, `templrx.Head`
- `templrx.Head(src)`: emits a `<script>` that loads `templrx.gen.js` and Turbo config meta tags (set `turbo-refresh-method` to morph, etc.)
- Users are not aware of hotwire. The use cases frame / stream covered are provided through templrx's component-centric API
  - Updating multiple places after a form submission: not needed. Redirect → apply the whole page with morph. State is kept for the same components
  - Partial navigation within a page (pagination inside a panel, etc.): wrap frames (e.g. `@templrx.Frame("comments") { ... }`). Turbo extracts the matching frame from the full page response on the browser side, so server-side support is not required
  - Lazy loading: wrap frame's `loading="lazy"` (e.g. `@templrx.Lazy("/comments")`)
  - Server push: wrap stream and SSE. Rather than "replace the DOM with this id", aim for a component-centric shape: "send new props to this component". Only this part needs a server-side API (handler registration, etc.)
- Uses hotwire-go's `turbo` package internally (emitting meta and frame tags, `StreamBroker` and SSE for push)
  - `stimulus` is what templrx replaces, so it is not used. `view` is not needed either
  - Note: hotwire-go has `go-redis` and `miniredis` as regular dependencies, so they end up in the user's module graph too

#### 5.3.4 CLI

Three commands. Day to day you use `templrx dev` and `templrx build`; `templrx generate` is a building block used inside them. Same positioning as Next.js's `next dev` / `next build`.

- `templrx dev`: for development. Keep one running and changes apply on save
- `templrx build`: for production. Runs `templ generate` → `templrx generate` → `go build` in order
- `templrx generate`: modifies generated code and outputs `templrx.gen.js` and TS types. For people who want to plug it into an existing build pipeline (Makefile, Dockerfile, `go:generate`, etc.)

**Development (`templrx dev`)**

1. Watches `.templ` / `.ts` / `.go` and runs the following depending on what changed
   - `.templ` changed: `templ generate` → `templrx generate` (modify generated code and rebuild `templrx.gen.js`) → restart server → reload browser
   - Only `.ts` changed: `templrx generate` (rebuild only `templrx.gen.js`) → reload browser. No server restart
   - `.go` changed: restart server → reload browser
2. `templrx dev` guarantees the order of `templ generate` and `templrx generate`. Running `templ generate --watch` separately would overwrite the modified generated code, so do not use them together
3. Automatic browser reload uses the same mechanism as templ's `-proxy`
4. `templrx.gen.js` is output with source maps for debugging

**Production (`templrx build`)**

1. `templ generate`: produce server-side Go
2. `templrx generate`: modify generated code and produce `templrx.gen.js`
3. `go build`: produce the binary
4. `templrx.gen.js` is served like existing static files (embed with `//go:embed` and serve with `http.FileServer`, etc.). This is left to the user's existing setup

**Location and shape of generated files**

```
myapp/                          (Go module root)
  go.mod
  tsconfig.json                 ← templrx generate (created only the first time if missing)
  templrx.gen.js                ← templrx generate (every time)
  templrx.gen.d.ts              ← templrx generate (every time)
  app/articles/
    tag_filter.templ            (written by user)
    tag_filter_templ.go         ← templ generate → modified by templrx generate (every time)
    markdown_editor.templ       (written by user)
    markdown_editor_templ.go    ← templ generate → modified by templrx generate (every time)
    markdown_editor.ts          (written by user)
```

- `xxx_templ.go`
  - Location: next to the `.templ`. Shape: Go code (templ's output with templrx's write logic injected)
  - Whether to commit it to git is up to the user, as before
- `templrx.gen.js`
  - Location: module root by default. To output into an existing static file directory, change it with `-o` (`templrx generate -o ./static`)
  - Shape: a single ES module JS file (includes the templrx runtime, Turbo, idiomorph, components compiled from Go, and External TS)
  - Served through the existing static file setup, like Tailwind's CSS
- `templrx.gen.d.ts`
  - Location: module root by default. Shape: TS type definitions. Declares `"templrx:types"` (External prop types) and `"templrx"` (types for APIs like `defineExternal`)
- `tsconfig.json`
  - Location: module root. Shape: minimal config that includes `.ts` and `templrx.gen.d.ts`
  - Exists so the TS LSP can read the types. Left untouched if it already exists (missing settings are reported as warnings). Committed to git
- Names and markers: generated files have names that make it obvious they are generated (following conventions like Go's `_gen.go` / `.pb.go` / `_templ.go` and TS's `.gen.ts`)
  - Files templrx creates are `.gen.js` / `.gen.d.ts`
  - Every generated file starts with `// Code generated by templrx. DO NOT EDIT.` (Go's official convention. gopls and golangci-lint use it to detect generated files)
  - `_templ.go` keeps templ's name. Its first line is rewritten to something like `// Code generated by templ and templrx. DO NOT EDIT.` to indicate templrx modified it
- Git handling: nothing templrx generates must be excluded from git. As with `_templ.go`, whether to commit is up to the user
  - For teams that commit `_templ.go`, it is natural for templrx's modifications to be committed with it
  - `templrx.gen.js` is treated like Tailwind's CSS (commit it or build it in CI, depending on the team)
  - If `templrx.gen.d.ts` is committed, TS types work in the editor right after cloning without running `templrx generate`
  - templrx does not modify `.gitignore`

**Configuration is command options only**

- No config file. templ itself has no config file and works with CLI options only, so we match that
- No guessing of locations either. The default is a flat layout at the module root, and those who want something else specify options
  - `-o`: output directory. `templrx.gen.js` and `templrx.gen.d.ts` are placed side by side
  - Specifying a public directory also publishes the type definitions, but they only contain External prop types, so that is fine. An option to output type definitions elsewhere can be added later if needed
- Options are written in Makefile, Taskfile, or `//go:generate` lines (as templ users already do)

```go
//go:generate templrx generate -o ./static
```

**npm packages**

How dependencies are handled when using JS libraries (`codemirror`, etc.) in Externals.

- Use the standard shape (`package.json` + `node_modules/`). No custom cache or lockfile
  - The main reason is to make TS types work in the editor. The TS LSP can basically only read npm package types when they are in `node_modules/`
  - templrx resolves from `node_modules/` with esbuild's Go API and bundles into `templrx.gen.js`
  - npm ecosystem tools like Renovate and Dependabot work as-is
- Two stages for installing
  - First: install with whatever package manager the user likes, such as npm / pnpm / bun. The lockfile is that package manager's
  - Later: provide `templrx add codemirror` for people without Node. Fetch from the npm registry in Go and write into the same `package.json` / `node_modules/` (same idea as Bun and Deno). Which lockfile format to follow will be decided then
- npm packages are only needed when using JS libraries in Externals. Projects that only use templrx components need neither `package.json` nor Node


## 6. Open questions

Needs verification:

- Whether the generated code runs in the browser with the alternative templ runtime implementation
- The mechanism for binding closures to the DOM during hydration (whether `templrx.OnClick` can work in the browser as "register the closure and return a marker attribute")
- Whether re-render + morph is fast enough
- Whether DOM moved by a library (SortableJS, etc.) lines up correctly with state update + morph, without reverting
- How `templrx generate` injects the write logic into `_templ.go` (where and how in templ's generated code). Keeping up with differences in generated code across templ versions
- Whether the idiomorph bundled inside Turbo 8 can be called from outside. If not, bundle idiomorph separately in the templrx runtime

Needs design:

- Hydration of nested components: since children are recreated on parent re-render, is it enough to embed and restore state only at the outermost level? How to carry over child state
- Props are also serialized and embedded, so large data (`tags`, etc.) bloats the HTML
- Whether to provide a short form for two-way value sync with Externals (something like `templrx.Bind(&body)`, equivalent to Svelte's `bind:value`)
- How to call External methods imperatively from Go (`editor.Focus()`, etc. Candidate: declare an interface and receive it via a ref)
- When distributing an External as a Go module, how to communicate the npm dependencies it needs to the user's project `package.json`
- Whether to add a mechanism to call JS functions with types (function) if it becomes truly necessary
- How much of the browser API bindings to hand-write, and when to switch to generation from WebIDL
- How to represent Go values in JS (a representation close to JS would make conversion for External exchange nearly unnecessary)
- Whether to detect mutations inside state (`items[i].Done = true`)
- Whether to re-render after events even if state did not change, to realign the DOM with state (direction: realign)
  - Example: if Go rejects a Sortable move, the state stays unchanged while the DOM remains moved
  - React's controlled components and Elm realign. Vue / Svelte do not, and the drift is a known pitfall
  - Realigning fits the principle that "Go state is the source of truth"
- Whether event handlers can also take argument-less functions (`func()`) (otherwise you have to write `func(_ dom.MouseEvent)`)
- Whether to provide a short form for two-way sync between input values and state (something like `templrx.Bind(&q)`, same as for Externals)
- A mechanism to attach keys (ids) to list items so morph can treat elements as "moved"
- Design of APIs wrapping the frame / stream use cases (partial navigation, lazy loading, push). Especially how to shape push as "send new props to a component"
- Whether to bundle JS into one file, or split per component and load only what is needed (a single bundle grows as pages increase)
- What to do about a set of basic components (buttons, dialogs, etc.)

## 7. Rejected ideas

- Server Actions: bring server concepts into the frontend
- Custom template syntax: would require building our own LSP
- Building HTML with a Go DSL (gomponents style): loses the HTML feel
- Distributing hand-written JS binding packages: means growing an ecosystem from scratch
- Using WASM / GopherJS as-is: output is too large
- Having users use hotwire-go directly (import it when frame / stream is needed): users would have to go back and forth between two ideas, "templrx components" and "Turbo DOM ids"
- Alpine.js / Datastar: expressions are strings with no types
- Extending the life of Stimulus: imperative DOM manipulation remains
- Splitting the JS boundary into three (widget / action / function): more concepts, harder to use. Unified into one
- Making state a custom type changed with `Get()` / `Set()` (React / Solid style): verbose. Solved with a type alias
- Making components a struct + `View()` method placed with `templrx.Mount` / `templrx.Root`: callers would have to distinguish "templ components" from "templrx components". Placing with `@TagFilter{...}` and hand-writing an entry templ function were rejected for the same reason. Went with plain templ functions that use templrx features
- Binding events with a generic `templrx.On(templrx.Click, func(e dom.MouseEvent) {...})`: one function is enough, but `templrx.OnClick(...)` reads better. The growing number of functions is solved by generating them from WebIDL
- Putting server-side injection in a separate `_templrx.go` file: Go cannot define two functions with the same name, and the relationship with templ's output becomes unclear
- Rendering with `templrx.Render` and embedding JS directly in HTML / blank-importing a generated `templrxbundle/` package to embed into the binary: existing templ projects serve their own static files, so treating it as a static file like Tailwind's CSS is more natural. Handlers stay unchanged too
- Registering a route for serving JS (`templrx.Assets()`) / fetching JS by adding a marker to the current page URL (`?_templrx=app.js`): not needed since it is treated as a static file
- Doing server-side injection at runtime (`templrx.Render` or middleware inserts markers into the rendered HTML): rewriting HTML afterwards is unnatural. Props cannot be captured without modifying generated code. Accepting that introducing templrx rewrites templ's output, `templrx generate` modifies `_templ.go`
- Making components declare boundaries and props explicitly (`{ templrx.Root(ctx, tags)... }`): props can be forgotten
- Allowing locations to be changed via a config file (`templrx.yaml`): templ has no config file, so match its CLI options
- Guessing the default location of `templrx.gen.js` (`./static/`, etc.): differs per project and guesses are often wrong. Went with a flat layout at the root, changed with `-o`
- Managing npm packages with a custom cache (`~/.cache/templrx/`) and custom lockfile (`templrx.lock`): the TS LSP cannot find types, degrading the editor experience. npm ecosystem tools cannot be used either
- Loading npm packages via CDN (esm.sh) + importmap: the TS LSP does not fetch remote types. Production depends on an external CDN
- Naming the command `templrx bundle`: it modifies generated code, compiles to JS, bundles, and generates types; "bundle" only describes the bundling part
- Hiding generated files (`_templ.go`) (via `.gitignore`, or writing to a cache with `templ generate -stdout` and building with `go build -overlay`): would force changes to the existing workflow when adding to a templ project. Follow templ's conventions for where generated files go
- Declaring state with tags (`templrx:"state"` / `state:""`): keys should be named by role, but `state:""` has an empty value and looks awkward
- Inferring state from writes: we want it declared explicitly
- Pointing to External TS with tags (`ts:` / `templrx:` / `src:`): since it became function-based, it is pointed to by the argument of `templrx.External("./x.ts")`
- Expressing External lifecycle via return values (`return { update, destroy }`, Svelte action style): the meaning of return values is hard to read. Went with registration via `onUpdate` / `onUnmount`
- Passing new values to `onUpdate` (Svelte action style): the outer `props` would be fixed to mount-time values, creating a stale-value trap. Made `props` always latest and pass `prev`
- Naming the External lifecycle destroy (Svelte style): aligned with the rendering lifecycle (mount / update / unmount)
- Writing Externals as classes (Lit / Stimulus style): registration lets you write only the stages you need, top to bottom
- Calling TS components widget / Island / Script: widget does not fit behavior-only things (tooltip) and is confusable with Flutter's meaning. Island drifts from Astro's meaning of "interactive islands in a static page". Script is confusable with templ's `script`

## 8. References and alternatives

References:

- Svelte 5 (runes), Solid, Qwik (resumability), Leptos / Dioxus
- Rust's web-sys (generates browser API bindings from WebIDL)
- Svelte's `use:action`, LiveView's `phx-update="ignore"`, Astro's `transition:persist`
- [GopherJS](https://github.com/gopherjs/gopherjs), [go-echarts](https://github.com/go-echarts/go-echarts)

Alternatives and similar projects (mostly WASM-based):

- [gsx](https://github.com/gsxhq/gsx): JSX-like Go templates. Server side only
- [vango](https://pkg.go.dev/github.com/vango-go/vango): LiveView-style with server-held state. Also has islands and WASM
- [vane](https://pkg.go.dev/github.com/filipejohansson/vane): Go + WASM, JSX-like frontend framework
- [VJftw/vigor](https://github.com/VJftw/vigor): SolidJS ideas in Go + WASM
- [Nu11ified/golem](https://pkg.go.dev/github.com/Nu11ified/golem): Go + WASM reactive web framework
- [ForgeUI](https://pkg.go.dev/github.com/xraph/forgeui): gomponents-based SSR-first UI framework
- [GoWebComponents](https://pkg.go.dev/github.com/monstercameron/GoWebComponents/v4): Go + WASM React-like components

What sets templrx apart: compiles to JS instead of WASM / the server holds no state / built on templ.

## 9. Naming

- `github.com/kakkky/templrx`. Makes templ reactive (templ + rx)
  - The name signals that it is templ-specific. Since it extends templ, it takes the form "templ + something"
  - rx is a notation popularized as short for Reactive Extensions (RxJS, RxGo, etc.). Regardless of the approach (streams or assignment), it is used to mean "templ made reactive"
  - No repository with the same name on GitHub (as of 2026-12-04)
- History
  - Originally `vivid` (building lively UIs in Go), but we decided to include templ-specificity in the name
  - templx: in Go, x means "experimental extension" (`golang.org/x`), and the templ-go organization also has `templ-go/x`, which is confusing
  - templive: did not like the sound
  - templfx: looks like FX trading or Uber's DI framework `uber-go/fx`
  - templux: unclear whether it splits as "templ-ux" or "temp-lux"
