---
description: Read when a component or a helper it calls fails to compile, or before writing Go that runs in the browser - supported types, statements, packages, and semantic differences.
---
# Go in the browser

Only code reached from components that run in the browser is compiled: the component functions,
the templ components and Go functions they call, methods on types of your module, and
package-level variables they read.

## Supported

- Types: numbers, string, bool, structs, slices, arrays, maps, pointers to structs, funcs,
  generics (type parameters are erased), `error`.
- Statements: assignment, `if`, `for`, `range` (slices, arrays, strings, maps, ints), `switch`,
  `return` (including named results), `defer`, labeled `break` / `continue`.
- Packages: `fmt` (Sprint, Sprintf, Sprintln, Errorf), `strconv`, `strings`, `slices`, `errors`,
  `math`, `unicode/utf8`, `context`, templ, templrx.

Using anything else is a compile error with its position, e.g.
`strings.Cut is not supported in browser components`.

Methods of `webapi` interfaces are not compiled: they become the browser's property reads, property
writes, and method calls. Type assertions to `webapi` interfaces check the browser object's type.

## Not supported yet

Goroutines and channels, type switches, type assertions other than to `webapi` interfaces,
`fallthrough`, `goto`, interfaces implemented by your own types, other packages.

## Differences from Go

- Values are plain JS values: numbers, strings, arrays (nil slice = null), `Map`, objects.
- `append` and slice expressions copy instead of sharing a backing array.
- Integers are JS numbers: no overflow wrapping, exact only up to 2^53.
- `len(s)` of a string is its UTF-8 byte length, but indexing and slicing a string use UTF-16
  units.
- Struct copies are shallow.
