import { createElement as h, useState } from "react";
import { createRoot } from "react-dom/client";

function Counter() {
	const [count, setCount] = useState(0);
	return h("button", { id: "counter", type: "button", onClick: () => setCount((c) => c + 1) }, `Clicked ${count} times`);
}

createRoot(document.getElementById("main")).render(h(Counter));
