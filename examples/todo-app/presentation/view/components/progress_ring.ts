import { defineExternal } from "templrx";
import type { ProgressRing } from "templrx:types";

const size = 32;

// Draws once on mount and again whenever Go sends new counts.
export default defineExternal<ProgressRing>((host, props, { onUpdate }) => {
	const canvas = document.createElement("canvas");
	const ratio = window.devicePixelRatio || 1;
	canvas.width = size * ratio;
	canvas.height = size * ratio;
	canvas.style.width = `${size}px`;
	canvas.style.height = `${size}px`;
	canvas.setAttribute("role", "img");
	host.append(canvas);

	const draw = () => {
		const ctx = canvas.getContext("2d")!;
		const share = props.total === 0 ? 0 : props.done / props.total;
		ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
		ctx.clearRect(0, 0, size, size);
		ctx.lineWidth = 4;
		ctx.strokeStyle = "#e3e1da";
		ctx.beginPath();
		ctx.arc(size / 2, size / 2, size / 2 - 3, 0, Math.PI * 2);
		ctx.stroke();
		ctx.strokeStyle = "#2f6f5e";
		ctx.beginPath();
		ctx.arc(size / 2, size / 2, size / 2 - 3, -Math.PI / 2, -Math.PI / 2 + share * Math.PI * 2);
		ctx.stroke();
		canvas.setAttribute("aria-label", `${props.done} of ${props.total} done`);
	};
	draw();
	onUpdate(draw);
});
