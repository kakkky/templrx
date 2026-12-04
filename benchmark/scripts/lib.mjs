import { spawn, execFileSync } from "node:child_process";
import { createReadStream, existsSync, statSync } from "node:fs";
import { createServer } from "node:http";
import { extname, join, resolve } from "node:path";
import { chromium } from "playwright-core";

export const root = resolve(import.meta.dirname, "..");

export const frameworks = ["vanilla", "templrx", "react", "preact", "vue", "svelte", "solid"];

const types = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css" };

// Serves dist/ for the JS frameworks.
export function startStatic(port) {
	const dir = resolve(root, "dist");
	const server = createServer((req, res) => {
		let path = join(dir, decodeURIComponent(new URL(req.url, "http://x").pathname));
		if (existsSync(path) && statSync(path).isDirectory()) path = join(path, "index.html");
		if (!existsSync(path)) return res.writeHead(404).end();
		res.writeHead(200, { "content-type": types[extname(path)] ?? "application/octet-stream" });
		createReadStream(path).pipe(res);
	});
	return new Promise((ok) => server.listen(port, () => ok(server)));
}

// Builds and starts the Go server of the templrx app.
export async function startTemplrx(port) {
	const dir = resolve(root, "apps", "templrx");
	execFileSync("go", ["build", "-o", "bin/server", "./cmd/server"], { cwd: dir, stdio: "inherit" });
	const proc = spawn(resolve(dir, "bin/server"), { cwd: dir, env: { ...process.env, PORT: String(port) }, stdio: "ignore" });
	for (let i = 0; i < 100; i++) {
		try {
			await fetch(`http://localhost:${port}/counter/`);
			return proc;
		} catch {
			await new Promise((r) => setTimeout(r, 100));
		}
	}
	throw new Error("templrx server did not start");
}

export function launchChrome() {
	return chromium.launch({
		executablePath: process.env.CHROME ?? "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		headless: true,
		args: ["--js-flags=--expose-gc", "--disable-extensions"],
	});
}

export function url(fw, page) {
	return fw === "templrx" ? `http://localhost:8090/${page}/` : `http://localhost:8091/${fw}/${page}/`;
}

export const median = (xs) => {
	const s = [...xs].sort((a, b) => a - b);
	const m = s.length >> 1;
	return s.length % 2 ? s[m] : (s[m - 1] + s[m]) / 2;
};
export const mean = (xs) => xs.reduce((a, b) => a + b, 0) / xs.length;
export const stddev = (xs) => {
	const m = mean(xs);
	return Math.sqrt(mean(xs.map((x) => (x - m) ** 2)));
};
