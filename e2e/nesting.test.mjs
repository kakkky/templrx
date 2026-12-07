import assert from "node:assert/strict";
import { after, before, test } from "node:test";
import { launch, openPage, startApp, text } from "./helpers.mjs";

let server, browser, page;
before(async () => {
	server = await startApp();
	browser = await launch();
	page = await openPage(browser, `${server.url}/nesting/`);
	await page.waitForSelector("#c1 .own[data-rx-on-click]");
});
after(async () => {
	await browser?.close();
	server?.stop();
});

test("a child's own state change renders only the child", async () => {
	await page.click("#c1 .own");
	await text(page, "#c1 .count", "1");
	await page.click("#c1 .own");
	await text(page, "#c1 .count", "2");
	assert.equal(await page.textContent("#total"), "0");
});

test("a child calling a func prop re-renders the parent and keeps the child's state", async () => {
	await page.click("#c3 .both");
	await text(page, "#total", "1");
	await text(page, "#c3 .count", "1");
	await text(page, "#c1 .count", "2");
});

test("a grandchild keeps its state through child and parent renders", async () => {
	await page.click("#c1 .grand");
	await page.waitForSelector("#c1 .grand.on");
	await page.click("#c1 .own");
	await text(page, "#c1 .count", "3");
	await page.click("#c1 .both");
	await text(page, "#total", "2");
	await page.waitForSelector("#c1 .grand.on");
});

test("handlers keep working after many renders of one child", async () => {
	for (let i = 0; i < 5; i++) await page.click("#c2 .own");
	await text(page, "#c2 .count", "5");
	await page.click("#c2 .both");
	await text(page, "#total", "3");
	await text(page, "#c2 .count", "6");
});

test("removing a child keeps the others working (state moves by position without keys)", async () => {
	await page.click("#toggle2");
	await page.waitForSelector("#c2", { state: "detached" });
	const before = Number(await page.textContent("#c3 .count"));
	await page.click("#c3 .own");
	await text(page, "#c3 .count", String(before + 1));
	await page.click("#c3 .both");
	await text(page, "#total", "4");
});

test("keyed children keep their state when reordered", async () => {
	await page.click("#k1 .inc");
	await page.click("#k1 .inc");
	await text(page, "#k1 .count", "2");
	await page.click("#k3 .inc");
	await text(page, "#k3 .count", "1");
	await page.click("#reverse");
	await page.waitForFunction(() => [...document.querySelectorAll(".kchild")].map((e) => e.id).join() === "k3,k2,k1");
	await text(page, "#k1 .count", "2");
	await text(page, "#k3 .count", "1");
	await text(page, "#k2 .count", "0");
	await page.click("#k1 .inc");
	await text(page, "#k1 .count", "3");
});

test("keyed children keep their state when one is dropped", async () => {
	await page.click("#drop1");
	await page.waitForSelector("#k1", { state: "detached" });
	await text(page, "#k3 .count", "1");
	await page.click("#k3 .inc");
	await text(page, "#k3 .count", "2");
});

test("keyed children render again when their props change", async () => {
	await page.click("#bumpbtn");
	await text(page, "#bump", "1");
	await text(page, "#k3 .bump", "1");
	await text(page, "#k2 .bump", "1");
	await text(page, "#k3 .count", "2");
});

test("children with unchanged props keep their DOM and state when the parent renders", async () => {
	await page.click("#m2 .inc");
	await text(page, "#m2 .count", "1");
	await page.evaluate(() => (document.querySelector("#m1").dataset.mark = "x"));
	await page.click("#mbumpbtn");
	await text(page, "#mbump", "1");
	await page.click("#mbumpbtn");
	await text(page, "#mbump", "2");
	await text(page, "#m2 .count", "1");
	assert.equal(await page.getAttribute("#m1", "data-mark"), "x", "m1 was rendered again");
	assert.equal(await page.locator("[data-rx-skip]").count(), 0, "placeholder left in the DOM");
	await page.click("#m1 .inc");
	await text(page, "#m1 .count", "1");
});

test("a method component gets its receiver, and currentTarget is the element with the handler", async () => {
	await page.click("#hello-ann span");
	await text(page, "#clicked", "hello-ann");
});

test("an external component calls a func prop of its templrx parent", async () => {
	await page.click("#step");
	await text(page, "#step-n", "1");
	await page.click("#step");
	await text(page, "#step-n", "2");
	await text(page, "#step", "step 2");
});

test("no errors", () => assert.deepEqual(page.errors, []));
