// Shim of package strconv for compiled components.

import { newError } from "templrx:builtin";
import { formatValue } from "templrx:shim/fmt";

export function Itoa(n) {
	return String(n);
}

export function FormatInt(n, base) {
	return n.toString(base);
}

export function FormatBool(b) {
	return b ? "true" : "false";
}

export function FormatFloat(f, fmt, prec) {
	if (fmt === "f".charCodeAt(0) && prec >= 0) return f.toFixed(prec);
	return formatValue(f);
}

export function Quote(s) {
	return JSON.stringify(s);
}

export function Atoi(s) {
	if (!/^[+-]?\d+$/.test(s)) return [0, newError(`strconv.Atoi: parsing ${JSON.stringify(s)}: invalid syntax`)];
	return [parseInt(s, 10), null];
}

export function ParseInt(s, base) {
	const n = parseInt(s, base || 10);
	if (Number.isNaN(n)) return [0, newError(`strconv.ParseInt: parsing ${JSON.stringify(s)}: invalid syntax`)];
	return [n, null];
}

export function ParseFloat(s) {
	const n = Number(s);
	if (s.trim() === "" || Number.isNaN(n)) return [0, newError(`strconv.ParseFloat: parsing ${JSON.stringify(s)}: invalid syntax`)];
	return [n, null];
}

export function ParseBool(s) {
	if (["1", "t", "T", "true", "TRUE", "True"].includes(s)) return [true, null];
	if (["0", "f", "F", "false", "FALSE", "False"].includes(s)) return [false, null];
	return [false, newError(`strconv.ParseBool: parsing ${JSON.stringify(s)}: invalid syntax`)];
}
