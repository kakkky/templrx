package main

import (
	"strings"
	"testing"
)

func TestPascalEvent(t *testing.T) {
	for event, want := range map[string]string{
		"click":            "Click",
		"dblclick":         "DblClick",
		"pointerdown":      "PointerDown",
		"loadedmetadata":   "LoadedMetadata",
		"canplaythrough":   "CanPlayThrough",
		"webglcontextlost": "WebGLContextLost",
		"beforexrselect":   "BeforeXRSelect",
		"DOMActivate":      "DOMActivate",
		"textInput":        "TextInput",
	} {
		if got := pascalEvent(event); got != want {
			t.Errorf("pascalEvent(%q) = %q, want %q", event, got, want)
		}
	}
}

// Every event that fires at elements must split into known words, so that no
// handler ends up with a name like OnPointerrawupdate.
func TestCollect(t *testing.T) {
	c, err := collect("data")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.handlers) < 100 {
		t.Errorf("only %d handlers", len(c.handlers))
	}
	byFunc := map[string]handler{}
	for _, h := range c.handlers {
		byFunc[h.Func] = h
		if h.Event == strings.ToLower(h.Event) {
			if _, ok := splitWords(h.Event); !ok {
				t.Errorf("event %q does not split into known words", h.Event)
			}
		}
	}
	for fn, iface := range map[string]string{"OnClick": "PointerEvent", "OnInput": "InputEvent", "OnKeyDown": "KeyboardEvent", "OnFocus": "FocusEvent", "OnSubmit": "SubmitEvent"} {
		if byFunc[fn].Interface != iface {
			t.Errorf("%s uses %q, want %q", fn, byFunc[fn].Interface, iface)
		}
	}
	for _, name := range []string{"Event", "EventTarget", "Node", "Element", "HTMLElement", "HTMLInputElement", "PointerEvent", "MouseEvent", "UIEvent"} {
		if !c.inScope[name] {
			t.Errorf("%s is not generated", name)
		}
	}
}
