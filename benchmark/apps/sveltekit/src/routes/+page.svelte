<script>
	import { onMount } from "svelte";
	import { enhance } from "$app/forms";

	let { data } = $props();
	let compact = $state(false);

	onMount(() => document.documentElement.toggleAttribute("data-hydrated", true));
</script>

<form method="post" action="?/add" use:enhance>
	<button id="add" type="submit">Add row</button>
</form>
<form method="post" action="?/update" use:enhance>
	<button id="update" type="submit">Update row 1</button>
</form>
<p id="count">{data.rows.length} rows</p>
<button id="compact" type="button" onclick={() => (compact = !compact)}>Compact</button>
<ul id="list" class={{ compact }}>
	{#each data.rows as row (row.id)}
		<li id="r-{row.id}"><span class="id">{row.id}</span> <span class="lbl">{row.label}</span></li>
	{/each}
</ul>
