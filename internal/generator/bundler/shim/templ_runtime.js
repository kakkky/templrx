// Shim of github.com/a-h/templ/runtime for compiled components.

export function GeneratedTemplate(f) {
	return { Render: (ctx, w) => f({ Writer: w, Context: ctx }) };
}

export function GetBuffer(w) {
	return [w, true];
}

export function ReleaseBuffer() {
	return null;
}

export function WriteString(w, _index, s) {
	w.WriteString(s);
	return null;
}
