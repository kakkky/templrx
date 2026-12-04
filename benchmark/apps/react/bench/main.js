import { createElement as h, memo, useState } from "react";
import { createRoot } from "react-dom/client";
import { buildRows } from "../../shared/data.js";

let nextId = 1;
const create = (n) => {
	const rows = buildRows(nextId, n);
	nextId += n;
	return rows;
};

const Row = memo(({ row, selected, onSelect, onRemove }) =>
	h("tr", { className: selected ? "danger" : "" },
		h("td", { className: "col-md-1" }, row.id),
		h("td", { className: "col-md-4" }, h("a", { className: "lbl", onClick: () => onSelect(row.id) }, row.label)),
		h("td", { className: "col-md-1" }, h("a", { className: "remove", onClick: () => onRemove(row.id) }, "x")),
	),
);

function App() {
	const [rows, setRows] = useState([]);
	const [selected, setSelected] = useState(0);
	const btn = (id, label, f) => h("button", { id, type: "button", onClick: f }, label);
	return h("div", null,
		h("div", { className: "jumbotron" },
			btn("run", "Create 1,000 rows", () => setRows(create(1000))),
			btn("runlots", "Create 10,000 rows", () => setRows(create(10000))),
			btn("add", "Append 1,000 rows", () => setRows((r) => r.concat(create(1000)))),
			btn("update", "Update every 10th row", () => setRows((r) => r.map((x, i) => (i % 10 === 0 ? { ...x, label: x.label + " !!!" } : x)))),
			btn("clear", "Clear", () => setRows([])),
			btn("swaprows", "Swap Rows", () => setRows((r) => {
				if (r.length <= 998) return r;
				const n = r.slice();
				[n[1], n[998]] = [n[998], n[1]];
				return n;
			})),
		),
		h("table", { className: "table" },
			h("tbody", { id: "tbody" },
				rows.map((row) => h(Row, { key: row.id, row, selected: row.id === selected, onSelect: setSelected, onRemove: (id) => setRows((r) => r.filter((x) => x.id !== id)) })),
			),
		),
	);
}

createRoot(document.getElementById("main")).render(h(App));
