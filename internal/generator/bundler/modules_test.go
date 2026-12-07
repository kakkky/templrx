package bundler

import "testing"

func TestShimsModule(t *testing.T) {
	_, exports, ok := Shims{}.Module("github.com/kakkky/templrx")
	if !ok {
		t.Fatal("templrx shim missing")
	}
	for _, name := range []string{"NewSlot", "Keyed"} {
		if !exports[name] {
			t.Errorf("%s must be available in templrx components", name)
		}
	}
	// Server-only APIs must be rejected by the compiler.
	for _, name := range []string{"Head", "Respond", "Rerender", "Append", "Prepend", "Replace", "Remove"} {
		if exports[name] {
			t.Errorf("%s must not be available in templrx components", name)
		}
	}
	if _, _, ok := (Shims{}).Module("net/http"); ok {
		t.Error("net/http must not be supported")
	}
}
