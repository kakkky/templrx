import assert from "node:assert/strict";
import { after, before, test } from "node:test";
import { kept, launch, mark, openPage, startApp, text } from "./helpers.mjs";

let server, browser, page;
before(async () => {
	server = await startApp();
	browser = await launch();
	page = await openPage(browser, `${server.url}/patching/`);
	await page.waitForSelector("#inc[data-rx-on-click]");
});
after(async () => {
	await browser?.close();
	server?.stop();
});

const ids = () => page.$$eval("#list > li", (els) => els.map((e) => e.id).join());

test("values in text, attributes, and odd markup follow the state", async () => {
	await page.click("#inc");
	await text(page, "#run", "Clicked 1 times");
	assert.equal(await page.getAttribute("#cls", "class"), "base odd");
	assert.equal(await page.getAttribute("#cls", "data-n"), "1");
	assert.equal(await page.textContent("#ent"), "a & <b>1</b> ©");
	assert.equal(await page.textContent("#ws li:nth-of-type(2)"), "2");
	assert.equal(await page.getAttribute("#void img", "alt"), "1");
	assert.equal(await page.textContent("#void span"), "1");
	assert.equal(await page.textContent("#tbl td"), "1");
	assert.equal(await page.textContent("#after-style"), "1");
	await page.click("#inc");
	await text(page, "#run", "Clicked 2 times");
	assert.equal(await page.getAttribute("#cls", "class"), "base");
});

test("markup the parser fixes up is morphed", async () => {
	await page.click("#inc-implicit");
	await text(page, "#implicit td", "1");
	await page.click("#inc-implicit");
	await text(page, "#implicit td", "2");
});

test("a state change patches values in place; a handler without one realigns the DOM", async () => {
	await mark(page, "#run", "same");
	await page.evaluate(() => document.querySelector("#run").setAttribute("data-foreign", "1"));
	await page.click("#inc");
	await text(page, "#run", "Clicked 3 times");
	assert.ok(await kept(page, "#run", "same"));
	assert.equal(await page.getAttribute("#run", "data-foreign"), "1", "a patch only writes what changed");
	await page.click("#noop");
	await page.waitForFunction(() => !document.querySelector("#run").hasAttribute("data-foreign"));
});

test("structure changes (a condition) are rendered", async () => {
	assert.equal(await page.locator("#cond").count(), 0);
	await page.click("#inc");
	await page.waitForSelector("#cond");
	assert.equal(await page.textContent("#cond"), "four or more");
	await text(page, "#run", "Clicked 4 times");
});

test("typed input keeps its value through other renders", async () => {
	await page.fill("#draft", "hi");
	await text(page, "#echo", "hi");
	await page.click("#inc");
	await text(page, "#run", "Clicked 5 times");
	assert.equal(await page.inputValue("#draft"), "hi");
	assert.equal(await page.textContent("#echo"), "hi");
});

test("removing a row keeps the other rows and their handlers", async () => {
	await mark(page, "#row2", "row2");
	await mark(page, "#row4", "row4");
	await page.click("#row3 .remove");
	await text(page, "#count", "4 rows");
	assert.equal(await ids(), "row1,row2,row4,row5");
	assert.ok(await kept(page, "#row2", "row2"));
	assert.ok(await kept(page, "#row4", "row4"));
	await page.click("#row4 .edit");
	await text(page, "#row4 .label", "four!");
	await page.click("#row5 .remove");
	await text(page, "#count", "3 rows");
	assert.equal(await ids(), "row1,row2,row4");
});

test("rows outside the change keep their nodes when other parts change too", async () => {
	await mark(page, "#row1", "kept");
	await mark(page, "#list", "kept");
	await page.click("#append");
	await text(page, "#count", "4 rows");
	await page.click("#row6 .remove");
	await text(page, "#count", "3 rows");
	assert.ok(await kept(page, "#row1", "kept"));
	assert.ok(await kept(page, "#list", "kept"));
});

test("swapping rows moves them and keeps the rows between", async () => {
	await mark(page, "#row1", "first");
	await mark(page, "#row4", "last");
	await mark(page, "#row2", "between");
	await page.click("#swap");
	await page.waitForFunction(() => [...document.querySelectorAll("#list > li")].map((e) => e.id).join() === "row4,row2,row1");
	assert.ok(await kept(page, "#row1", "first"));
	assert.ok(await kept(page, "#row4", "last"));
	assert.ok(await kept(page, "#row2", "between"));
	await page.click("#swap");
	await page.waitForFunction(() => [...document.querySelectorAll("#list > li")].map((e) => e.id).join() === "row1,row2,row4");
	await page.click("#row4 .edit");
	await text(page, "#row4 .label", "four!!");
});

test("appending and prepending rows", async () => {
	await page.click("#append");
	await text(page, "#count", "4 rows");
	await page.click("#prepend");
	await text(page, "#count", "5 rows");
	assert.equal(await ids(), "row8,row1,row2,row4,row7");
	await page.click("#row7 .edit");
	await text(page, "#row7 .label", "row 7!");
	await page.click("#row8 .edit");
	await text(page, "#row8 .label", "row 8!");
});

test("reordering rows", async () => {
	await mark(page, "#row2", "moved");
	await page.click("#reverse");
	await page.waitForFunction(() => [...document.querySelectorAll("#list > li")].map((e) => e.id).join() === "row7,row4,row2,row1,row8");
	assert.ok(await kept(page, "#row2", "moved"), "rows with ids are moved, not created again");
	await page.click("#row1 .edit");
	await text(page, "#row1 .label", "one!");
	assert.equal(await page.textContent("#row4 .label"), "four!!");
});

test("clearing and appending again", async () => {
	await page.click("#clear");
	await text(page, "#count", "0 rows");
	assert.equal(await ids(), "");
	await page.click("#append");
	await text(page, "#count", "1 rows");
	assert.equal(await ids(), "row9");
});

test("no errors", () => assert.deepEqual(page.errors, []));
