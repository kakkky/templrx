# templrx benchmark

templrx (PoC) compared with major UI frameworks on the same tasks:

- **Client updates**: a keyed table of rows, modelled on
  [js-framework-benchmark](https://github.com/krausest/js-framework-benchmark) (create, replace,
  partial update, select, swap, remove, append, clear).
- **Memory**: JS heap after GC, empty and with 1,000 rows.
- **Bundle size**: JS shipped for a one-button Counter and for the table app.
- **SSR**: rendering the same table on the server, Go and Node.

Compared: hand-written DOM (`vanilla`, the lower bound), templrx, React 19, Preact 11, Vue 3.5,
Svelte 5, Solid 1.9. htmx and Alpine.js appear in the size table as SSR-first references; they
have no client-side component model to run the table on.

> [!NOTE]
> Numbers from one machine (see [Environment](#environment)). Compare frameworks against each
> other and against `vanilla`, not across machines. templrx is a proof of concept; the
> point is to see where its design (render Go to an HTML string, morph it into the DOM) stands.

## Summary

- **Client updates: templrx is the slowest** — geometric mean 9.5× vanilla on "total" (React 3.5×,
  Preact 2.9×, Vue 1.7×, Svelte 1.6×, Solid 1.3×).
  - Close to the others where there is nothing to diff: create 1,000 rows (22.9 ms vs React 25.2),
    create 10,000 rows (216.6 ms, faster than React's 325.1), clear (4.8 ms).
  - Small updates on a 1,000-row component cost ~35–55 ms (select, swap, remove, partial update),
    because the whole component is rendered and morphed (React 5–20 ms, Solid < 6 ms).
  - Replacing all rows takes ~325 ms (others 18–28 ms): idiomorph matches the new rows in O(n²).
- **Memory: among the lowest** — 2.98 MB with 1,000 rows (Solid 3.10, React 4.12). The DOM is the
  state; there is no virtual DOM or per-node reactive graph.
- **Bundle: mid-sized, ~26 KB brotli for a Counter** — less than half of React (57 KB), a bit more
  than Vue (22 KB), 5–7× Preact/Solid. Most of it is the vendored Turbo; it grows slowly with the app
  (+1.5 KB for the table app).
- **SSR: 5.4× plain templ, +58 % HTML** for 1,000 rows (props as escaped JSON plus handler
  attributes). Still faster than `html/template` and React SSR, on par with Preact, 4–9× slower than Vue/Svelte.

## Results

### Client updates: total (script + style/layout) (median ms, 10 samples)

| operation | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| create 1,000 rows | 14.4 | 22.9 | 25.2 | 23.9 | 19.5 | 17.8 | 16.9 |
| replace all 1,000 rows | 16.0 | 325.8 | 25.6 | 28.1 | 20.6 | 19.5 | 17.6 |
| partial update (every 10th of 1,000) | 4.3 | 40.6 | 8.8 | 9.2 | 5.2 | 5.2 | 6.0 |
| select row | 0.2 | 36.5 | 4.8 | 5.3 | 1.0 | 1.4 | 0.5 |
| swap rows | 1.3 | 53.3 | 19.6 | 6.9 | 2.2 | 1.9 | 1.8 |
| remove row | 1.3 | 38.8 | 6.7 | 6.8 | 4.1 | 2.1 | 1.7 |
| create 10,000 rows | 146.6 | 216.6 | 325.1 | 226.3 | 178.0 | 166.0 | 158.7 |
| append 1,000 rows to 1,000 | 17.8 | 59.2 | 25.4 | 29.5 | 20.4 | 20.4 | 19.9 |
| clear 1,000 rows | 2.0 | 4.8 | 5.1 | 3.3 | 3.7 | 3.7 | 2.8 |
| **geometric mean vs vanilla** | **1.00** | **9.54** | **3.45** | **2.93** | **1.69** | **1.57** | **1.29** |

### Client updates: script only (median ms, 10 samples)

| operation | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| create 1,000 rows | 2.5 | 10.8 | 12.8 | 11.9 | 7.6 | 6.1 | 4.7 |
| replace all 1,000 rows | 4.4 | 313.9 | 13.5 | 16.2 | 8.8 | 7.8 | 5.8 |
| partial update (every 10th of 1,000) | 0.4 | 36.7 | 5.2 | 5.3 | 1.4 | 1.3 | 1.7 |
| select row | 0.1 | 36.4 | 4.8 | 5.3 | 0.9 | 1.3 | 0.4 |
| swap rows | 0.1 | 42.9 | 10.2 | 5.8 | 1.2 | 0.8 | 0.7 |
| remove row | 0.2 | 37.7 | 5.7 | 5.8 | 3.2 | 1.1 | 0.7 |
| create 10,000 rows | 21.0 | 84.9 | 196.4 | 93.5 | 49.2 | 38.2 | 29.2 |
| append 1,000 rows to 1,000 | 2.8 | 43.9 | 10.6 | 14.6 | 5.6 | 5.1 | 4.8 |
| clear 1,000 rows | 1.8 | 4.8 | 5.0 | 3.2 | 3.6 | 3.5 | 2.7 |
| **geometric mean vs vanilla** | **1.00** | **37.30** | **11.19** | **9.85** | **4.11** | **3.34** | **2.45** |

### Memory (JS heap after GC, MB)

| | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| ready (empty table) | 1.84 | 2.19 | 2.30 | 1.94 | 2.08 | 1.94 | 1.87 |
| 1,000 rows | 2.08 | 2.98 | 4.12 | 4.08 | 3.77 | 3.37 | 3.10 |

### Bundle size (KB)

| app | Counter raw | Counter gzip | Counter brotli | Bench raw | Bench gzip | Bench brotli |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| vanilla | 0.2 | 0.2 | 0.1 | 2.2 | 1.1 | 0.9 |
| templrx | 104.7 | 29.4 | 25.8 | 110.9 | 31.1 | 27.3 |
| react | 213.0 | 65.7 | 56.7 | 214.7 | 66.4 | 57.3 |
| preact | 12.7 | 5.4 | 4.9 | 17.5 | 7.4 | 6.8 |
| vue | 61.7 | 24.0 | 21.9 | 64.2 | 25.0 | 22.9 |
| svelte | 28.1 | 11.2 | 10.1 | 39.3 | 15.5 | 14.1 |
| solid | 10.5 | 4.1 | 3.7 | 14.0 | 5.6 | 5.1 |
| htmx 2 (library only) | 51.0 | 16.5 | 14.9 | | | |
| Alpine.js 3 (library only) | 54.7 | 19.4 | 17.6 | | | |

### SSR (µs per render, single thread)

| renderer | 10 rows | 1,000 rows | HTML bytes (1,000 rows) |
| --- | ---: | ---: | ---: |
| Go html/template | 13.9 | 1412.1 | 159,815 |
| Go templ | 1.8 | 205.5 | 159,815 |
| Go templ + templrx | 11.5 | 1102.8 | 252,826 |
| Node react | 13.1 | 1292.3 | 159,815 |
| Node preact | 11.5 | 1112.8 | 159,815 |
| Node vue | 4.4 | 118.3 | 159,831 |
| Node svelte | 1.5 | 128.4 | 159,847 |
| Node solid | 3.1 | 261.2 | 176,708 |

## Why templrx is where it is

templrx re-renders the **whole root component** to an HTML string on every state change and morphs
it into the DOM with the idiomorph bundled in Turbo (`internal/generator/bundler/templrx.js`,
`Root.render` → `morph`). There is no virtual DOM diff and no fine-grained reactivity, so the cost of
a small change grows with the size of the component, not with the size of the change.

CPU profiles (`npm run profile:templrx -- select|replace`, unminified bundle) show where the time
goes:

- **Select row (~36 ms vs 1–5 ms)**: one class changes, but all 1,000 rows are rendered to a string,
  parsed, and walked by the morph. Turbo's morph also dispatches `turbo:before-morph-element` /
  `turbo:before-morph-attribute` as `CustomEvent`s for every node it visits: `dispatchEvent` +
  `CustomEvent` are ~11 ms of the ~40 ms sampled, `morphAttributes` ~8 ms.
- **Replace all rows (~300 ms)**: every row gets a new `id`. idiomorph's `findBestMatch` then scans
  the remaining old siblings for each new row, so the work is O(n²): `isSoftMatch` ~220 ms and
  `getAttribute` ~120 ms of ~400 ms sampled
  (`internal/generator/bundler/vendor/turbo.js`, `findBestMatch` / `isSoftMatch`).
- **Create rows from empty / clear** are close to the others: there is nothing to match, so morphing
  is mostly `innerHTML` parsing, which the browser does fast.
- **Bundle**: the bundle is dominated by the vendored Turbo (Drive, Frames, Streams and idiomorph).
  Minified on its own Turbo is about the size of the whole templrx Counter bundle; templrx's own
  runtime and the compiled components are small.
- **SSR**: templrx components write their props as JSON (`data-props`, HTML-escaped, so `"` becomes
  `&#34;`) and a `data-rx-on-*` attribute per handler. For 1,000 rows this is +58 % HTML and about
  5× the render time of plain templ. The JS frameworks here render HTML only; a real hydrated
  React/Vue page also ships its data (e.g. a JSON script tag), so this gap is smaller in practice.

Ideas these numbers point at (not done here):

- Morph without Turbo's per-node events (call idiomorph directly), or skip unchanged subtrees.
- Keys for lists (also noted as a TODO in `templrx.js`) so that rows can be matched by key instead of
  by idiomorph's sibling scan.
- Re-render only the component whose state changed instead of its root, so a list of row
  components does not render every row.
- Ship idiomorph without the rest of Turbo when Drive/Frames are not used.
- Encode props more compactly (e.g. `<script type="application/json">` instead of an escaped
  attribute).

## Method

### Client updates (`scripts/client.mjs`)

- Same app in every framework: buttons `#run`, `#runlots`, `#add`, `#update`, `#clear`, `#swaprows`
  and a `#tbody` of rows `id | label | x`. Rows are keyed by id (`key` / `(row.id)` / `<For>`; in
  templrx `<tr id="r{id}">`, which idiomorph matches on). Labels are derived from the id (no
  random numbers: `math/rand` does not run in templrx's browser subset), identically in Go
  (`apps/templrx/view/data.go`) and JS (`apps/shared/data.js`).
- Idiomatic, not tuned code: React uses `memo` rows, Vue `shallowRef` + `v-memo`, Svelte
  `$state.raw`, Solid `createSelector`. templrx keeps the rows in `templrx.State`.
- Each sample opens a fresh page in headless Chrome, runs the setup (e.g. create 1,000 rows) and
  times one click inside the page:
  - **script**: from `click()` until the DOM shows the result (checked by a `MutationObserver`).
    This includes the framework's scheduling delay (templrx renders in a `setTimeout(0)` after the
    event).
  - **total**: script plus style and layout of the new DOM, forced with a synchronous layout. Paint
    is left out: waiting for the next frame in headless Chrome added more vsync noise than most
    operations take.
- 10 samples per operation, the median is reported. No CPU throttling and no warm-up runs, so these
  are "first interaction after load" numbers.
- Memory: `HeapProfiler.collectGarbage` then `Runtime.getHeapUsage` (CDP), median of 3.

### Bundle size (`scripts/size.mjs`)

- JS frameworks: Vite 8 production build (minified, tree-shaken), all JS in `dist/<fw>/<page>`.
- templrx: `templrx generate --minify` (esbuild) of a module with only the Counter
  (`apps/templrx-counter`) and of the table app (`apps/templrx`).
- gzip level 9 and brotli quality 11 via Node's zlib.

### SSR (`scripts/ssr.mjs`)

- The same table markup (without click handlers, except templrx where a handler is what makes it a
  browser component) rendered to a string, 10 and 1,000 rows, single thread.
- Go: `go test -bench` (`apps/templrx/view/ssr_test.go`): `html/template`, templ, templ + templrx.
- Node: Vite SSR builds, each run in its own process: 1 s warm-up, then 3 s timed.
- Node and Go are different runtimes; the numbers say "how expensive is one render", not which
  server is faster under load.

## Run

Requirements: Go 1.26+, Node 22+, Google Chrome (or set `CHROME` to a Chrome/Chromium binary).

```sh
cd benchmark
npm install --legacy-peer-deps   # @vitejs/plugin-react and @preact/preset-vite disagree on @babel/core
npm run bench                    # build, size, ssr, client (~15 min); writes results/*.json
node scripts/report.mjs          # Markdown tables from results/*.json
```

`SAMPLES=3 ONLY=templrx,react npm run bench:client` runs a quick subset.

## Layout

```
benchmark/
├── apps/
│   ├── shared/data.js         labels by id, shared by the JS apps
│   ├── templrx/               Go module: table app (view/bench.templ), SSR benchmarks, server
│   ├── templrx-counter/       Go module with only the Counter, for its bundle size
│   └── <framework>/{bench,counter,ssr}/
├── scripts/
│   ├── build.mjs              Vite builds + templrx generate --minify
│   ├── client.mjs             client updates and memory (Playwright + Chrome)
│   ├── size.mjs               bundle sizes
│   ├── ssr.mjs, ssr-run.mjs   SSR
│   ├── profile-templrx.mjs    CPU profile of one templrx operation
│   └── report.mjs             Markdown tables
└── results/                   raw results (JSON)
```

## Environment

- Apple M1, 16 GB, macOS 15.5
- Go 1.27.1, Node v24.15.0, Chrome 158.0.8127.108 (headless, via playwright-core)
- React 19.3, Preact 11.2, Vue 3.5, Svelte 5.60, Solid 1.9 (vite-plugin-solid does not support Solid 2 yet), Vite 8.4; templ v0.3.1070
- templrx at the `poc` branch at the time of the commit that added this directory
