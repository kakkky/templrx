<script setup>
import { shallowRef, ref } from "vue";
import { buildRows } from "../../shared/data.js";

let nextId = 1;
const create = (n) => {
	const r = buildRows(nextId, n);
	nextId += n;
	return r;
};

const rows = shallowRef([]);
const selected = ref(0);
const run = () => (rows.value = create(1000));
const runLots = () => (rows.value = create(10000));
const add = () => (rows.value = rows.value.concat(create(1000)));
const update = () => (rows.value = rows.value.map((x, i) => (i % 10 === 0 ? { ...x, label: x.label + " !!!" } : x)));
const clear = () => (rows.value = []);
const swapRows = () => {
	if (rows.value.length <= 998) return;
	const n = rows.value.slice();
	[n[1], n[998]] = [n[998], n[1]];
	rows.value = n;
};
const remove = (id) => (rows.value = rows.value.filter((x) => x.id !== id));
</script>

<template>
	<div class="jumbotron">
		<button id="run" type="button" @click="run">Create 1,000 rows</button>
		<button id="runlots" type="button" @click="runLots">Create 10,000 rows</button>
		<button id="add" type="button" @click="add">Append 1,000 rows</button>
		<button id="update" type="button" @click="update">Update every 10th row</button>
		<button id="clear" type="button" @click="clear">Clear</button>
		<button id="swaprows" type="button" @click="swapRows">Swap Rows</button>
	</div>
	<table class="table">
		<tbody id="tbody">
			<tr v-for="row in rows" :key="row.id" :class="{ danger: row.id === selected }" v-memo="[row.label, row.id === selected]">
				<td class="col-md-1">{{ row.id }}</td>
				<td class="col-md-4"><a class="lbl" @click="selected = row.id">{{ row.label }}</a></td>
				<td class="col-md-1"><a class="remove" @click="remove(row.id)">x</a></td>
			</tr>
		</tbody>
	</table>
</template>
