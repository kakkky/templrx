// JS shipped to the browser per app: raw (minified), gzip -9, and brotli -11.
import { readFileSync, readdirSync, writeFileSync, mkdirSync, rmSync } from "node:fs";
import { resolve } from "node:path";
import { brotliCompressSync, constants, gzipSync } from "node:zlib";
import { build } from "vite";
import { root } from "./lib.mjs";

const kb = (n) => n / 1024;

function measure(files) {
	const buf = Buffer.concat(files.map((f) => readFileSync(f)));
	return {
		raw: kb(buf.length),
		gzip: kb(gzipSync(buf, { level: 9 }).length),
		brotli: kb(brotliCompressSync(buf, { params: { [constants.BROTLI_PARAM_QUALITY]: 11 } }).length),
	};
}

const jsIn = (dir) => readdirSync(dir).filter((f) => f.endsWith(".js")).map((f) => resolve(dir, f));

const results = { apps: {}, libraries: {}, templrxBreakdown: {} };

for (const page of ["counter", "bench"]) {
	results.apps[page] = {
		templrx: measure([resolve(root, "apps", page === "counter" ? "templrx-counter" : "templrx", "dist", "templrx.gen.js")]),
	};
	for (const fw of ["vanilla", "react", "preact", "vue", "svelte", "solid"]) {
		results.apps[page][fw] = measure(jsIn(resolve(root, "dist", fw, page, "assets")));
	}
}

// SSR-first libraries that ship no components of their own, for reference.
results.libraries["htmx 2"] = measure([resolve(root, "node_modules/htmx.org/dist/htmx.min.js")]);
results.libraries["Alpine.js 3"] = measure([resolve(root, "node_modules/alpinejs/dist/cdn.min.js")]);

// How much of the templrx bundle is the vendored Turbo (minified on its own).
const tmp = resolve(root, "dist", ".turbo");
await build({
	logLevel: "warn",
	configFile: false,
	build: {
		outDir: tmp,
		emptyOutDir: true,
		minify: true,
		lib: { entry: resolve(root, "../internal/generator/bundler/vendor/turbo.js"), formats: ["es"], fileName: "turbo" },
	},
});
results.templrxBreakdown["vendored Turbo (incl. idiomorph)"] = measure(jsIn(tmp));
results.templrxBreakdown["whole bundle (Counter)"] = results.apps.counter.templrx;
rmSync(tmp, { recursive: true });

for (const [group, rows] of Object.entries({ ...results.apps, libraries: results.libraries, templrx: results.templrxBreakdown })) {
	console.log(`\n${group}`);
	for (const [name, s] of Object.entries(rows)) {
		console.log(`  ${name.padEnd(34)} raw ${s.raw.toFixed(1).padStart(7)} KB  gzip ${s.gzip.toFixed(1).padStart(6)} KB  brotli ${s.brotli.toFixed(1).padStart(6)} KB`);
	}
}

mkdirSync(resolve(root, "results"), { recursive: true });
writeFileSync(resolve(root, "results", "size.json"), JSON.stringify(results, null, "\t") + "\n");
