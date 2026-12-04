// Shim of github.com/kakkky/templrx for compiled components. State, Persist,
// and the OnXxx event handlers are compiled to calls into the core ("templrx")
// directly.

import { keyed } from "templrx";
import { EscapeString } from "templrx:shim/templ";

export const NewSlot = (id) => ({ id });

// In the browser a slot is only its box: its contents belong to the server and
// are left alone when the enclosing component re-renders.
export const Slot = (s) => ({
	Render: (ctx, w) => (w.WriteString(`<templrx-slot id="${EscapeString(s.id)}"></templrx-slot>`), null),
});

export const SlotKey = (s, key) => new Map([["id", `${s.id}-${key}`]]);

export const Keyed = keyed;
