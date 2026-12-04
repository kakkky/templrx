// Shim of package unicode/utf8 for compiled components.

export const RuneCountInString = (s) => Array.from(s).length;
export const RuneLen = (r) => new TextEncoder().encode(String.fromCodePoint(r)).length;
