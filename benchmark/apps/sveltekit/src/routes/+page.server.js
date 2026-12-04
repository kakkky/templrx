import { env } from "$env/dynamic/private";

const api = () => env.GO_API ?? "http://localhost:8110";

export async function load({ fetch }) {
	return { rows: await (await fetch(`${api()}/api/rows`)).json() };
}

export const actions = {
	add: async ({ fetch }) => {
		await fetch(`${api()}/api/rows`, { method: "POST" });
	},
	update: async ({ fetch }) => {
		await fetch(`${api()}/api/rows/1`, { method: "POST" });
	},
};
