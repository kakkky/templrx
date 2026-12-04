<script>
	import { buildRows } from "../../shared/data.js";

	let nextId = 1;
	const create = (n) => {
		const r = buildRows(nextId, n);
		nextId += n;
		return r;
	};

	let rows = $state.raw([]);
	let selected = $state(0);
	const swapRows = () => {
		if (rows.length <= 998) return;
		const n = rows.slice();
		[n[1], n[998]] = [n[998], n[1]];
		rows = n;
	};
</script>

<div class="jumbotron">
	<button id="run" type="button" onclick={() => (rows = create(1000))}>Create 1,000 rows</button>
	<button id="runlots" type="button" onclick={() => (rows = create(10000))}>Create 10,000 rows</button>
	<button id="add" type="button" onclick={() => (rows = rows.concat(create(1000)))}>Append 1,000 rows</button>
	<button id="update" type="button" onclick={() => (rows = rows.map((x, i) => (i % 10 === 0 ? { ...x, label: x.label + " !!!" } : x)))}>Update every 10th row</button>
	<button id="clear" type="button" onclick={() => (rows = [])}>Clear</button>
	<button id="swaprows" type="button" onclick={swapRows}>Swap Rows</button>
</div>
<table class="table">
	<tbody id="tbody">
		{#each rows as row (row.id)}
			<tr class={row.id === selected ? "danger" : ""}>
				<td class="col-md-1">{row.id}</td>
				<td class="col-md-4"><a class="lbl" onclick={() => (selected = row.id)}>{row.label}</a></td>
				<td class="col-md-1"><a class="remove" onclick={() => (rows = rows.filter((x) => x.id !== row.id))}>x</a></td>
			</tr>
		{/each}
	</tbody>
</table>
