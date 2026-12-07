// The example app (examples/todo-app) as a user would use it.
import assert from "node:assert/strict";
import { after, before, test } from "node:test";
import { launch, openPage, startTodo, text } from "./helpers.mjs";

let server, browser, page;
const items = () => page.locator("li.todo-item").count();
before(async () => {
	server = await startTodo();
	browser = await launch();
	page = await openPage(browser, `${server.url}/`);
});
after(async () => {
	await browser?.close();
	server?.stop();
});

test("typing updates the counter, the Add button, and the focus outline", async () => {
	await page.fill("input[name=title]", "E2E task");
	await page.waitForFunction(() => document.querySelector(".new-todo .counter").textContent.trim().startsWith("8/"));
	assert.equal(await page.locator(".new-todo button[type=submit]").isDisabled(), false);
	await page.waitForSelector("form.new-todo.focused");
});

test("submitting appends a row and clears the input", async () => {
	const n = await items();
	await page.click(".new-todo button[type=submit]");
	await page.waitForFunction((n) => document.querySelectorAll("li.todo-item").length === n + 1, n);
	await page.waitForFunction(() => document.querySelector("input[name=title]").value === "");
	assert.equal(await page.locator("li.todo-item").last().locator(".title").textContent(), "E2E task");
});

test("toggling marks the row done and updates the counts", async () => {
	await page.locator("li.todo-item").first().locator("button.check").click();
	await page.waitForSelector("li.todo-item.done");
	await page.waitForFunction(
		() => [...document.querySelectorAll("button.filter")].find((b) => b.textContent.includes("Done"))?.querySelector(".count").textContent === "1",
	);
});

test("the filter is state of the board and persists across reloads", async () => {
	await page.locator("button.filter", { hasText: "Done" }).click();
	await page.waitForSelector("ul.todo-list[data-filter=done]");
	await page.reload();
	await page.waitForSelector("ul.todo-list[data-filter=done]");
	await page.locator("button.filter", { hasText: "All" }).click();
	await page.waitForSelector("ul.todo-list[data-filter=all]");
});

test("delete asks first, cancel goes back, and delete removes the row", async () => {
	let row = page.locator("li.todo-item").last();
	await row.locator("button.icon").click();
	await row.locator("button.danger").waitFor();
	await row.locator("button.link").click();
	await row.locator("button.icon").waitFor();
	const n = await items();
	row = page.locator("li.todo-item").last();
	await row.locator("button.icon").click();
	await row.locator("button.danger").click();
	await page.waitForFunction((n) => document.querySelectorAll("li.todo-item").length === n - 1, n);
});

test("the progress ring external component is mounted", async () => {
	await page.waitForSelector("templrx-external-component canvas");
});

test("navigating away and back keeps components working", async () => {
	await page.click("a[href='/about']");
	await page.waitForURL(`${server.url}/about`);
	await page.click("a[href='/']");
	await page.waitForURL(`${server.url}/`);
	await page.fill("input[name=title]", "abc");
	await page.waitForFunction(() => document.querySelector(".new-todo .counter").textContent.trim().startsWith("3/"));
});

test("toggle the first row back", async () => {
	await page.locator("li.todo-item").first().locator("button.check").click();
	await page.waitForFunction(() => !document.querySelector("li.todo-item")?.classList.contains("done"));
});

test("no errors", () => assert.deepEqual(page.errors, []));
