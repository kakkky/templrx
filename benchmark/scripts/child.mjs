// templrx only, on 1,000 child components (apps/templrx/view/rows.templ), timed like client.mjs:
// - toggle: changes the state of one child.
// - parent: changes the state of the parent; the children's props stay the same.
import { mkdirSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { launchChrome, mean, median, root, startTemplrx, stddev, url } from "./lib.mjs";

const SAMPLES = Number(process.env.SAMPLES ?? 10);

const ops = {
	"toggle 1 of 1,000 child components": { click: "#r500 a.lbl", done: () => document.getElementById("r500").classList.contains("open") },
	"update the parent of 1,000 child components": { click: "#bump", done: () => document.getElementById("bump").textContent.includes("1 times") },
};

const server = await startTemplrx(8090);
const browser = await launchChrome();
const result = { samples: SAMPLES, ops: {} };
try {
	for (const [name, op] of Object.entries(ops)) {
		const scripts = [];
		const totals = [];
		for (let i = 0; i < SAMPLES; i++) {
			const page = await browser.newPage();
			page.on("pageerror", (e) => console.error(e.message));
			await page.goto(url("templrx", "rows"));
			// Hydrated once the handlers are rendered in the browser.
			await page.waitForSelector("#r500 a.lbl[data-rx-on-click]");
			const r = await page.evaluate(
				async ([sel, done]) => {
					const isDone = new Function(`return (${done})()`);
					await new Promise((ok) => requestAnimationFrame(() => setTimeout(ok, 0)));
					const t0 = performance.now();
					document.querySelector(sel).click();
					await new Promise((ok) => {
						const mo = new MutationObserver(() => {
							if (isDone()) {
								mo.disconnect();
								ok();
							}
						});
						mo.observe(document.body, { subtree: true, childList: true, attributes: true, characterData: true });
					});
					const script = performance.now() - t0;
					document.body.getBoundingClientRect();
					return { script, total: performance.now() - t0 };
				},
				[op.click, op.done.toString()],
			);
			scripts.push(r.script);
			totals.push(r.total);
			await page.close();
		}
		result.ops[name] = {
			script: { median: median(scripts), mean: mean(scripts), stddev: stddev(scripts) },
			total: { median: median(totals), mean: mean(totals), stddev: stddev(totals) },
		};
		console.log(`templrx ${name.padEnd(46)} script ${median(scripts).toFixed(1).padStart(6)} ms  total ${median(totals).toFixed(1).padStart(6)} ms`);
	}
} finally {
	await browser.close();
	server.kill();
}
mkdirSync(resolve(root, "results"), { recursive: true });
writeFileSync(resolve(root, "results", process.env.OUT ?? "child.json"), JSON.stringify(result, null, "\t") + "\n");
