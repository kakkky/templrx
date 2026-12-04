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

// templ writes the literal HTML of a template through WriteString. The
// runtime's buffer keeps it apart from dynamic output (see WriteStatic).
export function WriteString(w, _index, s) {
	if (w.WriteStatic) w.WriteStatic(s);
	else w.WriteString(s);
	return null;
}
