// Times one SSR entry (export render(rows): string | Promise<string>) in a fresh process.
import { buildRows } from "../apps/shared/data.js";

const { render } = await import(process.argv[2]);
const out = {};

for (const n of [10, 1000]) {
	const rows = buildRows(1, n);
	const html = await render(rows);
	const deadline = (ms) => performance.now() + ms;
	for (const end = deadline(1000); performance.now() < end; ) await render(rows);
	let iterations = 0;
	const t0 = performance.now();
	for (const end = deadline(3000); performance.now() < end; iterations++) await render(rows);
	out[n] = { usPerOp: ((performance.now() - t0) * 1000) / iterations, bytes: Buffer.byteLength(html) };
}

console.log(JSON.stringify(out));
