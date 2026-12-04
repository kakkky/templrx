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

- **Client updates: templrx is now close to React.** Geometric mean of "total" vs vanilla, after
  warm-up runs: templrx 2.83, React 2.62, Preact 2.43, Vue 1.35, Svelte 1.33, Solid 1.14. On the
  first interaction after load it is 3.59 (React 3.40). Before the runtime changes below it was 9.54.
  - Updating values without changing the structure is as fast as React or faster: select row
    2.9 ms (React 3.2), partial update 6.0 ms (React 7.4). The changed text and attribute values
    are patched in place.
  - Creating and replacing rows is on par with React and Preact. Creating 10,000 rows (211.5 ms)
    is faster than React (321.5).
  - Changing the structure of a large component is still slower: remove row 8.5 ms (React 4.1),
    swap rows 20.5 ms (16.5), append 28.6 ms (20.5). These go through a full render and a morph.
  - A child component's own state change re-renders only that child (0.8 ms with 1,000 siblings).
    Children whose props did not change are not rendered again when their parent is.
- **Memory: the lowest after vanilla.** 2.81 MB with 1,000 rows (Solid 3.10, React 4.12).
- **Bundle: ~29 KB brotli for a Counter.** That is half of React (57 KB), more than Vue (22 KB),
  and 6–8× Preact or Solid. Most of it is Turbo, which templrx needs for navigation, forms and
  server updates.
- **SSR: 1.8× plain templ, +25 % HTML** for 1,000 rows, from the props sent as JSON for
  hydration. That is faster than `html/template`, React and Preact SSR, and about 3× slower than
  Vue and Svelte.

## Results

### Client updates: total (script + style/layout), 5 warm-up runs (median ms, 10 samples)

| operation | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| create 1,000 rows | 14.1 | 20.0 | 17.5 | 20.7 | 16.4 | 15.6 | 16.7 |
| replace all 1,000 rows | 13.7 | 21.2 | 20.6 | 23.5 | 18.2 | 15.7 | 16.0 |
| partial update (every 10th of 1,000) | 4.8 | 6.0 | 7.4 | 8.0 | 5.2 | 5.2 | 6.2 |
| select row | 0.3 | 2.9 | 3.2 | 4.4 | 0.6 | 0.8 | 0.3 |
| swap rows | 1.4 | 20.5 | 16.5 | 5.3 | 1.8 | 1.9 | 1.7 |
| remove row | 1.3 | 8.5 | 4.1 | 5.3 | 2.2 | 1.8 | 1.5 |
| create 10,000 rows | 144.6 | 211.5 | 321.5 | 225.6 | 176.8 | 163.5 | 155.6 |
| append 1,000 rows to 1,000 | 17.3 | 28.6 | 20.5 | 23.5 | 19.4 | 17.5 | 17.3 |
| clear 1,000 rows | 1.8 | 3.5 | 3.6 | 2.7 | 2.7 | 2.8 | 2.3 |
| **geometric mean vs vanilla** | **1.00** | **2.83** | **2.62** | **2.43** | **1.35** | **1.33** | **1.14** |

### Client updates: script only, 5 warm-up runs (median ms, 10 samples)

| operation | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| create 1,000 rows | 2.0 | 8.0 | 5.8 | 8.4 | 4.0 | 3.1 | 2.6 |
| replace all 1,000 rows | 3.4 | 10.1 | 9.3 | 12.0 | 6.8 | 5.3 | 4.4 |
| partial update (every 10th of 1,000) | 0.3 | 2.4 | 3.2 | 4.0 | 0.9 | 0.9 | 1.2 |
| select row | 0.2 | 2.8 | 3.2 | 4.3 | 0.5 | 0.8 | 0.2 |
| swap rows | 0.2 | 11.8 | 8.2 | 4.1 | 0.5 | 0.7 | 0.4 |
| remove row | 0.2 | 7.5 | 3.0 | 4.2 | 1.1 | 0.7 | 0.3 |
| create 10,000 rows | 20.7 | 80.7 | 194.6 | 93.1 | 48.8 | 37.9 | 28.7 |
| append 1,000 rows to 1,000 | 2.0 | 13.9 | 7.1 | 10.5 | 4.0 | 3.2 | 2.6 |
| clear 1,000 rows | 1.7 | 3.4 | 3.5 | 2.5 | 2.7 | 2.7 | 2.3 |
| **geometric mean vs vanilla** | **1.00** | **8.44** | **7.53** | **7.62** | **2.55** | **2.34** | **1.58** |

### Client updates: total, first interaction after load (median ms, 10 samples)

| operation | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| create 1,000 rows | 14.1 | 22.5 | 25.3 | 23.5 | 19.0 | 17.8 | 16.7 |
| replace all 1,000 rows | 15.9 | 22.8 | 24.3 | 28.0 | 20.2 | 19.3 | 17.3 |
| partial update (every 10th of 1,000) | 4.1 | 10.7 | 8.5 | 9.1 | 5.1 | 4.8 | 5.9 |
| select row | 0.3 | 7.8 | 4.9 | 5.4 | 0.9 | 1.3 | 0.5 |
| swap rows | 1.2 | 23.1 | 19.3 | 7.3 | 2.2 | 1.9 | 1.8 |
| remove row | 1.3 | 8.6 | 6.5 | 6.9 | 4.2 | 2.2 | 1.7 |
| create 10,000 rows | 144.8 | 214.2 | 320.7 | 227.0 | 179.0 | 166.5 | 158.0 |
| append 1,000 rows to 1,000 | 17.7 | 31.3 | 25.3 | 29.5 | 20.4 | 20.6 | 18.6 |
| clear 1,000 rows | 1.9 | 3.8 | 5.1 | 3.3 | 3.7 | 3.6 | 2.7 |
| **geometric mean vs vanilla** | **1.00** | **3.59** | **3.40** | **2.95** | **1.67** | **1.54** | **1.27** |

### Memory (JS heap after GC, MB)

| | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| ready (empty table) | 1.84 | 2.20 | 2.30 | 1.94 | 2.08 | 1.94 | 1.87 |
| 1,000 rows | 2.08 | 2.81 | 4.12 | 4.08 | 3.77 | 3.37 | 3.10 |

### templrx: 1,000 child components (median ms, 10 samples)

| operation | script | total |
| --- | ---: | ---: |
| toggle 1 of 1,000 child components | 0.7 | 0.8 |
| update the parent of 1,000 child components | 5.8 | 5.9 |

### Bundle size (KB)

| app | Counter raw | Counter gzip | Counter brotli | Bench raw | Bench gzip | Bench brotli |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| vanilla | 0.2 | 0.2 | 0.1 | 2.2 | 1.1 | 0.9 |
| templrx | 113.6 | 32.5 | 28.7 | 122.0 | 34.6 | 30.4 |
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
| Go html/template | 13.9 | 1412.5 | 159,815 |
| Go templ | 1.9 | 207.2 | 159,815 |
| Go templ + templrx | 3.9 | 365.7 | 199,826 |
| Node react | 13.4 | 1317.6 | 159,815 |
| Node preact | 11.6 | 1130.2 | 159,815 |
| Node vue | 4.4 | 118.0 | 159,831 |
| Node svelte | 1.5 | 131.7 | 159,847 |
| Node solid | 2.9 | 166.2 | 176,708 |

## Runtime improvements

The first run of this benchmark showed where templrx lost time. These changes followed. Numbers
are templrx "total", first interaction after load (the only mode measured before), median of 10:

| | first run | round 1 | round 2 |
| --- | ---: | ---: | ---: |
| replace all 1,000 rows | 325.8 ms | 22.9 ms | 22.8 ms |
| select row | 36.5 ms | 20.1 ms | 7.8 ms |
| partial update | 40.6 ms | 24.0 ms | 10.7 ms |
| swap rows | 53.3 ms | 35.8 ms | 23.1 ms |
| remove row | 38.8 ms | 21.8 ms | 8.6 ms |
| append 1,000 rows | 59.2 ms | 43.8 ms | 31.3 ms |
| toggle 1 of 1,000 child components | – | 0.7 ms | 0.8 ms |
| update the parent of 1,000 child components | – | 8.8 ms | 5.9 ms |
| **geometric mean vs vanilla** | **9.54** | **5.39** | **3.59** |
| SSR, 1,000 rows | 977 µs, 243,826 B¹ | 371 µs, 199,826 B | 366 µs, 199,826 B |
| bundle, Counter (brotli) | 25.8 KB | 26.2 KB | 28.7 KB |

¹ With the same markup as the other renderers (the very first run of this benchmark rendered an
  extra `class` attribute in the templrx SSR table).

Round 1:

1. **Morph with idiomorph directly** (`069d144`). Turbo's `morphChildren` dispatched
   `turbo:before-morph-*` events for every node it visited, which was about half of a small
   update. Turbo still morphs pages, frames and slots with its events.
2. **Drop elements whose id is gone before morphing** (`ae7798c`). idiomorph never reuses them,
   but it scanned past each of them for every new node, so replacing all rows was O(n²).
3. **Re-render only the component whose state changed** (`8a69806`), instead of its whole root.
4. **Lighter SSR** (`c83aa1a`). Props go in a single-quoted attribute and need no HTML escaping;
   the encoder no longer goes through `fmt` and `encoding/json`; the server no longer writes empty
   `data-rx-on-*` attributes.

Round 2:

5. **Skip subtrees that render the same** (`a5c8430`). `isEqualNode` (native) is checked before
   idiomorph walks a subtree. For this, handler attributes no longer carry an index
   (`data-rx-on-click=""`); a handler is found by the order of the elements its component rendered,
   so removing a row does not change the rows after it.
6. **`templrx.Keyed` and skipping unchanged children** (`18e2874`). A child keeps its state by key
   instead of position. A child whose props (basic values or structs of them) did not change is
   not rendered again with its parent; morph keeps its DOM.
7. **Patch values in place** (`ec8042c`). templ writes the literal HTML of a template through
   `templruntime.WriteString`, so the runtime can tell it apart from dynamic output. When a
   render has the same literal HTML as the last one, only the dynamic parts can differ: the changed
   text and attribute values are written into the DOM directly, without parsing and morphing.
   Which DOM node a dynamic part belongs to is found by reading the last render's HTML once, and
   checked against the DOM before writing. Anything else (structure changes, raw HTML, ids, form
   controls, unknown character references, a DOM that does not match) is morphed.

## Where the remaining gap is

- **Structural changes in a large component** (remove, swap, append): the component renders all
  of its rows to a string, which is parsed and morphed. Equal rows are skipped natively, but
  parsing and walking 1,000 rows remains. Lists of child components with `templrx.Keyed` limit
  the render to the rows that changed.
- **First patch after a structural change**: the map from dynamic parts to DOM nodes is built on
  the first patch (about 2.5 ms for 1,000 rows); later patches reuse it. This is why select row is
  7.8 ms on the first interaction and 2.9 ms after warm-up.
- **Fine-grained updates** (select row 0.3 ms in Solid): templrx still runs the component's whole
  render function and compares its output. Getting there would need the compiler to emit DOM
  updates per value instead of HTML.
- **Bundle:** Turbo is most of it and is needed for navigation, forms and server updates.

## Method

### Client updates (`scripts/client.mjs`)

- Same app in every framework: buttons `#run`, `#runlots`, `#add`, `#update`, `#clear`, `#swaprows`
  and a `#tbody` of rows `id | label | x`. Rows are keyed by id (`key` / `(row.id)` / `<For>`; in
  templrx `<tr id="r{id}">`, which idiomorph matches on). Labels are derived from the id (no
  random numbers: `math/rand` does not run in templrx's browser subset), identically in Go
  (`apps/templrx/view/data.go`) and JS (`apps/shared/data.js`).
- Idiomatic, not tuned code: React uses `memo` rows, Vue `shallowRef` + `v-memo`, Svelte
  `$state.raw`, Solid `createSelector`. templrx keeps the rows in `templrx.State`.
- Each sample opens a fresh page in headless Chrome, runs the setup (e.g. create 1,000 rows),
  repeats the operation 5 times (3 for partial update; none for 10,000 rows) as warm-up, as
  js-framework-benchmark does, and then times one click inside the page. `WARMUP=0`
  (`results/client-cold.json`) times the first interaction after load instead:
  - **script**: from `click()` until the DOM shows the result (checked by a `MutationObserver`).
    This includes the framework's scheduling delay (templrx renders in a `setTimeout(0)` after the
    event).
  - **total**: script plus style and layout of the new DOM, forced with a synchronous layout. Paint
    is left out: waiting for the next frame in headless Chrome added more vsync noise than most
    operations take.
- 10 samples per operation, the median is reported. No CPU throttling.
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
npm run bench                    # build, size, ssr, client (warm and cold), child (~30 min)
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
