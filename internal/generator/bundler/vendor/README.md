# Vendored JavaScript

- `turbo.js`: `dist/turbo.es2017-esm.js` of [@hotwired/turbo](https://github.com/hotwired/turbo) 8.0.23 (MIT License, Copyright © 37signals LLC). The license header is kept in the bundle.

Local change: `Idiomorph` is added to the export list at the end of `turbo.js`, so that the runtime
can morph a component without Turbo's per-node `turbo:before-morph-*` events. Re-apply it when
updating Turbo.
