// Shim of package slices for compiled components. Functions that modify a
// slice in Go return a new array here.

import { arr, equal } from "templrx:builtin";

export const Contains = (s, v) => arr(s).some((x) => equal(x, v));
export const ContainsFunc = (s, f) => arr(s).some((x) => f(x));
export const Index = (s, v) => arr(s).findIndex((x) => equal(x, v));
export const IndexFunc = (s, f) => arr(s).findIndex((x) => f(x));
export const Delete = (s, i, j) => [...arr(s).slice(0, i), ...arr(s).slice(j)];
export const DeleteFunc = (s, f) => (s == null ? null : s.filter((x) => !f(x)));
export const Insert = (s, i, ...v) => [...arr(s).slice(0, i), ...v, ...arr(s).slice(i)];
export const Clone = (s) => (s == null ? null : [...s]);
export const Reverse = (s) => {
	if (s != null) s.reverse();
};
export const Equal = (a, b) => equal(arr(a), arr(b));
export const Sort = (s) => {
	if (s != null) s.sort((a, b) => (a < b ? -1 : a > b ? 1 : 0));
};
export const SortFunc = (s, cmp) => {
	if (s != null) s.sort(cmp);
};
export const SortStableFunc = SortFunc;
export const Max = (s) => Math.max(...s);
export const Min = (s) => Math.min(...s);
