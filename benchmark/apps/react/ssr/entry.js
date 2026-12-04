import { createElement as h } from "react";
import { renderToString } from "react-dom/server";

const Table = ({ rows }) =>
	h("table", { className: "table" },
		h("tbody", null,
			rows.map((r) =>
				h("tr", { key: r.id, id: `r${r.id}` },
					h("td", { className: "col-md-1" }, r.id),
					h("td", { className: "col-md-4" }, h("a", { className: "lbl" }, r.label)),
					h("td", { className: "col-md-1" }, h("a", { className: "remove" }, "x")),
				),
			),
		),
	);

export const render = (rows) => renderToString(h(Table, { rows }));
