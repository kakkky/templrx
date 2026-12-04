import { createSignal, createSelector, For } from "solid-js";
import { render } from "solid-js/web";
import { buildRows } from "../../shared/data.js";

let nextId = 1;
const create = (n) => {
	const r = buildRows(nextId, n);
	nextId += n;
	return r;
};

function App() {
	const [rows, setRows] = createSignal([]);
	const [selected, setSelected] = createSignal(0);
	const isSelected = createSelector(selected);
	const swapRows = () => {
		const r = rows();
		if (r.length <= 998) return;
		const n = r.slice();
		[n[1], n[998]] = [n[998], n[1]];
		setRows(n);
	};
	return (
		<>
			<div class="jumbotron">
				<button id="run" type="button" onClick={() => setRows(create(1000))}>Create 1,000 rows</button>
				<button id="runlots" type="button" onClick={() => setRows(create(10000))}>Create 10,000 rows</button>
				<button id="add" type="button" onClick={() => setRows((r) => r.concat(create(1000)))}>Append 1,000 rows</button>
				<button id="update" type="button" onClick={() => setRows((r) => r.map((x, i) => (i % 10 === 0 ? { ...x, label: x.label + " !!!" } : x)))}>Update every 10th row</button>
				<button id="clear" type="button" onClick={() => setRows([])}>Clear</button>
				<button id="swaprows" type="button" onClick={swapRows}>Swap Rows</button>
			</div>
			<table class="table">
				<tbody id="tbody">
					<For each={rows()}>
						{(row) => (
							<tr class={isSelected(row.id) ? "danger" : ""}>
								<td class="col-md-1">{row.id}</td>
								<td class="col-md-4"><a class="lbl" onClick={() => setSelected(row.id)}>{row.label}</a></td>
								<td class="col-md-1"><a class="remove" onClick={() => setRows((r) => r.filter((x) => x.id !== row.id))}>x</a></td>
							</tr>
						)}
					</For>
				</tbody>
			</table>
		</>
	);
}

render(() => <App />, document.getElementById("main"));
