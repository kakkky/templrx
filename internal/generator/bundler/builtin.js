// Helpers for Go builtins and value semantics used by compiled components.
//
// Go values are represented as plain JS values: numbers, strings, booleans,
// arrays (nil slice = null), Map (nil map = null), and objects for structs.

const encoder = new TextEncoder();
const decoder = new TextDecoder();

export function len(x) {
	if (x == null) return 0;
	if (typeof x === "string") return encoder.encode(x).length;
	if (x instanceof Map) return x.size;
	return x.length;
}

export function arr(x) {
	return x == null ? [] : x;
}

export function append(s, ...items) {
	return s == null ? items : [...s, ...items];
}

export function slice(s, lo, hi) {
	if (s == null) return null;
	return s.slice(lo ?? 0, hi ?? s.length);
}

export function substr(s, lo, hi) {
	return s.substring(lo ?? 0, hi ?? s.length);
}

export function byteAt(s, i) {
	return encoder.encode(s)[i];
}

export function copy(dst, src) {
	const n = Math.min(len(dst), len(src));
	for (let i = 0; i < n; i++) dst[i] = src[i];
	return n;
}

export function clear(x) {
	if (x instanceof Map) x.clear();
	else if (x != null) x.fill(undefined);
}

export function runes(s) {
	const out = [];
	let i = 0;
	for (const ch of s) {
		out.push([i, ch.codePointAt(0)]);
		i += encoder.encode(ch).length;
	}
	return out;
}

export function stringToBytes(s) {
	return Array.from(encoder.encode(s));
}

export function bytesToString(b) {
	return decoder.decode(new Uint8Array(arr(b)));
}

export function stringToRunes(s) {
	return Array.from(s, (c) => c.codePointAt(0));
}

export function mapGet(m, k, zero) {
	if (m != null && m.has(k)) return m.get(k);
	return zero;
}

export function mapGet2(m, k, zero) {
	if (m != null && m.has(k)) return [m.get(k), true];
	return [zero, false];
}

export function mapEntries(m) {
	return m == null ? [] : m.entries();
}

export function mapDelete(m, k) {
	if (m != null) m.delete(k);
}

export function idiv(a, b) {
	if (b === 0) panic("runtime error: integer divide by zero");
	return Math.trunc(a / b);
}

export function clone(x) {
	if (x == null || typeof x !== "object") return x;
	return { ...x };
}

export function equal(a, b) {
	if (a === b) return true;
	if (a == null || b == null || typeof a !== "object" || typeof b !== "object") return false;
	if (Array.isArray(a)) {
		if (!Array.isArray(b) || a.length !== b.length) return false;
		return a.every((v, i) => equal(v, b[i]));
	}
	const keys = Object.keys(a);
	return keys.length === Object.keys(b).length && keys.every((k) => equal(a[k], b[k]));
}

export function panic(v) {
	throw new Error("panic: " + (v && typeof v.Error === "function" ? v.Error() : String(v)));
}

// error values
export function newError(msg) {
	return { Error: () => msg };
}

// x.(webapi.T): browser objects are checked against the constructor of the
// same name. Interfaces a browser does not implement never match.
function webAPIMatches(x, name) {
	const ctor = globalThis[name];
	return typeof ctor === "function" && x instanceof ctor;
}

export function webAPIAssert(x, name) {
	if (!webAPIMatches(x, name)) panic(`interface conversion: value is not webapi.${name}`);
	return x;
}

export function webAPIIs(x, name) {
	return webAPIMatches(x, name) ? [x, true] : [null, false];
}
