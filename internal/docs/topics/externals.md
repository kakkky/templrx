---
description: Read when a component needs TypeScript or a JS library - external components (templrx.Impl), the generated props types, defineExternal and its lifecycle.
---
# External components

An external component is a templ component implemented in TypeScript.

## 1. Declare it in templ

```templ
templ ProgressRing(done int, total int) {
	{{ templrx.Impl("./progress_ring.ts") }}
}
```

`templrx.Impl` is a statement: it makes the enclosing templ component an external component. The
arguments are the props, passed by name. The path is relative to the .templ file.

The TypeScript implementation makes all the contents. Anything else in the templ component
(elements, children, `State`, `OnClick`, ...) is not rendered; the server writes only an empty
`<templrx-external-component>` element.

## 2. Generate

`templrx generate` writes the props type to `templrx.gen.d.ts` and, if the .ts file does not
exist yet, creates a starting point:

```ts
import { defineExternal } from "templrx";
import type { ProgressRing } from "templrx:types";

export default defineExternal<ProgressRing>((host, props, { onUpdate, onUnmount }) => {
	// TODO: implement ProgressRing. Make the contents of host.
});
```

Go is the source of truth: renaming a Go argument makes the old name a TS type error.
Type mapping: string → string, numbers → number, bool → boolean, `[]T` → `T[] | null`,
`map[K]V` → `Map<K, V> | null`, struct → object, `func(A) R` → `(a: A) => R`.

## 3. Implement it

- The setup function runs once when the external component appears (mount). `host` is its
  element; put the contents in it.
- `props` always holds the latest values.
- `onUpdate(prev => …)` runs when non-function props change.
- `onUnmount(() => …)` runs when it leaves the page.
- Calling a func prop (a Go closure) runs Go code and re-renders the templrx component that passed
  it.

## Roots and children

- As a child of a templrx component, an external component gets its props from the parent on the
  client side, so it can take funcs.
- As a root (outside any templrx component, or in a Slot), its props are sent from the server as
  JSON, so they cannot include funcs. `templrx generate` reports a func passed there.

To add behavior to elements rendered by Go, write a templrx component instead.

## npm packages

Install with npm / pnpm / bun into `node_modules`; esbuild resolves imports from there when
bundling. Projects without external components need no Node.
