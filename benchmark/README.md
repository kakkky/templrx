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

- **Client updates: templrx is still the slowest, at 5.4× vanilla** (geometric mean of "total").
  React is 3.5×, Preact 3.0×, Vue 1.7×, Svelte 1.6×, Solid 1.3×. Before the runtime changes
  below, templrx was at 9.5×.
  - Creating and replacing rows is on par with React and Preact: create 1,000 rows 23.2 ms
    (React 25.2), replace all rows 22.9 ms (React 24.4). Creating 10,000 rows (214.5 ms) is
    faster than React (322.2).
  - A small change inside one large component still costs ~20–36 ms (select, swap, remove,
    partial update), because the component renders all of its 1,000 rows again. React takes
    5–19 ms and Solid under 2 ms.
  - A change to a child component's own state re-renders only that child: 0.7 ms with 1,000
    sibling components.
- **Memory: among the lowest.** 3.01 MB with 1,000 rows (Solid 3.10, React 4.12). There is no
  virtual DOM and no per-node reactive graph.
- **Bundle: mid-sized, ~26 KB brotli for a Counter.** That is less than half of React (57 KB), a
  bit more than Vue (22 KB), and 5–7× Preact or Solid. Most of it is Turbo, which templrx needs
  for navigation, forms and server updates.
- **SSR: 1.8× plain templ, +25 % HTML** for 1,000 rows, from the props sent as JSON for
  hydration. That is faster than `html/template`, React and Preact SSR, and about 3× slower than
  Vue and Svelte.

## Results

### Client updates: total (script + style/layout) (median ms, 10 samples)

| operation | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| create 1,000 rows | 14.6 | 23.2 | 25.2 | 23.6 | 18.9 | 17.9 | 16.2 |
| replace all 1,000 rows | 16.2 | 22.9 | 24.4 | 28.0 | 20.2 | 19.3 | 17.3 |
| partial update (every 10th of 1,000) | 4.3 | 24.0 | 8.5 | 9.5 | 5.2 | 4.8 | 6.0 |
| select row | 0.2 | 20.1 | 4.9 | 5.3 | 0.9 | 1.3 | 0.4 |
| swap rows | 1.4 | 35.8 | 19.3 | 7.5 | 2.3 | 1.9 | 1.8 |
| remove row | 1.3 | 21.8 | 6.5 | 6.8 | 4.2 | 2.2 | 1.8 |
| create 10,000 rows | 147.7 | 214.5 | 322.2 | 225.2 | 176.9 | 165.7 | 156.6 |
| append 1,000 rows to 1,000 | 17.7 | 43.8 | 25.3 | 29.5 | 20.4 | 20.0 | 18.6 |
| clear 1,000 rows | 1.9 | 3.7 | 5.1 | 3.3 | 3.7 | 3.5 | 2.6 |
| **geometric mean vs vanilla** | **1.00** | **5.39** | **3.48** | **3.01** | **1.71** | **1.57** | **1.27** |

### Client updates: script only (median ms, 10 samples)

| operation | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| create 1,000 rows | 2.5 | 11.1 | 12.8 | 11.8 | 7.2 | 6.1 | 4.5 |
| replace all 1,000 rows | 4.5 | 11.2 | 12.7 | 16.1 | 8.5 | 7.6 | 5.7 |
| partial update (every 10th of 1,000) | 0.4 | 20.1 | 5.0 | 5.6 | 1.4 | 1.2 | 1.6 |
| select row | 0.1 | 20.0 | 4.8 | 5.3 | 0.9 | 1.3 | 0.4 |
| swap rows | 0.1 | 25.7 | 9.9 | 6.4 | 1.2 | 0.8 | 0.6 |
| remove row | 0.2 | 20.8 | 5.5 | 5.7 | 3.3 | 1.1 | 0.8 |
| create 10,000 rows | 21.3 | 83.3 | 194.9 | 93.3 | 48.6 | 38.3 | 28.8 |
| append 1,000 rows to 1,000 | 2.9 | 28.4 | 10.6 | 14.6 | 5.6 | 5.4 | 3.9 |
| clear 1,000 rows | 1.8 | 3.6 | 5.0 | 3.2 | 3.6 | 3.4 | 2.5 |
| **geometric mean vs vanilla** | **1.00** | **18.31** | **10.95** | **9.89** | **4.07** | **3.29** | **2.34** |

### Memory (JS heap after GC, MB)

| | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| ready (empty table) | 1.84 | 2.19 | 2.30 | 1.94 | 2.08 | 1.94 | 1.87 |
| 1,000 rows | 2.08 | 3.01 | 4.12 | 4.08 | 3.77 | 3.37 | 3.10 |

### templrx: toggle the state of 1 of 1,000 child components (median ms, 10 samples)

script 0.7 ms, total 0.7 ms

### Bundle size (KB)

| app | Counter raw | Counter gzip | Counter brotli | Bench raw | Bench gzip | Bench brotli |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| vanilla | 0.2 | 0.2 | 0.1 | 2.2 | 1.1 | 0.9 |
| templrx | 106.2 | 29.9 | 26.2 | 114.3 | 31.9 | 27.9 |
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
| Go html/template | 14.1 | 1422.8 | 159,815 |
| Go templ | 1.9 | 208.6 | 159,815 |
| Go templ + templrx | 4.1 | 371.2 | 199,826 |
| Node react | 13.9 | 1352.8 | 159,815 |
| Node preact | 11.6 | 1127.3 | 159,815 |
| Node vue | 4.7 | 118.6 | 159,831 |
| Node svelte | 1.5 | 132.0 | 159,847 |
| Node solid | 3.0 | 174.5 | 176,708 |

## Runtime improvements

The first run of this benchmark showed where templrx lost time. These changes followed, each
measured with the same setup (templrx, median of "total", 10 samples):

| | before | after |
| --- | ---: | ---: |
| replace all 1,000 rows | 325.8 ms | 22.9 ms |
| select row | 36.5 ms | 20.1 ms |
| partial update | 40.6 ms | 24.0 ms |
| swap rows | 53.3 ms | 35.8 ms |
| remove row | 38.8 ms | 21.8 ms |
| append 1,000 rows | 59.2 ms | 43.8 ms |
| toggle 1 of 1,000 child components | 16.7 ms¹ | 0.7 ms |
| **geometric mean vs vanilla** | **9.54** | **5.39** |
| SSR, 1,000 rows | 977 µs, 243,826 B² | 371 µs, 199,826 B |
| bundle, Counter (brotli) | 25.8 KB | 26.2 KB |

¹ After the first two changes; the child benchmark was added with the third.
² With the same markup as the other renderers (the first run of this benchmark rendered an extra
  `class` attribute in the templrx SSR table).

1. **Morph with idiomorph directly** (`069d144`). Turbo's `morphChildren` dispatched
   `turbo:before-morph-element` / `turbo:before-morph-attribute` as `CustomEvent`s for every node
   it visited, which was about half of a small update. The runtime now calls the idiomorph bundled
   in Turbo directly. Turbo still morphs pages, frames and slots with its events.
2. **Drop elements whose id is gone before morphing** (`ae7798c`). idiomorph never reuses an
   element whose id is missing from the new content, but it scanned past every such element for
   each new node. Replacing all rows was O(n²) (`isSoftMatch` and `getAttribute` were ~340 of
   ~400 ms). It is now linear and costs the same as creating the rows.
3. **Re-render only the component whose state changed** (`8a69806`). Before, any state change
   rendered the whole root. Now a component renders alone into its
   `<templrx-component data-rx-id>`. Handlers and Externals are addressed per component
   (`data-rx-on-click="<component>.<index>"`).
4. **Lighter SSR** (`c83aa1a`). Props are written in a single-quoted attribute. JSON strings
   escape `'`, `<`, `>` and `&`, so the JSON needs no HTML escaping; before, every `"` became
   `&#34;`. The props encoder no longer goes through `fmt` and `encoding/json`. The server also no
   longer writes empty `data-rx-on-*` attributes, which the browser replaced on hydration anyway.

## Where the remaining gap is

templrx still renders a whole component to an HTML string and morphs it into the DOM. The cost of
a change is proportional to the size of the component that owns the state, not to the size of the
change.

- **Select / partial update / remove (~20 ms):** all 1,000 rows of the table component are
  rendered, parsed and walked by idiomorph. Splitting rows into child components with their own
  state makes row-local changes cheap (0.7 ms). A change in the table's own state, like which row
  is selected, still renders every row.
- **Swap rows (~36 ms):** idiomorph has no keyed move. To bring row 998 to position 1, it moves the
  rows in between out and back in. Keyed lists (a TODO in `templrx.js`) would turn this into two
  moves.
- **Bundle:** Turbo (Drive, Frames, Streams) is most of the bundle and is needed for navigation,
  forms and server updates. Splitting it would only pay off for pages that use none of them.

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
npm run bench                    # build, size, ssr, client, child (~15 min); writes results/*.json
node scripts/report.mjs          # Markdown tables from results/*.json
```

`SAMPLES=3 ONLY=templrx,react npm run bench:client` runs a quick subset.

## Layout

```
benchmark/
├── apps/
│   ├── shared/data.js         labels by id, shared by the JS apps
│   ├── templrx/               Go module: table app (view/bench.templ), child components
│   │                          (view/rows.templ), SSR benchmarks, server
│   ├── templrx-counter/       Go module with only the Counter, for its bundle size
│   └── <framework>/{bench,counter,ssr}/
├── scripts/
│   ├── build.mjs              Vite builds + templrx generate --minify
│   ├── client.mjs             client updates and memory (Playwright + Chrome)
│   ├── child.mjs              templrx: toggle one of 1,000 child components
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
- templrx on the `poc` branch, at the commit that last updated `results/`
