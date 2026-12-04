// Request to render: the same list served by a Go server three ways, measured in the browser
// with the network and the CPU throttled.
//
// - go + templrx: Go renders the page; forms are answered with HTML updates (Turbo Streams).
// - go json + svelte spa: Go serves the files and a JSON API; Svelte fetches and renders.
// - sveltekit ssr + go json: SvelteKit (Node) renders the page from Go's JSON API; forms go
//   through SvelteKit's actions, which call Go and then reload the page data (use:enhance).
//
// Every app sits behind the same gzip proxy, as it would behind a reverse proxy in production;
// SvelteKit calls Go directly, like two servers in the same data centre.
//
// Each sample opens a fresh browser context (empty cache), loads the page, then submits two
// forms: add a row, and update the label of row 1. Times are from navigation start (load) or
// from the click (forms) until the DOM shows the result.
import { execFileSync, spawn } from "node:child_process";
import { mkdirSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { resolve } from "node:path";
import { gzipSync } from "node:zlib";
import { launchChrome, median, root } from "./lib.mjs";

const SAMPLES = Number(process.env.SAMPLES ?? 10);
const SIZES = (process.env.ROWS ?? "100,1000").split(",").map(Number);
const only = process.env.ONLY?.split(",");

const GO = 8110;
const KIT = 8111;

const apps = {
	"go + templrx": { port: 8112, upstream: GO, path: "/templrx/" },
	"go json + svelte spa": { port: 8112, upstream: GO, path: "/spa/" },
	"sveltekit ssr + go json": { port: 8113, upstream: KIT, path: "/" },
};

// Throughput in bytes per second. The slow profile is Lighthouse's mobile throttling.
const networks = {
	"no throttling": null,
	"RTT 50 ms, 10 Mbps": { latency: 50, downloadThroughput: (10e6 / 8), uploadThroughput: (5e6 / 8) },
	"RTT 150 ms, 1.6 Mbps": { latency: 150, downloadThroughput: (1.6e6 / 8), uploadThroughput: (750e3 / 8) },
};
const cpus = [1, 4];

async function waitUp(url) {
	for (let i = 0; i < 100; i++) {
		try {
			await fetch(url);
			return;
		} catch {
			await new Promise((r) => setTimeout(r, 100));
		}
	}
	throw new Error(`${url} did not start`);
}

function startGo() {
	const dir = resolve(root, "apps", "templrx-roundtrip");
	execFileSync("go", ["build", "-o", "bin/server", "./cmd/server"], { cwd: dir, stdio: "inherit" });
	return spawn(resolve(dir, "bin/server"), {
		cwd: dir,
		env: { ...process.env, PORT: String(GO), SPA_DIST: resolve(root, "dist", "svelte", "spa") },
		stdio: "ignore",
	});
}

function startKit() {
	return spawn("node", [resolve(root, "apps", "sveltekit", "dist", "build", "index.js")], {
		env: { ...process.env, PORT: String(KIT), ORIGIN: `http://localhost:${apps["sveltekit ssr + go json"].port}`, GO_API: `http://localhost:${GO}` },
		stdio: "ignore",
	});
}

const compressible = /^(text\/|application\/(json|javascript))/;

// Forwards to upstream and gzips text responses (level 6, the default of nginx and most CDNs).
function startProxy(port, upstream) {
	const server = createServer(async (req, res) => {
		const chunks = [];
		for await (const c of req) chunks.push(c);
		const headers = { ...req.headers, host: `localhost:${upstream}` };
		delete headers["accept-encoding"];
		const r = await fetch(`http://localhost:${upstream}${req.url}`, {
			method: req.method,
			headers,
			body: chunks.length ? Buffer.concat(chunks) : undefined,
			redirect: "manual",
		});
		let body = Buffer.from(await r.arrayBuffer());
		const out = {};
		r.headers.forEach((v, k) => {
			if (!["content-length", "content-encoding", "transfer-encoding", "connection", "keep-alive"].includes(k)) out[k] = v;
		});
		if (compressible.test(r.headers.get("content-type") ?? "") && body.length > 0) {
			body = gzipSync(body, { level: 6 });
			out["content-encoding"] = "gzip";
		}
		out["content-length"] = body.length;
		res.writeHead(r.status, out).end(body);
	});
	return new Promise((ok) => server.listen(port, () => ok(server)));
}

// Records, from navigation start, when the last row is in the DOM and when the app has
// hydrated: templrx when its custom element is defined (definition hydrates the roots in the
// page synchronously), the Svelte apps when onMount sets data-hydrated.
const recorder = (lastId) => {
	window.__rt = {};
	const mark = (k) => (window.__rt[k] ??= performance.now());
	customElements.whenDefined("templrx-component").then(() => mark("hydrated"));
	new MutationObserver(() => {
		if (document.getElementById(lastId)) mark("visible");
		if (document.documentElement?.hasAttribute("data-hydrated")) mark("hydrated");
	}).observe(document, { subtree: true, childList: true, attributes: true });
};

const submit = async ({ sel, done }) => {
	const pred = new Function(`return (${done})`);
	const t0 = performance.now();
	document.querySelector(sel).click();
	await new Promise((ok, fail) => {
		if (pred()) return ok();
		setTimeout(() => fail(new Error(`${sel}: the page did not show the result`)), 30_000);
		const mo = new MutationObserver(() => {
			if (pred()) {
				mo.disconnect();
				ok();
			}
		});
		mo.observe(document.body, { subtree: true, childList: true, characterData: true });
	});
	return performance.now() - t0;
};

async function sample(browser, app, rows, network, cpu) {
	await fetch(`http://localhost:${GO}/reset?rows=${rows}`, { method: "POST" });
	const context = await browser.newContext({ viewport: { width: 1280, height: 800 } });
	const page = await context.newPage();
	page.on("pageerror", (e) => console.error(`${e.message}`));
	const cdp = await context.newCDPSession(page);
	if (network) {
		await cdp.send("Network.enable");
		await cdp.send("Network.emulateNetworkConditions", { offline: false, ...network });
	}
	await cdp.send("Emulation.setCPUThrottlingRate", { rate: cpu });
	await page.addInitScript(recorder, `r-${rows}`);
	await page.goto(`http://localhost:${app.port}${app.path}`);
	await page.waitForFunction(() => window.__rt.visible !== undefined && window.__rt.hydrated !== undefined, null, { timeout: 60_000 });
	const load = await page.evaluate(() => {
		const nav = performance.getEntriesByType("navigation")[0];
		const fcp = performance.getEntriesByName("first-contentful-paint")[0];
		return {
			ttfb: nav.responseStart,
			fcp: fcp?.startTime ?? null,
			visible: window.__rt.visible,
			ready: Math.max(window.__rt.visible, window.__rt.hydrated),
		};
	});
	const add = await page.evaluate(submit, {
		sel: "#add",
		done: `document.getElementById("r-${rows + 1}") && document.getElementById("count").textContent === "${rows + 1} rows"`,
	});
	const update = await page.evaluate(submit, {
		sel: "#update",
		done: `document.querySelector("#r-1 .lbl")?.textContent.endsWith(" !!!")`,
	});
	await context.close();
	return { ...load, add, update };
}

const go = startGo();
await waitUp(`http://localhost:${GO}/api/rows`);
const kit = !only || only.includes("sveltekit ssr + go json") ? startKit() : null;
if (kit) await waitUp(`http://localhost:${KIT}/`);
const proxies = [await startProxy(8112, GO), await startProxy(8113, KIT)];
const browser = await launchChrome();
const results = { samples: SAMPLES, chrome: browser.version(), runs: [] };

try {
	for (const rows of SIZES) {
		for (const [netName, network] of Object.entries(networks)) {
			for (const cpu of cpus) {
				for (const [name, app] of Object.entries(apps)) {
					if (only && !only.includes(name)) continue;
					const xs = [];
					for (let i = 0; i < SAMPLES; i++) xs.push(await sample(browser, app, rows, network, cpu));
					const m = Object.fromEntries(Object.keys(xs[0]).map((k) => [k, xs.some((x) => x[k] === null) ? null : median(xs.map((x) => x[k]))]));
					results.runs.push({ app: name, rows, network: netName, cpu, ...m });
					const f = (x) => (x === null ? "-" : x.toFixed(0)).padStart(6);
					console.log(`${String(rows).padStart(5)} rows  ${netName.padEnd(21)} cpu ${cpu}x  ${name.padEnd(24)} ttfb${f(m.ttfb)}  fcp${f(m.fcp)}  visible${f(m.visible)}  ready${f(m.ready)}  add${f(m.add)}  update${f(m.update)} ms`);
				}
			}
		}
	}
} finally {
	await browser.close();
	for (const p of proxies) p.close();
	go.kill();
	kit?.kill();
}
mkdirSync(resolve(root, "results"), { recursive: true });
writeFileSync(resolve(root, "results", process.env.OUT ?? "roundtrip.json"), JSON.stringify(results, null, "\t") + "\n");
