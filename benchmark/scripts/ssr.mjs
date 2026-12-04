// Server-side rendering throughput of the same table (10 and 1,000 rows), single thread.
// Go (html/template, templ, templrx) runs as `go test -bench`; the JS frameworks are built with
// Vite in SSR mode and each runs in its own Node process.
import { execFileSync } from "node:child_process";
import { mkdirSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { build } from "vite";
import react from "@vitejs/plugin-react";
import preact from "@preact/preset-vite";
import vue from "@vitejs/plugin-vue";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import solid from "vite-plugin-solid";
import { root } from "./lib.mjs";

const js = {
	react: { entry: "entry.js", plugins: () => [react()] },
	preact: { entry: "entry.js", plugins: () => [preact()] },
	vue: { entry: "entry.js", plugins: () => [vue()] },
	svelte: { entry: "entry.js", plugins: () => [svelte({ onwarn: (w, handler) => !w.code.startsWith("a11y") && handler(w) })] },
	solid: { entry: "entry.jsx", plugins: () => [solid({ ssr: true })] },
};

const results = {};

const goOut = execFileSync("go", ["test", "-run", "^$", "-bench", "SSR", "-benchtime", "3s", "./view/"], {
	cwd: resolve(root, "apps", "templrx"),
	encoding: "utf8",
});
const goNames = { HTMLTemplate: "Go html/template", Templ: "Go templ", Templrx: "Go templ + templrx" };
for (const m of goOut.matchAll(/BenchmarkSSR(\w+)\/(\d+)-\d+\s+\d+\s+([\d.]+) ns\/op\s+([\d.]+) bytes\/page\s+(\d+) B\/op\s+(\d+) allocs\/op/g)) {
	const [, name, rows, ns, bytes, allocBytes, allocs] = m;
	(results[goNames[name]] ??= {})[rows] = { usPerOp: Number(ns) / 1000, bytes: Number(bytes), allocBytes: Number(allocBytes), allocs: Number(allocs) };
}

for (const [fw, { entry, plugins }] of Object.entries(js)) {
	const outDir = resolve(root, "dist", "ssr", fw);
	await build({
		root: resolve(root, "apps", fw, "ssr"),
		logLevel: "warn",
		configFile: false,
		plugins: plugins(),
		build: { ssr: resolve(root, "apps", fw, "ssr", entry), outDir, emptyOutDir: true, rollupOptions: { output: { entryFileNames: "entry.mjs" } } },
	});
	const out = execFileSync(process.execPath, [resolve(root, "scripts", "ssr-run.mjs"), resolve(outDir, "entry.mjs")], { encoding: "utf8" });
	results[`Node ${fw}`] = JSON.parse(out);
}

for (const [name, byRows] of Object.entries(results)) {
	for (const [rows, r] of Object.entries(byRows)) {
		console.log(`${name.padEnd(22)} ${rows.padStart(5)} rows ${r.usPerOp.toFixed(1).padStart(9)} µs/op  ${String(r.bytes).padStart(7)} bytes`);
	}
}

mkdirSync(resolve(root, "results"), { recursive: true });
writeFileSync(resolve(root, "results", "ssr.json"), JSON.stringify({ node: process.version, results }, null, "\t") + "\n");
