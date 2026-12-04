// Prints the Markdown tables of results/*.json (pasted into README.md).
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { frameworks, root } from "./lib.mjs";

const load = (f) => JSON.parse(readFileSync(resolve(root, "results", f), "utf8"));
const f1 = (x) => x.toFixed(1);

const client = load("client.json");
const cold = load("client-cold.json");
const tables = [
	[client, "total", `total, ${client.warmup} warm-up runs`],
	[client, "script", `script, ${client.warmup} warm-up runs`],
	[cold, "total", "total, first interaction after load"],
];
for (const [data, metric, title] of tables) {
	console.log(`\n#### ${title} (median ms, ${data.samples} samples)\n`);
	console.log(`| operation | ${frameworks.join(" | ")} |`);
	console.log(`| --- | ${frameworks.map(() => "---:").join(" | ")} |`);
	for (const [op, byFw] of Object.entries(data.ops)) {
		console.log(`| ${op} | ${frameworks.map((fw) => f1(byFw[fw][metric].median)).join(" | ")} |`);
	}
	// Geometric mean of the ratio to vanilla, like js-framework-benchmark's summary row.
	const gm = frameworks.map((fw) => {
		const ratios = Object.values(data.ops).map((byFw) => byFw[fw][metric].median / byFw.vanilla[metric].median);
		return Math.exp(ratios.reduce((a, r) => a + Math.log(r), 0) / ratios.length).toFixed(2);
	});
	console.log(`| **geometric mean vs vanilla** | ${gm.map((g) => `**${g}**`).join(" | ")} |`);
}
console.log(`\n#### memory (JS heap after GC, MB)\n`);
console.log(`| | ${frameworks.join(" | ")} |`);
console.log(`| --- | ${frameworks.map(() => "---:").join(" | ")} |`);
for (const k of ["ready", "rows1k"]) {
	console.log(`| ${k === "ready" ? "ready (empty table)" : "1,000 rows"} | ${frameworks.map((fw) => client.memory[fw][k].toFixed(2)).join(" | ")} |`);
}

const child = load("child.json");
console.log(`\n#### templrx: 1,000 child components (median ms, ${child.samples} samples)\n`);
console.log(`| operation | script | total |`);
console.log(`| --- | ---: | ---: |`);
for (const [op, r] of Object.entries(child.ops)) console.log(`| ${op} | ${f1(r.script.median)} | ${f1(r.total.median)} |`);

const hydrate = load("hydrate.json");
console.log(`\n#### templrx: hydration of a server-rendered table (${hydrate.rows.toLocaleString("en")} rows, median ms, ${hydrate.samples} samples)\n`);
console.log(`| page | script | layout | style |`);
console.log(`| --- | ---: | ---: | ---: |`);
for (const [name, r] of Object.entries(hydrate.pages)) console.log(`| ${name} | ${f1(r.script)} | ${f1(r.layout)} | ${f1(r.style)} |`);

const size = load("size.json");
console.log(`\n#### bundle size (KB)\n`);
console.log(`| app | Counter raw | Counter gzip | Counter brotli | Bench raw | Bench gzip | Bench brotli |`);
console.log(`| --- | ---: | ---: | ---: | ---: | ---: | ---: |`);
for (const fw of frameworks) {
	const c = size.apps.counter[fw];
	const b = size.apps.bench[fw];
	console.log(`| ${fw} | ${f1(c.raw)} | ${f1(c.gzip)} | ${f1(c.brotli)} | ${f1(b.raw)} | ${f1(b.gzip)} | ${f1(b.brotli)} |`);
}
for (const [name, s] of Object.entries(size.libraries)) {
	console.log(`| ${name} (library only) | ${f1(s.raw)} | ${f1(s.gzip)} | ${f1(s.brotli)} | | | |`);
}

const ssr = load("ssr.json");
console.log(`\n#### SSR (µs per render, single thread)\n`);
console.log(`| renderer | 10 rows | 1,000 rows | HTML bytes (1,000 rows) |`);
console.log(`| --- | ---: | ---: | ---: |`);
for (const [name, r] of Object.entries(ssr.results)) {
	console.log(`| ${name} | ${f1(r[10].usPerOp)} | ${f1(r[1000].usPerOp)} | ${r[1000].bytes.toLocaleString("en")} |`);
}

const rt = load("roundtrip.json");
for (const rows of [...new Set(rt.runs.map((r) => r.rows))]) {
	console.log(`\n#### request to render, ${rows.toLocaleString("en")} rows (median ms, ${rt.samples} samples)\n`);
	console.log(`| network | CPU | app | TTFB | FCP | rows shown | interactive | add a row | update a row |`);
	console.log(`| --- | ---: | --- | ---: | ---: | ---: | ---: | ---: | ---: |`);
	for (const r of rt.runs.filter((r) => r.rows === rows)) {
		const f = (x) => (x === null ? "–" : x.toFixed(0));
		console.log(`| ${r.network} | ${r.cpu}× | ${r.app} | ${f(r.ttfb)} | ${f(r.fcp)} | ${f(r.visible)} | ${f(r.ready)} | ${f(r.add)} | ${f(r.update)} |`);
	}
}
