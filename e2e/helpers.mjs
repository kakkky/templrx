// Shared setup of the end-to-end tests: builds and starts a Go server, and
// opens pages in headless Chrome (CHROME overrides the browser binary).
import { execFileSync, spawn } from "node:child_process";
import { resolve } from "node:path";
import { chromium } from "playwright-core";

const here = import.meta.dirname;

// startServer runs templ generate and templrx generate in dir, builds pkg, and
// starts it on port.
export async function startServer(dir, { port, out, pkg }) {
	execFileSync("go", ["tool", "templ", "generate"], { cwd: dir, stdio: "ignore" });
	execFileSync("go", ["tool", "templrx", "generate", "-o", out], { cwd: dir, stdio: "inherit" });
	const bin = resolve(here, "app", "bin", `server-${port}`);
	execFileSync("go", ["build", "-o", bin, pkg], { cwd: dir, stdio: "inherit" });
	const proc = spawn(bin, { cwd: dir, env: { ...process.env, PORT: String(port) }, stdio: "ignore" });
	for (let i = 0; i < 100; i++) {
		try {
			await fetch(`http://localhost:${port}/`);
			return { url: `http://localhost:${port}`, stop: () => proc.kill() };
		} catch {
			await new Promise((r) => setTimeout(r, 100));
		}
	}
	proc.kill();
	throw new Error(`server in ${dir} did not start`);
}

export const startApp = () => startServer(resolve(here, "app"), { port: 8190, out: "dist", pkg: "./cmd/server" });

export const startTodo = () =>
	startServer(resolve(here, "..", "examples", "todo-app"), { port: 8180, out: "assets/dist", pkg: "./cmd/server" });

export function launch() {
	return chromium.launch({
		executablePath: process.env.CHROME ?? "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		headless: true,
	});
}

// openPage opens url and collects page errors and console errors (except a
// missing favicon) into page.errors.
export async function openPage(browser, url) {
	const page = await browser.newPage();
	page.errors = [];
	page.on("pageerror", (e) => page.errors.push(e.message));
	page.on("console", (m) => {
		if (m.type() === "error" && !m.location().url.endsWith("/favicon.ico")) page.errors.push(m.text());
	});
	await page.goto(url);
	await page.waitForFunction(() => customElements.get("templrx-component"));
	return page;
}

// text waits until the text of selector is want.
export function text(page, selector, want) {
	return page.waitForFunction(([s, w]) => document.querySelector(s)?.textContent === w, [selector, want], { timeout: 3000 });
}

// mark tags the element at selector so that keep can tell whether it is still
// the same DOM node.
export function mark(page, selector, name) {
	return page.evaluate(([s, n]) => (document.querySelector(s)[`__rx_${n}`] = true), [selector, name]);
}

export function kept(page, selector, name) {
	return page.evaluate(([s, n]) => document.querySelector(s)?.[`__rx_${n}`] === true, [selector, name]);
}
