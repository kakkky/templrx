// Shim of package strings for compiled components.

import { arr } from "templrx:builtin";

export const Contains = (s, sub) => s.includes(sub);
export const ContainsRune = (s, r) => s.includes(String.fromCodePoint(r));
export const HasPrefix = (s, p) => s.startsWith(p);
export const HasSuffix = (s, p) => s.endsWith(p);
export const Index = (s, sub) => s.indexOf(sub);
export const LastIndex = (s, sub) => s.lastIndexOf(sub);
export const Join = (elems, sep) => arr(elems).join(sep);
export const Split = (s, sep) => (sep === "" ? Array.from(s) : s.split(sep));
export const Fields = (s) => s.split(/\s+/).filter((x) => x !== "");
export const Repeat = (s, n) => s.repeat(n);
export const Replace = (s, old, nw, n) => {
	if (n < 0) return s.split(old).join(nw);
	let out = s;
	for (let i = 0; i < n; i++) out = out.replace(old, nw);
	return out;
};
export const ReplaceAll = (s, old, nw) => s.split(old).join(nw);
export const ToLower = (s) => s.toLowerCase();
export const ToUpper = (s) => s.toUpperCase();
export const TrimSpace = (s) => s.trim();
export const TrimPrefix = (s, p) => (p !== "" && s.startsWith(p) ? s.slice(p.length) : s);
export const TrimSuffix = (s, p) => (p !== "" && s.endsWith(p) ? s.slice(0, s.length - p.length) : s);
export const EqualFold = (a, b) => a.toLowerCase() === b.toLowerCase();
export const Count = (s, sub) => (sub === "" ? Array.from(s).length + 1 : s.split(sub).length - 1);
export const Title = (s) => s.replace(/\b\w/g, (c) => c.toUpperCase());
