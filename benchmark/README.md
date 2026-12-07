# templrx benchmark

templrx (PoC) compared with major UI frameworks on the same tasks:

- **Client updates**: a keyed table of rows, modelled on
  [js-framework-benchmark](https://github.com/krausest/js-framework-benchmark) (create, replace,
  partial update, select, swap, remove, append, clear).
- **Memory**: JS heap after GC, empty and with 1,000 rows.
- **Bundle size**: JS shipped for a one-button Counter and for the table app.
- **SSR**: rendering the same table on the server, Go and Node.
- **Request to render**: a list kept by a Go server, served as templrx (HTML, no JSON), as JSON to
  a Svelte SPA, and as JSON to SvelteKit SSR; page load and form submissions with the network and
  the CPU throttled.

Compared: hand-written DOM (`vanilla`, the lower bound), templrx, React 19, Preact 11, Vue 3.5,
Svelte 5, Solid 1.9. htmx and Alpine.js appear in the size table as SSR-first references; they
have no client-side component model to run the table on.

> [!NOTE]
> Numbers from one machine (see [Environment](#environment)). Compare frameworks against each
> other and against `vanilla`, not across machines. templrx is a proof of concept; the
> point is to see where its design (render Go to an HTML string, morph it into the DOM) stands.

## Summary

- **Client updates: templrx is on par with React.** Geometric mean of "total" vs vanilla, after
  warm-up runs: templrx 2.34, React 2.69, Preact 2.49, Vue 1.38, Svelte 1.39, Solid 1.20. On the
  first interaction after load it is 3.05 (React 3.47). The first run of this benchmark had 9.54.
  - Values that change without changing the structure are patched in place: select row 3.0 ms
    (React 3.3), partial update 5.8 ms (React 7.4).
  - Structural changes replace only the changed range: remove row 3.9 ms (React 4.1), swap rows
    9.3 ms (React 16.4), append 22.8 ms (React 20.4).
  - Creating rows is on par with the others; 10,000 rows (192.1 ms) is faster than React (321.4).
  - The first update after a structural change reads the last render up to where it changed
    (about 3 ms for all of 1,000 rows): select row 4.9 ms on the first interaction (row 2), partial
    update 12.1 ms (changes down to row 991).
  - A child component's own state change re-renders only that child (0.8 ms with 1,000 siblings).
- **Hydration**: 4.3 ms of script on top of loading the same page without components, for a
  table of 1,000 rows the server rendered. When the browser's first render matches the server's
  HTML, nothing is parsed or morphed.
- **Memory: the lowest after vanilla.** 2.79 MB with 1,000 rows (Solid 3.10, React 4.12).
- **Bundle: ~30 KB brotli for a Counter.** Half of React (57 KB), more than Vue (22 KB), 6–8× Preact
  or Solid. Most of it is Turbo, which templrx needs for navigation, forms and server updates.
- **SSR: 2.2× plain templ, +38 % HTML** for 1,000 rows: the props for hydration and the handler
  attributes, which the server writes so that hydration finds its markup unchanged. Faster than
  `html/template`, React and Preact SSR; about 3.5× slower than Vue and Svelte.

- **Request to render: rendering in Go without JSON shows the page and makes it interactive
  first.** At RTT 150 ms and 1.6 Mbps with 1,000 rows: rows shown at 198 ms (SvelteKit SSR 206,
  Svelte SPA 617), interactive at 523 ms (SPA 617, SvelteKit 772).
  - A form answered with HTML takes one round trip (add a row 179 ms), like the SPA's JSON request
    (163). SvelteKit's actions take two (400): `use:enhance` reloads the page data after the action.
  - Without the network in the way, the SPA updates fastest (add a row 3 ms, templrx 18): applying
    the HTML of a Turbo Stream costs 10–30 ms more than patching from JSON.

## Results

### Client updates: total (script + style/layout), 5 warm-up runs (median ms, 10 samples)

| operation | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| create 1,000 rows | 14.0 | 18.7 | 17.6 | 19.9 | 16.2 | 15.8 | 16.7 |
| replace all 1,000 rows | 13.7 | 20.7 | 19.8 | 24.8 | 18.7 | 15.9 | 16.1 |
| partial update (every 10th of 1,000) | 4.7 | 5.8 | 7.4 | 8.2 | 5.4 | 5.0 | 6.2 |
| select row | 0.3 | 3.0 | 3.3 | 4.4 | 0.5 | 0.8 | 0.3 |
| swap rows | 1.4 | 9.3 | 16.4 | 5.3 | 1.7 | 2.0 | 1.7 |
| remove row | 1.3 | 3.9 | 4.1 | 5.3 | 2.0 | 1.8 | 1.5 |
| create 10,000 rows | 145.1 | 192.1 | 321.4 | 227.0 | 195.8 | 165.6 | 160.7 |
| append 1,000 rows to 1,000 | 17.5 | 22.8 | 20.4 | 22.8 | 22.0 | 18.3 | 17.5 |
| clear 1,000 rows | 1.8 | 3.7 | 3.7 | 2.7 | 2.7 | 3.3 | 2.3 |
| **geometric mean vs vanilla** | **1.00** | **2.34** | **2.69** | **2.49** | **1.38** | **1.39** | **1.20** |

### Client updates: script only, 5 warm-up runs (median ms, 10 samples)

| operation | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| create 1,000 rows | 1.9 | 6.5 | 5.9 | 8.2 | 3.9 | 3.2 | 2.5 |
| replace all 1,000 rows | 3.3 | 9.7 | 8.7 | 13.4 | 6.1 | 5.2 | 4.3 |
| partial update (every 10th of 1,000) | 0.3 | 2.2 | 3.2 | 4.0 | 1.0 | 0.8 | 1.2 |
| select row | 0.1 | 3.0 | 3.2 | 4.3 | 0.5 | 0.8 | 0.3 |
| swap rows | 0.1 | 8.3 | 8.1 | 4.1 | 0.6 | 0.7 | 0.4 |
| remove row | 0.2 | 2.9 | 3.0 | 4.2 | 0.9 | 0.7 | 0.4 |
| create 10,000 rows | 20.7 | 63.2 | 193.6 | 92.6 | 54.6 | 38.8 | 29.4 |
| append 1,000 rows to 1,000 | 2.0 | 9.1 | 7.2 | 10.2 | 7.4 | 3.3 | 2.7 |
| clear 1,000 rows | 1.8 | 3.6 | 3.5 | 2.6 | 2.7 | 3.2 | 2.2 |
| **geometric mean vs vanilla** | **1.00** | **7.48** | **8.45** | **8.71** | **3.08** | **2.68** | **1.94** |

### Client updates: total, first interaction after load (median ms, 10 samples)

| operation | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| create 1,000 rows | 15.4 | 22.8 | 25.1 | 26.8 | 19.4 | 18.2 | 16.8 |
| replace all 1,000 rows | 16.0 | 24.3 | 25.7 | 29.4 | 20.9 | 20.3 | 18.8 |
| partial update (every 10th of 1,000) | 4.2 | 12.1 | 8.8 | 9.5 | 5.5 | 5.0 | 6.0 |
| select row | 0.3 | 4.9 | 4.9 | 5.6 | 1.0 | 1.4 | 0.4 |
| swap rows | 1.3 | 13.0 | 19.6 | 7.4 | 2.4 | 2.0 | 1.8 |
| remove row | 1.3 | 5.3 | 6.6 | 6.8 | 4.5 | 2.1 | 2.0 |
| create 10,000 rows | 150.6 | 196.8 | 335.3 | 243.8 | 188.6 | 174.4 | 173.1 |
| append 1,000 rows to 1,000 | 18.2 | 29.9 | 29.6 | 30.7 | 21.3 | 20.9 | 21.1 |
| clear 1,000 rows | 1.8 | 4.4 | 5.4 | 3.5 | 3.9 | 3.7 | 2.8 |
| **geometric mean vs vanilla** | **1.00** | **3.05** | **3.47** | **3.03** | **1.76** | **1.57** | **1.30** |

### Memory (JS heap after GC, MB)

| | vanilla | templrx | react | preact | vue | svelte | solid |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| ready (empty table) | 1.84 | 2.14 | 2.30 | 1.94 | 2.08 | 1.94 | 1.87 |
| 1,000 rows | 2.08 | 2.79 | 4.12 | 4.08 | 3.77 | 3.37 | 3.10 |

### templrx: 1,000 child components (median ms, 10 samples)

| operation | script | total |
| --- | ---: | ---: |
| toggle 1 of 1,000 child components | 0.8 | 0.8 |
| update the parent of 1,000 child components | 5.8 | 6.0 |

### templrx: hydration of a server-rendered table (1,000 rows, median ms, 10 samples)

| page | script | layout | style |
| --- | ---: | ---: | ---: |
| templrx table (hydrates) | 6.6 | 12.3 | 4.3 |
| plain templ table (same bundle) | 2.3 | 12.3 | 4.4 |

### Bundle size (KB)

| app | Counter raw | Counter gzip | Counter brotli | Bench raw | Bench gzip | Bench brotli |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| vanilla | 0.2 | 0.2 | 0.1 | 2.2 | 1.1 | 0.9 |
| templrx | 116.9 | 33.7 | 29.7 | 125.3 | 35.7 | 31.5 |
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
| Go html/template | 14.1 | 1423.7 | 159,815 |
| Go templ | 1.9 | 209.9 | 159,815 |
| Go templ + templrx | 4.9 | 467.6 | 219,826 |
| Node react | 13.5 | 1324.2 | 159,815 |
| Node preact | 11.7 | 1134.3 | 159,815 |
| Node vue | 4.5 | 119.6 | 159,831 |
| Node svelte | 1.5 | 130.9 | 159,847 |
| Node solid | 2.9 | 166.8 | 176,708 |

### Request to render

The same list kept by a Go server: templrx (Go renders HTML, forms are answered with HTML
updates), a Svelte SPA on Go's JSON API, and SvelteKit SSR on Go's JSON API. Times from navigation
start (TTFB, FCP, rows shown, interactive) or from the click (add a row, update a row). FCP is "–"
where headless Chrome did not report it in every sample.

#### 100 rows (median ms, 10 samples)

| network | CPU | app | TTFB | FCP | rows shown | interactive | add a row | update a row |
| --- | ---: | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| no throttling | 1× | go + templrx | 2 | – | 9 | 21 | 12 | 15 |
| no throttling | 1× | go json + svelte spa | 2 | – | 30 | 30 | 2 | 2 |
| no throttling | 1× | sveltekit ssr + go json | 4 | – | 9 | 47 | 9 | 6 |
| no throttling | 4× | go + templrx | 2 | 64 | 23 | 66 | 28 | 10 |
| no throttling | 4× | go json + svelte spa | 2 | – | 89 | 89 | 7 | 5 |
| no throttling | 4× | sveltekit ssr + go json | 4 | 82 | 28 | 124 | 21 | 13 |
| RTT 50 ms, 10 Mbps | 1× | go + templrx | 51 | 82 | 60 | 150 | 67 | 64 |
| RTT 50 ms, 10 Mbps | 1× | go json + svelte spa | 51 | 156 | 192 | 192 | 55 | 56 |
| RTT 50 ms, 10 Mbps | 1× | sveltekit ssr + go json | 51 | 92 | 62 | 240 | 117 | 119 |
| RTT 50 ms, 10 Mbps | 4× | go + templrx | 51 | 112 | 72 | 162 | 76 | 61 |
| RTT 50 ms, 10 Mbps | 4× | go json + svelte spa | 51 | 174 | 208 | 208 | 59 | 57 |
| RTT 50 ms, 10 Mbps | 4× | sveltekit ssr + go json | 51 | 124 | 74 | 264 | 125 | 115 |
| RTT 150 ms, 1.6 Mbps | 1× | go + templrx | 151 | 200 | 172 | 520 | 174 | 178 |
| RTT 150 ms, 1.6 Mbps | 1× | go json + svelte spa | 151 | 440 | 582 | 582 | 162 | 163 |
| RTT 150 ms, 1.6 Mbps | 1× | sveltekit ssr + go json | 151 | 196 | 167 | 758 | 337 | 330 |
| RTT 150 ms, 1.6 Mbps | 4× | go + templrx | 151 | 216 | 177 | 518 | 188 | 176 |
| RTT 150 ms, 1.6 Mbps | 4× | go json + svelte spa | 151 | 452 | 580 | 580 | 162 | 163 |
| RTT 150 ms, 1.6 Mbps | 4× | sveltekit ssr + go json | 151 | 226 | 180 | 757 | 334 | 322 |

#### 1,000 rows (median ms, 10 samples)

| network | CPU | app | TTFB | FCP | rows shown | interactive | add a row | update a row |
| --- | ---: | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| no throttling | 1× | go + templrx | 3 | – | 11 | 34 | 18 | 13 |
| no throttling | 1× | go json + svelte spa | 2 | – | 33 | 33 | 3 | 2 |
| no throttling | 1× | sveltekit ssr + go json | 6 | – | 14 | 57 | 12 | 9 |
| no throttling | 4× | go + templrx | 3 | 112 | 36 | 121 | 25 | 22 |
| no throttling | 4× | go json + svelte spa | 2 | 78 | 103 | 103 | 7 | 6 |
| no throttling | 4× | sveltekit ssr + go json | 6 | 136 | 43 | 199 | 29 | 18 |
| RTT 50 ms, 10 Mbps | 1× | go + templrx | 51 | 96 | 64 | 151 | 73 | 62 |
| RTT 50 ms, 10 Mbps | 1× | go json + svelte spa | 51 | 148 | 199 | 199 | 56 | 58 |
| RTT 50 ms, 10 Mbps | 1× | sveltekit ssr + go json | 51 | 98 | 65 | 247 | 128 | 127 |
| RTT 50 ms, 10 Mbps | 4× | go + templrx | 51 | 156 | 84 | 173 | 88 | 72 |
| RTT 50 ms, 10 Mbps | 4× | go json + svelte spa | 51 | 176 | 226 | 226 | 60 | 60 |
| RTT 50 ms, 10 Mbps | 4× | sveltekit ssr + go json | 51 | 172 | 87 | 301 | 138 | 130 |
| RTT 150 ms, 1.6 Mbps | 1× | go + templrx | 151 | 196 | 198 | 523 | 179 | 175 |
| RTT 150 ms, 1.6 Mbps | 1× | go json + svelte spa | 151 | 440 | 617 | 617 | 163 | 166 |
| RTT 150 ms, 1.6 Mbps | 1× | sveltekit ssr + go json | 151 | 198 | 206 | 772 | 400 | 388 |
| RTT 150 ms, 1.6 Mbps | 4× | go + templrx | 151 | 216 | 216 | 525 | 183 | 171 |
| RTT 150 ms, 1.6 Mbps | 4× | go json + svelte spa | 151 | 448 | 622 | 622 | 163 | 159 |
| RTT 150 ms, 1.6 Mbps | 4× | sveltekit ssr + go json | 151 | 240 | 235 | 779 | 403 | 386 |

## Runtime improvements

The first run of this benchmark showed where templrx lost time. These changes followed. Numbers
are templrx "total", first interaction after load (the only mode measured from the start), median
of 10:

| | first run | round 1 | round 2 | round 3 | round 4 |
| --- | ---: | ---: | ---: | ---: | ---: |
| replace all 1,000 rows | 325.8 ms | 22.9 ms | 22.8 ms | 24.1 ms | 24.3 ms |
| select row | 36.5 ms | 20.1 ms | 7.8 ms | 8.9 ms | 4.9 ms |
| partial update | 40.6 ms | 24.0 ms | 10.7 ms | 12.5 ms | 12.1 ms |
| swap rows | 53.3 ms | 35.8 ms | 23.1 ms | 13.5 ms | 13.0 ms |
| remove row | 38.8 ms | 21.8 ms | 8.6 ms | 9.1 ms | 5.3 ms |
| append 1,000 rows | 59.2 ms | 43.8 ms | 31.3 ms | 30.5 ms | 29.9 ms |
| create 10,000 rows | 216.6 ms | 216.6 ms | 214.2 ms | 196.4 ms | 196.8 ms |
| toggle 1 of 1,000 child components | – | 0.7 ms | 0.8 ms | 0.8 ms | 0.8 ms³ |
| update the parent of 1,000 child components | – | 8.8 ms | 5.9 ms | 6.0 ms | 6.0 ms³ |
| **geometric mean vs vanilla** | **9.54** | **5.39** | **3.59** | **3.62** | **3.05** |
| after warm-up runs (geometric mean) | – | – | 2.83 | 2.61 | 2.34 |
| hydration, script over plain templ | – | – | 16.6 ms² | 4.3 ms | 4.3 ms³ |
| SSR, 1,000 rows | 977 µs, 243,826 B¹ | 371 µs, 199,826 B | 366 µs, 199,826 B | 468 µs, 219,826 B | (same) |
| bundle, Counter (brotli) | 25.8 KB | 26.2 KB | 28.7 KB | 29.7 KB | (same) |

¹ With the same markup as the other renderers (the very first run of this benchmark rendered an
  extra `class` attribute in the templrx SSR table).
² Measured at the start of round 3, before its changes.
³ Not measured again in round 4, which only changed how far the last render is read.

Round 3 traded some of the first interaction for the warm case and structural changes: reading
the last render costs a few ms once, and every later update of the same structure is cheaper.

Round 4 (`dfba830`): the last render is read only as far as an update needs (up to the last
changed value, or up to the end of the changed range), instead of all of it. Its cost now depends
on where the change is.

Round 1:

1. **Morph with idiomorph directly** (`069d144`). Turbo's `morphChildren` dispatched
   `turbo:before-morph-*` events for every node it visited, which was about half of a small
   update. Turbo still morphs pages, frames and slots with its events.
2. **Drop elements whose id is gone before morphing** (`ae7798c`). idiomorph never reuses them,
   but it scanned past each of them for every new node, so replacing all rows was O(n²).
3. **Re-render only the component whose state changed** (`8a69806`), instead of its whole root.
4. **Lighter SSR** (`c83aa1a`). Props go in a single-quoted attribute and need no HTML escaping;
   the encoder no longer goes through `fmt` and `encoding/json`.

Round 2:

5. **Skip subtrees that render the same** (`a5c8430`). `isEqualNode` (native) is checked before
   idiomorph walks a subtree. Handler attributes carry no index (`data-rx-on-click=""`); a handler
   is found by the order of the elements its component rendered.
6. **`templrx.Keyed` and skipping unchanged children** (`18e2874`). A child keeps its state by key
   instead of position. A child whose props (basic values or structs of them) did not change is
   not rendered again with its parent.
7. **Patch values in place** (`ec8042c`). templ writes the literal HTML of a template through
   `templruntime.WriteString`, so the runtime can tell it apart from dynamic output. When a
   render has the same literal HTML as the last one, the changed text and attribute values are
   written into the DOM directly, without parsing and morphing.

Round 3:

8. **End-to-end tests** (`92a6dad`, [`../e2e`](../e2e)): nesting, keys, skipped children, patching
   edge cases, list changes, and the example app, in headless Chrome.
9. **Hydration without morphing** (`37d8aab`). The server writes the same handler attributes as
   the browser, so the browser's first render usually matches the server's HTML; then nothing is
   parsed or morphed. This costs the server the handler attributes (+20 KB for 1,000 rows,
   +100 µs).
10. **Structural changes in place** (`6da98d1`). When the structure changed, the parts both
    renders start and end with are skipped. Only the children of the innermost element holding the
    rest are compared with the new HTML of that range: equal nodes are kept, nodes with the same id
    (or, without ids, the same tag in order) are updated in place, and the rest are inserted or
    removed with the fewest moves (longest increasing subsequence). Renders that shrink a lot, or
    change most values, are still morphed.

## Where the remaining gap is

- **Per-value updates** (select row 0.3 ms in Solid): templrx runs the whole render function of
  the component and compares its output. Getting there would need the compiler to emit DOM
  updates per value instead of HTML.
- **Rendering the whole component to a string** on every state change, and comparing it with the
  last render. This is now most of an update; keeping state in small components (see the
  `components` topic of `templrx docs`) is the way to keep it small.
- **Reading the last render after a structural change**: up to where the change is, about 3 ms for
  all of 1,000 rows, once per structure.
- **Bundle:** Turbo is most of it and is needed for navigation, forms and server updates.
- **Applying a server update** takes 10–30 ms more than the SPA's update from JSON (without
  network throttling). Not profiled; likely mostly Turbo, which waits for the next animation frame
  before it applies a stream (`StreamElement.render` in `internal/generator/bundler/vendor/turbo.js`).
  Kept on purpose, to stay on Turbo and the Hotwire ecosystem: on a real network the round trip
  is much larger.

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

### Hydration (`scripts/hydrate.mjs`)

- A page with the templrx table of 1,000 rows rendered by the server, loaded until the component
  has hydrated; the baseline is the same table as plain templ on a page that loads the same bundle.
- CDP `Performance.getMetrics` (script, layout, style), median of 10.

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

### Request to render (`scripts/roundtrip.mjs`)

- One Go server (`apps/templrx-roundtrip`) keeps the rows in memory and serves:
  - **go + templrx**: the page rendered by Go; the forms are answered with `templrx.Respond`
    (`Append` of the new row and `Rerender` of the count, or `Replace` of the updated row).
  - **go json + svelte spa** (`apps/svelte/spa`): the built files and a JSON API; Svelte fetches
    the rows after mount, and the forms post with `fetch` and apply the returned row.
  - **sveltekit ssr + go json** (`apps/sveltekit`, SvelteKit 3 with adapter-node): `load` fetches
    the rows from Go; the forms are actions that call Go, with `use:enhance` (default behaviour:
    the page data is loaded again after the action).
- Every app is behind the same proxy that gzips text responses (level 6), as a reverse proxy
  would in production. SvelteKit calls Go directly, like two servers in one data centre.
- Each sample resets the rows on the server, opens a fresh browser context (empty cache) with the
  network (CDP `Network.emulateNetworkConditions`) and the CPU (`Emulation.setCPUThrottlingRate`)
  throttled, loads the page, then adds a row and updates row 1.
  - **rows shown**: the last row is in the DOM (`MutationObserver`).
  - **interactive**: rows shown and the app hydrated (templrx: its custom element is defined;
    Svelte: `onMount`).
  - **add a row / update a row**: from `click()` until the DOM shows the new row and count, or the
    new label.
- RTT 150 ms, 1.6 Mbps down, 750 kbps up is Lighthouse's mobile throttling.
- 10 samples per condition, the median is reported.

## Run

Requirements: Go 1.26+, Node 22+, Google Chrome (or set `CHROME` to a Chrome/Chromium binary).

```sh
cd benchmark
npm install --legacy-peer-deps   # @vitejs/plugin-react and @preact/preset-vite disagree on @babel/core
npm run bench                    # build, size, ssr, client (warm and cold), child, hydrate, roundtrip (~70 min)
node scripts/report.mjs          # Markdown tables from results/*.json
```

`SAMPLES=3 ONLY=templrx,react npm run bench:client` runs a quick subset.
`SAMPLES=3 ROWS=100 ONLY="go + templrx" npm run bench:roundtrip` does the same for the round trips
(it uses the ports 8110–8113).

## Layout

```
benchmark/
├── apps/
│   ├── shared/data.js         labels by id, shared by the JS apps
│   ├── templrx/               Go module: table app (view/bench.templ), child components
│   │                          (view/rows.templ), SSR benchmarks, server
│   ├── templrx-counter/       Go module with only the Counter, for its bundle size
│   ├── templrx-roundtrip/     Go module: server of the round trips (templrx page, JSON API)
│   ├── svelte/spa/            Svelte SPA on the JSON API
│   ├── sveltekit/             SvelteKit SSR on the JSON API
│   └── <framework>/{bench,counter,ssr}/
├── scripts/
│   ├── build.mjs              Vite builds + templrx generate --minify
│   ├── client.mjs             client updates and memory (Playwright + Chrome)
│   ├── child.mjs              templrx: updates over 1,000 child components
│   ├── hydrate.mjs            templrx: hydration of a server-rendered table
│   ├── roundtrip.mjs          request to render: templrx, Svelte SPA, SvelteKit
│   ├── size.mjs               bundle sizes
│   ├── ssr.mjs, ssr-run.mjs   SSR
│   ├── profile-templrx.mjs    CPU profile of one templrx operation
│   └── report.mjs             Markdown tables
└── results/                   raw results (JSON)
```

## Environment

- Apple M1, 16 GB, macOS 15.5
- Go 1.27.1, Node v24.15.0, Chrome 158.0.8127.108 (headless, via playwright-core)
- React 19.3, Preact 11.2, Vue 3.5, Svelte 5.60, Solid 1.9 (vite-plugin-solid does not support Solid 2 yet), Vite 8.4; templ v0.3.1118
- templrx on the `poc` branch, at the commit that last updated `results/`
