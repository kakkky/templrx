<script setup>
defineProps(["rows"]);
</script>

<template>
	<table class="table">
		<tbody>
			<tr v-for="r in rows" :key="r.id" :id="`r${r.id}`">
				<td class="col-md-1">{{ r.id }}</td>
				<td class="col-md-4"><a class="lbl">{{ r.label }}</a></td>
				<td class="col-md-1"><a class="remove">x</a></td>
			</tr>
		</tbody>
	</table>
</template>
