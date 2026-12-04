// Shim of github.com/a-h/templ for compiled components. Only the parts that
// templ's generated code and typical components use are implemented.

import { formatValue } from "templrx:shim/fmt";

const escapes = { "<": "&lt;", ">": "&gt;", "&": "&amp;", "'": "&#39;", '"': "&#34;" };

export function EscapeString(s) {
	return String(s).replace(/[<>&'"]/g, (c) => escapes[c]);
}

export function InitializeContext(ctx) {
	return ctx;
}

export function GetChildren(ctx) {
	return ctx.children ?? NopComponent;
}

export function ClearChildren(ctx) {
	return { __proto__: ctx, children: null };
}

export function WithChildren(ctx, children) {
	return { __proto__: ctx, children };
}

export const NopComponent = { Render: () => null };

export function ComponentFunc(f) {
	return { Render: (ctx, w) => f(ctx, w) };
}

export function Raw(html) {
	return { Render: (ctx, w) => (w.WriteString(String(html)), null) };
}

function firstError(errs) {
	return errs.find((e) => e != null) ?? null;
}

export function JoinStringErrs(s, ...errs) {
	return [formatValue(s), firstError(errs)];
}

export function ResolveAttributeValue(v, ...errs) {
	const err = firstError(errs);
	if (err != null) return ["", err];
	return [EscapeString(formatValue(v)), null];
}

export function KV(key, value) {
	return { Key: key, Value: value };
}

export function Bool(v) {
	return v;
}

const safeProtocols = ["http", "https", "mailto", "tel", "ftp", "ftps"];

export function URL(s) {
	const i = s.indexOf(":");
	if (i >= 0 && !s.slice(0, i).includes("/") && !safeProtocols.includes(s.slice(0, i).toLowerCase())) {
		return "about:invalid#TemplFailedSanitizationURL";
	}
	return s;
}

export function JoinURLErrs(s, ...errs) {
	return [URL(s), firstError(errs)];
}

function attrItems(attrs) {
	if (attrs == null) return [];
	if (attrs instanceof Map) {
		return [...attrs.entries()].sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)).map(([Key, Value]) => ({ Key, Value }));
	}
	if (Array.isArray(attrs)) return attrs;
	if (typeof attrs.Items === "function") return attrs.Items();
	return [];
}

export function RenderAttributes(ctx, w, attrs) {
	for (const { Key: key, Value: value } of attrItems(attrs)) {
		if (typeof value === "string") {
			w.WriteString(` ${EscapeString(key)}="${EscapeString(value)}"`);
		} else if (typeof value === "boolean") {
			if (value) w.WriteString(` ${EscapeString(key)}`);
		} else if (typeof value === "number") {
			w.WriteString(` ${EscapeString(key)}="${EscapeString(formatValue(value))}"`);
		} else if (typeof value === "function") {
			if (value()) w.WriteString(` ${EscapeString(key)}`);
		} else if (value != null && "Key" in value && "Value" in value) {
			if (typeof value.Key === "boolean") {
				if (value.Key && value.Value) w.WriteString(` ${EscapeString(key)}`);
			} else if (value.Value) {
				w.WriteString(` ${EscapeString(key)}="${EscapeString(value.Key)}"`);
			}
		}
	}
	return null;
}

// CSS classes

function addClasses(out, item) {
	if (item == null) return;
	if (typeof item === "string") {
		out.push([item, true]);
	} else if (Array.isArray(item)) {
		item.forEach((x) => addClasses(out, x));
	} else if (item instanceof Map) {
		[...item.keys()].sort().forEach((k) => out.push([k, item.get(k)]));
	} else if (item.$classes) {
		item.$classes.forEach((x) => addClasses(out, x));
	} else if ("Key" in item && "Value" in item) {
		out.push([typeof item.Key === "string" ? item.Key : item.Key.ClassName(), item.Value]);
	} else if (typeof item.ClassName === "function") {
		out.push([item.ClassName(), true]);
	}
}

export function CSSClasses(classes) {
	return {
		$classes: classes ?? [],
		String() {
			const items = [];
			addClasses(items, this.$classes);
			const enabled = new Map();
			for (const [name, on] of items) enabled.set(name, on);
			const seen = new Set();
			const names = [];
			for (const [name] of items) {
				if (!enabled.get(name) || seen.has(name)) continue;
				seen.add(name);
				names.push(name);
			}
			return names.join(" ");
		},
	};
}

export function Classes(...classes) {
	return CSSClasses(classes);
}

// templ `css` components are not supported in browser components; plain
// class strings are rendered through CSSClasses.
export function RenderCSSItems() {
	return null;
}

export const Attributes = (m) => m;
