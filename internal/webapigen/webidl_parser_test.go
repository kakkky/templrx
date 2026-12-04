package main

import (
	"reflect"
	"testing"
)

const sampleIDL = `
// A comment.
[Exposed=Window]
interface MouseEvent : UIEvent {
  constructor(DOMString type, optional MouseEventInit eventInitDict = {});
  readonly attribute long clientX;
  readonly attribute unsigned long long big;
  attribute DOMString? label;
  const unsigned short NONE = 0;
  boolean getModifierState(DOMString keyArg);
  undefined init(optional boolean bubbles = false, any... rest);
  sequence<EventTarget> composedPath();
};
partial interface MouseEvent {
  readonly attribute double pageX;
};
interface mixin Mixed { readonly attribute (DOMString or long) both; };
MouseEvent includes Mixed;
typedef unsigned long Count;
enum Mode { "a", "b" };
dictionary MouseEventInit { long clientX = 0; };
`

func TestParse(t *testing.T) {
	s := newIDLSet()
	if err := s.parse(sampleIDL); err != nil {
		t.Fatal(err)
	}
	s.resolveIncludes()
	m := s.Interfaces["MouseEvent"]
	if m.Parent != "UIEvent" {
		t.Errorf("parent = %q", m.Parent)
	}
	var got []string
	for _, mem := range m.Members {
		got = append(got, mem.Kind+" "+mem.Name)
	}
	want := []string{
		"attribute clientX", "attribute big", "attribute label",
		"operation getModifierState", "operation init", "operation composedPath",
		"attribute pageX", "attribute both",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("members = %v, want %v", got, want)
	}
	if m.Members[1].Type.Name != "unsigned long long" || !m.Members[2].Type.Nullable || m.Members[2].Readonly {
		t.Errorf("types = %+v / %+v", m.Members[1].Type, m.Members[2])
	}
	if args := m.Members[4].Args; len(args) != 2 || !args[0].Optional || !args[1].Variadic {
		t.Errorf("init args = %+v", args)
	}
	if s.Typedefs["Count"].Name != "unsigned long" || !s.Enums["Mode"] {
		t.Errorf("typedef / enum not parsed")
	}
}
