import { defineExternal } from "templrx";
import type { Sortable } from "templrx:types";

// Native HTML drag and drop. The DOM is never moved here: the move is reported
// to Go, Go updates its state, and the re-render puts the items in order.
export default defineExternal<Sortable>((host, props, { onUnmount }) => {
	let dragged: number | null = null;

	const itemOf = (e: Event) => (e.target as Element | null)?.closest<HTMLElement>("[data-sort-id]") ?? null;

	const onDragStart = (e: DragEvent) => {
		const item = itemOf(e);
		if (!item) return;
		dragged = Number(item.dataset.sortId);
		e.dataTransfer?.setData("text/plain", String(dragged));
		item.classList.add("dragging");
	};
	const onDragOver = (e: DragEvent) => {
		if (dragged !== null && itemOf(e)) e.preventDefault();
	};
	const onDrop = (e: DragEvent) => {
		const item = itemOf(e);
		if (dragged === null || !item) return;
		e.preventDefault();
		const to = Number(item.dataset.sortId);
		if (to !== dragged) props.onMove(dragged, to);
	};
	const onDragEnd = () => {
		dragged = null;
		host.querySelectorAll(".dragging").forEach((el) => el.classList.remove("dragging"));
	};

	host.addEventListener("dragstart", onDragStart);
	host.addEventListener("dragover", onDragOver);
	host.addEventListener("drop", onDrop);
	host.addEventListener("dragend", onDragEnd);
	onUnmount(() => {
		host.removeEventListener("dragstart", onDragStart);
		host.removeEventListener("dragover", onDragOver);
		host.removeEventListener("drop", onDrop);
		host.removeEventListener("dragend", onDragEnd);
	});
});
