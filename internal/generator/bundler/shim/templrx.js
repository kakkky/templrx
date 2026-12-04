// Shim of github.com/kakkky/templrx for compiled components. State and
// Persist are compiled to calls into the core directly.

import { eventAttrs } from "templrx";
import { EscapeString } from "templrx:shim/templ";

export const OnClick = (h) => eventAttrs("click", h);
export const OnDblClick = (h) => eventAttrs("dblclick", h);
export const OnInput = (h) => eventAttrs("input", h);
export const OnChange = (h) => eventAttrs("change", h);
export const OnSubmit = (h) => eventAttrs("submit", h);
export const OnKeyDown = (h) => eventAttrs("keydown", h);
export const OnKeyUp = (h) => eventAttrs("keyup", h);
export const OnFocus = (h) => eventAttrs("focusin", h);
export const OnBlur = (h) => eventAttrs("focusout", h);

export const NewSlot = (id) => ({ id });

// In the browser a slot is only its box: its contents belong to the server and
// are left alone when the enclosing component re-renders.
export const Slot = (s) => ({
	Render: (ctx, w) => (w.WriteString(`<templrx-slot id="${EscapeString(s.id)}"></templrx-slot>`), null),
});

export const SlotKey = (s, key) => new Map([["id", `${s.id}-${key}`]]);
