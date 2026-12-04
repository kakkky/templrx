package jsruntime

import "testing"

func TestShimsModule(t *testing.T) {
	_, exports, ok := Shims{}.Module("github.com/kakkky/templrx")
	if !ok {
		t.Fatal("templrx shim missing")
	}
	if !exports["OnClick"] {
		t.Error("OnClick must be available in browser components")
	}
	// Server-only APIs must be rejected by the compiler.
	for _, name := range []string{"Frame", "Lazy", "Subscribe", "Head", "NewHub"} {
		if exports[name] {
			t.Errorf("%s must not be available in browser components", name)
		}
	}
	if _, _, ok := (Shims{}).Module("net/http"); ok {
		t.Error("net/http must not be supported")
	}
}
