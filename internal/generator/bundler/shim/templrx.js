// Shim of github.com/kakkky/templrx for compiled components. State,
// PersistedState, and the OnXxx event handlers are compiled to calls into the
// core ("templrx") directly.

import { keyed } from "templrx";
import { EscapeString } from "templrx:shim/templ";

// On the client side a Slot is only its element: its contents belong to the
// server and are left alone when the templrx component re-renders.
export const NewSlot = (id) => ({
	Render: (ctx, w) => (w.WriteString(`<templrx-slot id="${EscapeString(id)}"></templrx-slot>`), null),
	Key: (key) => new Map([["id", `${id}-${key}`]]),
});

export const Keyed = keyed;
