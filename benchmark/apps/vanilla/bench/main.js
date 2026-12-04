import { buildRows } from "../../shared/data.js";

let nextId = 1;
let rows = [];
let selectedTr = null;
const main = document.getElementById("main");
main.innerHTML = `<div class="jumbotron">
<button id="run" type="button">Create 1,000 rows</button>
<button id="runlots" type="button">Create 10,000 rows</button>
<button id="add" type="button">Append 1,000 rows</button>
<button id="update" type="button">Update every 10th row</button>
<button id="clear" type="button">Clear</button>
<button id="swaprows" type="button">Swap Rows</button>
</div><table class="table"><tbody id="tbody"></tbody></table>`;
const tbody = document.getElementById("tbody");

const template = document.createElement("template");
template.innerHTML = `<tr><td class="col-md-1"></td><td class="col-md-4"><a class="lbl"></a></td><td class="col-md-1"><a class="remove">x</a></td></tr>`;
const rowTemplate = template.content.firstChild;

function createTr(row) {
	const tr = rowTemplate.cloneNode(true);
	tr.firstChild.textContent = row.id;
	tr.childNodes[1].firstChild.textContent = row.label;
	row.tr = tr;
	tr.row = row;
	return tr;
}

function append(n) {
	const added = buildRows(nextId, n);
	nextId += n;
	const frag = document.createDocumentFragment();
	for (const r of added) frag.appendChild(createTr(r));
	tbody.appendChild(frag);
	rows = rows.concat(added);
}

function clear() {
	tbody.textContent = "";
	rows = [];
	selectedTr = null;
}

const actions = {
	run: () => (clear(), append(1000)),
	runlots: () => (clear(), append(10000)),
	add: () => append(1000),
	clear,
	update: () => {
		for (let i = 0; i < rows.length; i += 10) {
			rows[i].label += " !!!";
			rows[i].tr.childNodes[1].firstChild.textContent = rows[i].label;
		}
	},
	swaprows: () => {
		if (rows.length <= 998) return;
		const a = rows[1], b = rows[998];
		const afterB = b.tr.nextSibling;
		tbody.insertBefore(b.tr, a.tr);
		tbody.insertBefore(a.tr, afterB);
		rows[1] = b;
		rows[998] = a;
	},
};

main.addEventListener("click", (e) => {
	const t = e.target;
	if (actions[t.id]) return actions[t.id]();
	const tr = t.closest("tr");
	if (!tr) return;
	if (t.classList.contains("lbl")) {
		selectedTr?.classList.remove("danger");
		tr.classList.add("danger");
		selectedTr = tr;
	} else if (t.classList.contains("remove")) {
		rows.splice(rows.indexOf(tr.row), 1);
		tr.remove();
	}
});
