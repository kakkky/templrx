import { defineExternal } from "templrx";
import type { Stepper } from "templrx:types";

export default defineExternal<Stepper>((host, props, { onUpdate }) => {
	const button = document.createElement("button");
	button.id = "step";
	const render = () => {
		button.textContent = `step ${props.value}`;
	};
	button.addEventListener("click", () => props.onStep(props.value + 1));
	render();
	onUpdate(render);
	host.append(button);
});
