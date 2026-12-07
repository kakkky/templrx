// Shim of github.com/a-h/templ/runtime for compiled components.

import { EscapeString, RenderAttributes as renderAttributes, URL } from "templrx:shim/templ";
import { formatValue } from "templrx:shim/fmt";


export function GeneratedTemplate(f) {
	return { Render: (ctx, w) => f({ Writer: w, Context: ctx }) };
}

export function GetBuffer(w) {
	return [w, true];
}

export function ReleaseBuffer() {
	return null;
}

// templ writes the literal HTML of a template through WriteString. The
// runtime's buffer keeps it apart from dynamic output (see WriteStatic).
export function WriteString(w, _index, s) {
	if (w.WriteStatic) w.WriteStatic(s);
	else w.WriteString(s);
	return null;
}

export function RenderAttributes(ctx, w, _scriptWriter, _elementName, attrs) {
	return renderAttributes(ctx, w, attrs);
}

function firstError(errs) {
	return errs.find((e) => e != null) ?? null;
}

// NewAttributeExpression is the value of an attribute written as
// name={ value }.
export function NewAttributeExpression(v, ...errs) {
	const resolve = (f) => {
		const err = firstError(errs);
		if (err != null) return ["", err];
		return [EscapeString(f(formatValue(v))), null];
	};
	return {
		Resolve: () => resolve((s) => s),
		ResolveURL: () => resolve(URL),
		ResolveSrcset: () => resolve((s) => s.split(",").map((c) => {
			const [url, ...rest] = c.trim().split(/\s+/);
			return [URL(url), ...rest].join(" ");
		}).join(", ")),
	};
}
