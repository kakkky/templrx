// Client-side update performance, modelled on js-framework-benchmark (keyed table of rows).
// Each sample loads the page, runs the setup steps, then times one click: from dispatching the
// click until the DOM shows the result ("script"), and until style and layout of the new DOM are
// done as well ("total", forced with a synchronous layout). Paint is not included: waiting for the
// next frame in headless Chrome adds vsync noise larger than most of the operations.
import { writeFileSync, mkdirSync } from "node:fs";
import { resolve } from "node:path";
import { frameworks, launchChrome, mean, median, root, startStatic, startTemplrx, stddev, url } from "./lib.mjs";

const SAMPLES = Number(process.env.SAMPLES ?? 10);
const WARMUP = Number(process.env.WARMUP ?? 5);
const only = process.env.ONLY?.split(",");

// In-page helpers, installed before each measurement.
const helpers = () => {
	const rows = () => document.querySelectorAll("#tbody > tr");
	const idAt = (i) => rows()[i]?.firstElementChild.textContent;
	const labelAt = (i) => rows()[i]?.querySelector("a.lbl").textContent;
	const waitFor = (pred) =>
		new Promise((ok) => {
			if (pred()) return ok();
			const mo = new MutationObserver(() => {
				if (pred()) {
					mo.disconnect();
					ok();
				}
			});
			mo.observe(document.body, { subtree: true, childList: true, attributes: true, characterData: true });
		});
	const click = (sel) => document.querySelector(sel).click();
	const frame = () => new Promise((ok) => requestAnimationFrame(() => setTimeout(ok, 0)));
	window.bench = {
		rows, idAt, labelAt, waitFor, click, frame,
		async step(sel, pred) {
			click(sel);
			await waitFor(pred);
			await frame();
		},
		async measure(sel, pred) {
			await frame();
			const t0 = performance.now();
			click(sel);
			await waitFor(pred);
			const script = performance.now() - t0;
			document.body.getBoundingClientRect();
			document.querySelector("#tbody").offsetHeight;
			return { script, total: performance.now() - t0 };
		},
	};
};

// Each operation runs its setup, repeats the operation warm times in the same page (like the
// warm-up runs of js-framework-benchmark, so that code paths are compiled and caches are built),
// then measures it once more. With WARMUP=0 it measures the first interaction after load.
const run1k = () => bench.step("#run", () => bench.rows().length === 1000);
const ops = {
	"create 1,000 rows": {
		run: async (warm) => {
			for (let i = 0; i < warm; i++) {
				await bench.step("#run", () => bench.rows().length === 1000);
				await bench.step("#clear", () => bench.rows().length === 0);
			}
			return bench.measure("#run", () => bench.rows().length === 1000);
		},
	},
	"replace all 1,000 rows": {
		run: async (warm) => {
			await bench.step("#run", () => bench.rows().length === 1000);
			for (let i = 0; i < warm; i++) {
				const first = Number(bench.idAt(0));
				await bench.step("#run", () => Number(bench.idAt(0)) === first + 1000);
			}
			const first = Number(bench.idAt(0));
			return bench.measure("#run", () => Number(bench.idAt(0)) === first + 1000);
		},
	},
	"partial update (every 10th of 1,000)": {
		run: async (warm) => {
			await bench.step("#run", () => bench.rows().length === 1000);
			for (let i = 0; i < Math.min(warm, 3); i++) {
				const before = bench.labelAt(990);
				await bench.step("#update", () => bench.labelAt(990) === before + " !!!");
			}
			const before = bench.labelAt(990);
			return bench.measure("#update", () => bench.labelAt(990) === before + " !!!");
		},
	},
	"select row": {
		run: async (warm) => {
			await bench.step("#run", () => bench.rows().length === 1000);
			for (let i = 0; i < warm; i++) {
				const n = 5 + i;
				await bench.step(`#tbody > tr:nth-child(${n}) a.lbl`, () => bench.rows()[n - 1].classList.contains("danger"));
			}
			return bench.measure("#tbody > tr:nth-child(2) a.lbl", () => bench.rows()[1].classList.contains("danger"));
		},
	},
	"swap rows": {
		run: async (warm) => {
			await bench.step("#run", () => bench.rows().length === 1000);
			for (let i = 0; i < warm; i++) {
				const b = bench.idAt(998);
				await bench.step("#swaprows", () => bench.idAt(1) === b);
			}
			const b = bench.idAt(998);
			return bench.measure("#swaprows", () => bench.idAt(1) === b);
		},
	},
	"remove row": {
		run: async (warm) => {
			await bench.step("#run", () => bench.rows().length === 1000);
			for (let i = 0; i < warm; i++) {
				const n = bench.rows().length;
				await bench.step("#tbody > tr:nth-child(3) a.remove", () => bench.rows().length === n - 1);
			}
			const n = bench.rows().length;
			const a = bench.idAt(1);
			return bench.measure("#tbody > tr:nth-child(2) a.remove", () => bench.rows().length === n - 1 && bench.idAt(1) !== a);
		},
	},
	"create 10,000 rows": {
		run: () => bench.measure("#runlots", () => bench.rows().length === 10000),
	},
	"append 1,000 rows to 1,000": {
		run: async (warm) => {
			for (let i = 0; i < warm; i++) {
				await bench.step("#run", () => bench.rows().length === 1000);
				await bench.step("#add", () => bench.rows().length === 2000);
				await bench.step("#clear", () => bench.rows().length === 0);
			}
			await bench.step("#run", () => bench.rows().length === 1000);
			return bench.measure("#add", () => bench.rows().length === 2000);
		},
	},
	"clear 1,000 rows": {
		run: async (warm) => {
			for (let i = 0; i < warm; i++) {
				await bench.step("#run", () => bench.rows().length === 1000);
				await bench.step("#clear", () => bench.rows().length === 0);
			}
			await bench.step("#run", () => bench.rows().length === 1000);
			return bench.measure("#clear", () => bench.rows().length === 0);
		},
	},
};

async function ready(page) {
	await page.waitForSelector("#run");
	// templrx: wait until the root has hydrated (handlers are bound when the component renders in the browser).
	await page.waitForFunction(() => !document.querySelector("templrx-component") || customElements.get("templrx-component"));
	await page.evaluate(helpers);
}

async function heap(page) {
	const cdp = await page.context().newCDPSession(page);
	await cdp.send("HeapProfiler.collectGarbage");
	const { usedSize } = await cdp.send("Runtime.getHeapUsage");
	await cdp.detach();
	return usedSize / 1024 / 1024;
}

const staticServer = await startStatic(8091);
const goServer = await startTemplrx(8090);
const browser = await launchChrome();
const results = { samples: SAMPLES, warmup: WARMUP, chrome: browser.version(), ops: {}, memory: {} };

try {
	for (const fw of frameworks.filter((f) => !only || only.includes(f))) {
		for (const [name, op] of Object.entries(ops)) {
			const scripts = [];
			const totals = [];
			for (let i = 0; i < SAMPLES; i++) {
				const context = await browser.newContext({ viewport: { width: 1280, height: 800 } });
				const page = await context.newPage();
				page.on("pageerror", (e) => console.error(`${fw}: ${e.message}`));
				await page.goto(url(fw, "bench"));
				await ready(page);
				const r = await page.evaluate(op.run, WARMUP);
				scripts.push(r.script);
				totals.push(r.total);
				await context.close();
			}
			(results.ops[name] ??= {})[fw] = {
				script: { median: median(scripts), mean: mean(scripts), stddev: stddev(scripts) },
				total: { median: median(totals), mean: mean(totals), stddev: stddev(totals) },
			};
			console.log(`${fw.padEnd(8)} ${name.padEnd(38)} script ${median(scripts).toFixed(1).padStart(8)} ms  total ${median(totals).toFixed(1).padStart(8)} ms`);
		}

		const ready_ = [];
		const loaded = [];
		for (let i = 0; i < 3; i++) {
			const context = await browser.newContext();
			const page = await context.newPage();
			await page.goto(url(fw, "bench"));
			await ready(page);
			ready_.push(await heap(page));
			await page.evaluate(run1k);
			loaded.push(await heap(page));
			await context.close();
		}
		results.memory[fw] = { ready: median(ready_), rows1k: median(loaded) };
		console.log(`${fw.padEnd(8)} memory ready ${median(ready_).toFixed(2)} MB, 1k rows ${median(loaded).toFixed(2)} MB`);
	}
} finally {
	await browser.close();
	staticServer.close();
	goServer.kill();
}

mkdirSync(resolve(root, "results"), { recursive: true });
const out = process.env.OUT ?? (only ? `client.${only.join("-")}.json` : "client.json");
writeFileSync(resolve(root, "results", out), JSON.stringify(results, null, "\t") + "\n");
