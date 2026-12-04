// Shim of package fmt for compiled components.

import { newError } from "templrx:builtin";

export function formatValue(v, verb = "v") {
	if (v == null) return "<nil>";
	switch (typeof v) {
		case "string":
			return verb === "q" ? JSON.stringify(v) : v;
		case "number":
			return formatNumber(v);
		case "boolean":
			return String(v);
		case "function":
			return "0x0";
	}
	if (typeof v.Error === "function") return v.Error();
	if (typeof v.String === "function") return v.String();
	if (Array.isArray(v)) return "[" + v.map((x) => formatValue(x, verb)).join(" ") + "]";
	if (v instanceof Map) {
		const entries = [...v.entries()].sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0));
		return "map[" + entries.map(([k, x]) => formatValue(k, verb) + ":" + formatValue(x, verb)).join(" ") + "]";
	}
	return "{" + Object.values(v).map((x) => formatValue(x, verb)).join(" ") + "}";
}

function formatNumber(n) {
	if (Number.isInteger(n) && Math.abs(n) < 1e21) return String(n);
	const s = String(n);
	return s.replace(/e\+?(-?)(\d)$/, "e+$1" + "0$2").replace("e+-", "e-");
}

export function Sprint(...args) {
	let out = "";
	args.forEach((a, i) => {
		if (i > 0 && typeof a !== "string" && typeof args[i - 1] !== "string") out += " ";
		out += formatValue(a);
	});
	return out;
}

export function Sprintln(...args) {
	return args.map((a) => formatValue(a)).join(" ") + "\n";
}

export function Sprintf(format, ...args) {
	let i = 0;
	return format.replace(/%([-+# 0]*)(\d*)(?:\.(\d+))?([vdsqftxXcbo%T])/g, (m, flags, width, prec, verb) => {
		if (verb === "%") return "%";
		if (i >= args.length) return "%!" + verb + "(MISSING)";
		const a = args[i++];
		let s;
		switch (verb) {
			case "d":
				s = String(Math.trunc(a));
				break;
			case "f":
				s = Number(a).toFixed(prec === undefined ? 6 : Number(prec));
				break;
			case "x":
				s = typeof a === "number" ? a.toString(16) : [...new TextEncoder().encode(a)].map((b) => b.toString(16).padStart(2, "0")).join("");
				break;
			case "X":
				s = (typeof a === "number" ? a.toString(16) : "").toUpperCase();
				break;
			case "b":
				s = Number(a).toString(2);
				break;
			case "o":
				s = Number(a).toString(8);
				break;
			case "c":
				s = String.fromCodePoint(a);
				break;
			case "t":
				s = String(a);
				break;
			case "T":
				s = typeof a;
				break;
			default:
				s = formatValue(a, verb);
		}
		if (width) {
			const w = Number(width);
			if (flags.includes("-")) s = s.padEnd(w);
			else s = s.padStart(w, flags.includes("0") ? "0" : " ");
		}
		return s;
	});
}

export function Errorf(format, ...args) {
	return newError(Sprintf(format, ...args));
}
