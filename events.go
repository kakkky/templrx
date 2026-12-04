package templrx

import (
	"github.com/a-h/templ"

	"github.com/kakkky/templrx/dom"
)

// Event binders are spread into an element's attributes:
//
//	<button { templrx.OnClick(func() { open = !open })... }>Toggle</button>
//
// Each binder accepts either a function without arguments or one that takes
// the typed event. The browser re-renders the component after the handler runs.
//
// TODO: generate these from WebIDL instead of writing them by hand.

func OnClick[F func() | func(dom.MouseEvent)](handler F) templ.Attributes {
	return eventAttr("click")
}

func OnDblClick[F func() | func(dom.MouseEvent)](handler F) templ.Attributes {
	return eventAttr("dblclick")
}

func OnInput[F func() | func(dom.InputEvent)](handler F) templ.Attributes {
	return eventAttr("input")
}

func OnChange[F func() | func(dom.InputEvent)](handler F) templ.Attributes {
	return eventAttr("change")
}

func OnSubmit[F func() | func(dom.SubmitEvent)](handler F) templ.Attributes {
	return eventAttr("submit")
}

func OnKeyDown[F func() | func(dom.KeyboardEvent)](handler F) templ.Attributes {
	return eventAttr("keydown")
}

func OnKeyUp[F func() | func(dom.KeyboardEvent)](handler F) templ.Attributes {
	return eventAttr("keyup")
}

func OnFocus[F func() | func(dom.FocusEvent)](handler F) templ.Attributes {
	return eventAttr("focusin")
}

func OnBlur[F func() | func(dom.FocusEvent)](handler F) templ.Attributes {
	return eventAttr("focusout")
}

// The browser runtime fills in the handler id when it hydrates the component.
func eventAttr(name string) templ.Attributes {
	return templ.Attributes{"data-rx-on-" + name: ""}
}
