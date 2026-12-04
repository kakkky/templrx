import { For } from "solid-js";
import { renderToString } from "solid-js/web";

const Table = (props) => (
	<table class="table">
		<tbody>
			<For each={props.rows}>
				{(r) => (
					<tr id={`r${r.id}`}>
						<td class="col-md-1">{r.id}</td>
						<td class="col-md-4"><a class="lbl">{r.label}</a></td>
						<td class="col-md-1"><a class="remove">x</a></td>
					</tr>
				)}
			</For>
		</tbody>
	</table>
);

export const render = (rows) => renderToString(() => <Table rows={rows} />);
