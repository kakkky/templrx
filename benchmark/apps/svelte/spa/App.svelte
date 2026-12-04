<script>
	import { onMount } from "svelte";

	let rows = $state.raw([]);
	let compact = $state(false);

	onMount(async () => {
		document.documentElement.toggleAttribute("data-hydrated", true);
		rows = await (await fetch("/api/rows")).json();
	});

	const post = async (url) => (await fetch(url, { method: "POST" })).json();
	const add = async (e) => {
		e.preventDefault();
		const row = await post("/api/rows");
		rows = [...rows, row];
	};
	const update = async (e) => {
		e.preventDefault();
		const row = await post("/api/rows/1");
		rows = rows.map((r) => (r.id === row.id ? row : r));
	};
</script>

<form method="post" action="/api/rows" onsubmit={add}>
	<button id="add" type="submit">Add row</button>
</form>
<form method="post" action="/api/rows/1" onsubmit={update}>
	<button id="update" type="submit">Update row 1</button>
</form>
<p id="count">{rows.length} rows</p>
<button id="compact" type="button" onclick={() => (compact = !compact)}>Compact</button>
<ul id="list" class={{ compact }}>
	{#each rows as row (row.id)}
		<li id="r-{row.id}"><span class="id">{row.id}</span> <span class="lbl">{row.label}</span></li>
	{/each}
</ul>
