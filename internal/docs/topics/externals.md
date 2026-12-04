---
description: Read when a component needs TypeScript or a JS library - templrx.External, the generated props types, defineExternal and its lifecycle.
---
# Externals

An External is a component implemented in TypeScript.

## 1. Declare it in templ

```templ
templ ProgressRing(done int, total int) {
	@templrx.External("./progress_ring.ts")
}
```

The function arguments are the props. The path is relative to the .templ file.

## 2. Generate

`templrx generate` writes the props type to `templrx.gen.d.ts` and, if the .ts file does not
exist yet, creates a starting point:

```ts
import { defineExternal } from "templrx";
import type { ProgressRing } from "templrx:types";

export default defineExternal<ProgressRing>((host, props, { onUpdate, onUnmount }) => {
	// TODO: implement ProgressRing.
});
```

Go is the source of truth: renaming a Go argument makes the old name a TS type error.
Type mapping: string → string, numbers → number, bool → boolean, `[]T` → `T[] | null`,
`map[K]V` → `Map<K, V> | null`, struct → object, `func(A) R` → `(a: A) => R`.

## 3. Implement it

- The setup function runs once when the External appears (mount).
- `props` always holds the latest values.
- `onUpdate(prev => …)` runs when non-function props change.
- `onUnmount(() => …)` runs when it leaves the page.
- Calling a func prop (a Go closure) runs Go code and re-renders the component that passed it.

## Children

```templ
templ Tooltip(text string) {
	@templrx.External("./tooltip.ts") {
		{ children... }
	}
}
```

- Without children, the contents of `host` belong to TypeScript and are never morphed.
- With children, Go renders them inside `host` (`display: contents`); attach behavior to
  `host.firstElementChild` and do not rewrite them.

## npm packages

Install with npm / pnpm / bun into `node_modules`; esbuild resolves imports from there when
bundling. Projects without Externals need no Node.
