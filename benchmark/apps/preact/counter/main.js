import { h, render } from "preact";
import { useState } from "preact/hooks";

function Counter() {
	const [count, setCount] = useState(0);
	return h("button", { id: "counter", type: "button", onClick: () => setCount((c) => c + 1) }, `Clicked ${count} times`);
}

render(h(Counter), document.getElementById("main"));
