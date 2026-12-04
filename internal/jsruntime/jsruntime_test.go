package jsruntime

import "testing"

func TestShimsModule(t *testing.T) {
	_, exports, ok := Shims{}.Module("github.com/kakkky/templrx")
	if !ok {
		t.Fatal("templrx shim missing")
	}
	for _, name := range []string{"OnClick", "NewSlot", "Slot", "SlotKey"} {
		if !exports[name] {
			t.Errorf("%s must be available in browser components", name)
		}
	}
	// Server-only APIs must be rejected by the compiler.
	for _, name := range []string{"Frame", "Lazy", "Head", "Respond", "Rerender", "Append", "Prepend", "Replace", "Remove"} {
		if exports[name] {
			t.Errorf("%s must not be available in browser components", name)
		}
	}
	if _, _, ok := (Shims{}).Module("net/http"); ok {
		t.Error("net/http must not be supported")
	}
}
