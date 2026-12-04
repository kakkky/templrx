// Shim of github.com/kakkky/templrx for compiled components. State and
// Persist are compiled to calls into the core directly.

import { eventAttrs } from "templrx";

export const OnClick = (h) => eventAttrs("click", h);
export const OnDblClick = (h) => eventAttrs("dblclick", h);
export const OnInput = (h) => eventAttrs("input", h);
export const OnChange = (h) => eventAttrs("change", h);
export const OnSubmit = (h) => eventAttrs("submit", h);
export const OnKeyDown = (h) => eventAttrs("keydown", h);
export const OnKeyUp = (h) => eventAttrs("keyup", h);
export const OnFocus = (h) => eventAttrs("focusin", h);
export const OnBlur = (h) => eventAttrs("focusout", h);
