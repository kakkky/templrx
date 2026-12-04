<script>
	let { rows } = $props();
</script>

<table class="table">
	<tbody>
		{#each rows as r (r.id)}
			<tr id={`r${r.id}`}>
				<td class="col-md-1">{r.id}</td>
				<td class="col-md-4"><a class="lbl">{r.label}</a></td>
				<td class="col-md-1"><a class="remove">x</a></td>
			</tr>
		{/each}
	</tbody>
</table>
