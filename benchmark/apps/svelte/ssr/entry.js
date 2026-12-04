import { render as svelteRender } from "svelte/server";
import Table from "./Table.svelte";

export const render = (rows) => svelteRender(Table, { props: { rows } }).body;
