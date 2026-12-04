// Builds every JS framework app with Vite (production, minified) into dist/<fw>/<page>,
// the templrx apps with `templrx generate --minify`, and the apps of the round-trip benchmark.
import { execFileSync } from "node:child_process";
import { resolve } from "node:path";
import { build } from "vite";
import react from "@vitejs/plugin-react";
import preact from "@preact/preset-vite";
import vue from "@vitejs/plugin-vue";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import solid from "vite-plugin-solid";

const root = resolve(import.meta.dirname, "..");

const plugins = {
	react: () => [react()],
	preact: () => [preact()],
	vue: () => [vue()],
	svelte: () => [svelte({ onwarn: (w, handler) => !w.code.startsWith("a11y") && handler(w) })],
	solid: () => [solid()],
	vanilla: () => [],
};

for (const [fw, makePlugins] of Object.entries(plugins)) {
	for (const page of ["bench", "counter"]) {
		await build({
			root: resolve(root, "apps", fw, page),
			base: "./",
			logLevel: "warn",
			plugins: makePlugins(),
			build: { outDir: resolve(root, "dist", fw, page), emptyOutDir: true, modulePreload: { polyfill: false } },
		});
		console.log(`built ${fw}/${page}`);
	}
}

await build({
	root: resolve(root, "apps", "svelte", "spa"),
	base: "./",
	logLevel: "warn",
	plugins: plugins.svelte(),
	build: { outDir: resolve(root, "dist", "svelte", "spa"), emptyOutDir: true, modulePreload: { polyfill: false } },
});
console.log("built svelte/spa");

// SvelteKit reads svelte.config.js from the working directory.
execFileSync("npx", ["vite", "build"], { cwd: resolve(root, "apps", "sveltekit"), stdio: "inherit" });
console.log("built sveltekit");

for (const app of ["templrx", "templrx-counter", "templrx-roundtrip"]) {
	const dir = resolve(root, "apps", app);
	execFileSync("go", ["tool", "templ", "generate"], { cwd: dir, stdio: "inherit" });
	execFileSync("go", ["tool", "templrx", "generate", "--minify", "-o", "dist"], { cwd: dir, stdio: "inherit" });
	console.log(`built ${app}`);
}
