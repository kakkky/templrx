// templrx only: main-thread time of loading a page whose table (1,000 rows) the server rendered,
// until the component has hydrated. The same table as plain templ, on a page that loads the same
// bundle, is the baseline; the difference is what hydration costs.
import { mkdirSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { launchChrome, median, root, startTemplrx } from "./lib.mjs";

const SAMPLES = Number(process.env.SAMPLES ?? 10);
const ROWS = Number(process.env.ROWS ?? 1000);

const pages = {
	"templrx table (hydrates)": { path: `/ssr/?rows=${ROWS}`, ready: "#r" + ROWS + " a.lbl[data-rx-on-click]" },
	"plain templ table (same bundle)": { path: `/ssr-plain/?rows=${ROWS}`, ready: "#r" + ROWS },
};

const server = await startTemplrx(8090);
const browser = await launchChrome();
const result = { samples: SAMPLES, rows: ROWS, pages: {} };
try {
	for (const [name, p] of Object.entries(pages)) {
		const m = { script: [], layout: [], style: [], task: [] };
		for (let i = 0; i < SAMPLES; i++) {
			const page = await browser.newPage();
			page.on("pageerror", (e) => console.error(e.message));
			const cdp = await page.context().newCDPSession(page);
			await cdp.send("Performance.enable");
			await page.goto(`http://localhost:8090${p.path}`);
			await page.waitForSelector(p.ready);
			await page.evaluate(() => new Promise((ok) => requestAnimationFrame(() => setTimeout(ok, 0))));
			const { metrics } = await cdp.send("Performance.getMetrics");
			const get = (k) => metrics.find((x) => x.name === k).value * 1000;
			m.script.push(get("ScriptDuration"));
			m.layout.push(get("LayoutDuration"));
			m.style.push(get("RecalcStyleDuration"));
			m.task.push(get("TaskDuration"));
			await page.close();
		}
		result.pages[name] = Object.fromEntries(Object.entries(m).map(([k, v]) => [k, median(v)]));
		const r = result.pages[name];
		console.log(`${name.padEnd(34)} script ${r.script.toFixed(1).padStart(6)} ms  layout ${r.layout.toFixed(1).padStart(5)} ms  style ${r.style.toFixed(1).padStart(5)} ms  task ${r.task.toFixed(1).padStart(6)} ms`);
	}
} finally {
	await browser.close();
	server.kill();
}
mkdirSync(resolve(root, "results"), { recursive: true });
writeFileSync(resolve(root, "results", process.env.OUT ?? "hydrate.json"), JSON.stringify(result, null, "\t") + "\n");
