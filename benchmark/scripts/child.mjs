// templrx only: toggles the state of one of 1,000 child components (apps/templrx/view/rows.templ)
// and times it like client.mjs. Shows the cost of a component-local update in a large root.
import { mkdirSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { launchChrome, mean, median, root, startTemplrx, stddev, url } from "./lib.mjs";

const SAMPLES = Number(process.env.SAMPLES ?? 10);
const server = await startTemplrx(8090);
const browser = await launchChrome();
const scripts = [];
const totals = [];
try {
	for (let i = 0; i < SAMPLES; i++) {
		const page = await browser.newPage();
		page.on("pageerror", (e) => console.error(e.message));
		await page.goto(url("templrx", "rows"));
		// Hydrated once the handlers carry their ids.
		await page.waitForSelector("#r500 a.lbl[data-rx-on-click]");
		const r = await page.evaluate(async () => {
			await new Promise((ok) => requestAnimationFrame(() => setTimeout(ok, 0)));
			const row = document.getElementById("r500");
			const t0 = performance.now();
			row.querySelector("a.lbl").click();
			await new Promise((ok) => {
				const mo = new MutationObserver(() => {
					if (document.getElementById("r500").classList.contains("open")) {
						mo.disconnect();
						ok();
					}
				});
				mo.observe(document.body, { subtree: true, childList: true, attributes: true });
			});
			const script = performance.now() - t0;
			document.body.getBoundingClientRect();
			return { script, total: performance.now() - t0 };
		});
		scripts.push(r.script);
		totals.push(r.total);
		await page.close();
	}
} finally {
	await browser.close();
	server.kill();
}
const result = {
	samples: SAMPLES,
	script: { median: median(scripts), mean: mean(scripts), stddev: stddev(scripts) },
	total: { median: median(totals), mean: mean(totals), stddev: stddev(totals) },
};
console.log(`templrx toggle 1 of 1,000 child components  script ${result.script.median.toFixed(1)} ms  total ${result.total.median.toFixed(1)} ms`);
mkdirSync(resolve(root, "results"), { recursive: true });
writeFileSync(resolve(root, "results", process.env.OUT ?? "child.json"), JSON.stringify(result, null, "\t") + "\n");
