// CPU profile of one templrx operation, aggregated by function (self time), to see where the time goes.
// Usage: node scripts/profile-templrx.mjs [select|replace|swap|remove|clear|parent]
import { launchChrome, startTemplrx, url } from "./lib.mjs";

const op = process.argv[2] ?? "select";
const clicks = { select: "#tbody > tr:nth-child(2) a.lbl", replace: "#run", swap: "#swaprows", remove: "#tbody > tr:nth-child(2) a.remove", clear: "#clear", parent: "#bump" };

const server = await startTemplrx(8090);
const browser = await launchChrome();
try {
	const page = await browser.newPage();
	if (op === "parent") {
		await page.goto(url("templrx", "rows"));
		await page.waitForSelector("#r500 a.lbl[data-rx-on-click]");
	} else {
		await page.goto(url("templrx", "bench"));
		await page.click("#run");
		await page.waitForFunction(() => document.querySelectorAll("#tbody > tr").length === 1000);
	}
	const cdp = await page.context().newCDPSession(page);
	await cdp.send("Profiler.enable");
	await cdp.send("Profiler.setSamplingInterval", { interval: 100 });
	await cdp.send("Profiler.start");
	await page.evaluate((sel) => document.querySelector(sel).click(), clicks[op]);
	await page.waitForTimeout(1000);
	const { profile } = await cdp.send("Profiler.stop");

	const self = new Map();
	const dt = new Map();
	profile.samples.forEach((id, i) => dt.set(id, (dt.get(id) ?? 0) + (profile.timeDeltas[i] ?? 0)));
	for (const n of profile.nodes) {
		const f = n.callFrame;
		if (["(idle)", "(program)", "(root)"].includes(f.functionName)) continue;
		const key = `${f.functionName || "(anonymous)"} ${f.url.split("/").pop()}:${f.lineNumber}`;
		self.set(key, (self.get(key) ?? 0) + (dt.get(n.id) ?? 0) / 1000);
	}
	const total = [...self.values()].reduce((a, b) => a + b, 0);
	console.log(`${op}: ${total.toFixed(1)} ms sampled`);
	for (const [k, ms] of [...self].sort((a, b) => b[1] - a[1]).slice(0, 15)) console.log(`${ms.toFixed(1).padStart(8)} ms  ${k}`);
} finally {
	await browser.close();
	server.kill();
}
