const adjectives = ["pretty", "large", "big", "small", "tall", "short", "long", "handsome", "plain", "quaint", "clean", "elegant", "easy", "angry", "crazy", "helpful", "mushy", "odd", "unsightly", "adorable", "important", "inexpensive", "cheap", "expensive", "fancy"];
const colours = ["red", "yellow", "blue", "green", "pink", "brown", "purple", "brown", "white", "black", "orange"];
const nouns = ["table", "chair", "house", "bbq", "desk", "car", "pony", "cookie", "sandwich", "burger", "pizza", "mouse", "keyboard"];

// Same deterministic labels as benchmark/apps/templrx/view/data.go.
const label = (id) => `${adjectives[(id * 7) % adjectives.length]} ${colours[(id * 13) % colours.length]} ${nouns[(id * 31) % nouns.length]}`;

export function buildRows(start, n) {
	const rows = new Array(n);
	for (let i = 0; i < n; i++) rows[i] = { id: start + i, label: label(start + i) };
	return rows;
}
