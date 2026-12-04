package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// elementRoots are generated in addition to the event interfaces, so that an
// event target can be read through its element type:
//
//	in := e.Target().(webapi.HTMLInputElement)
var elementRoots = []string{
	"HTMLElement",
	"HTMLAnchorElement",
	"HTMLButtonElement",
	"HTMLFormElement",
	"HTMLInputElement",
	"HTMLOptionElement",
	"HTMLSelectElement",
	"HTMLTextAreaElement",
}

// handler is one OnXxx function of package templrx.
type handler struct {
	Func      string // OnPointerDown
	Event     string // pointerdown
	Interface string // PointerEvent
}

// collection is what webapigen generates.
type collection struct {
	idl        *idlSet
	interfaces []*idlInterface // in scope, sorted by name
	inScope    map[string]bool
	handlers   []handler // sorted by Func
}

func collect(dataDir string) (*collection, error) {
	s := newIDLSet()
	files, err := filepath.Glob(filepath.Join(dataDir, "idl", "*.idl"))
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		if err := s.parse(string(b)); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
	}
	s.resolveIncludes()

	handlers, err := collectHandlers(filepath.Join(dataDir, "events.json"), s)
	if err != nil {
		return nil, err
	}

	c := &collection{idl: s, inScope: map[string]bool{}, handlers: handlers}
	var add func(name string)
	add = func(name string) {
		iface := s.Interfaces[name]
		if iface == nil || iface.Mixin || c.inScope[name] {
			return
		}
		c.inScope[name] = true
		c.interfaces = append(c.interfaces, iface)
		add(iface.Parent)
	}
	for _, h := range handlers {
		add(h.Interface)
	}
	for _, name := range elementRoots {
		add(name)
	}
	sort.Slice(c.interfaces, func(i, j int) bool { return c.interfaces[i].Name < c.interfaces[j].Name })
	return c, nil
}

type eventEntry struct {
	Type      string `json:"type"`
	Interface string `json:"interface"`
	Targets   []struct {
		Target string `json:"target"`
	} `json:"targets"`
}

// collectHandlers returns one handler per event that fires at elements. When
// an event is listed with several interfaces, the most specific one that
// still derives from Event is used.
func collectHandlers(path string, s *idlSet) ([]handler, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var entries []eventEntry
	if err := json.Unmarshal(b, &entries); err != nil {
		return nil, err
	}
	byEvent := map[string]string{}
	for _, e := range entries {
		if !firesAtElements(e) || !isEvent(s, e.Interface) {
			continue
		}
		if cur, ok := byEvent[e.Type]; !ok || cur == "Event" {
			byEvent[e.Type] = e.Interface
		}
	}
	handlers := make([]handler, 0, len(byEvent))
	seen := map[string]string{}
	for event, iface := range byEvent {
		name := "On" + pascalEvent(event)
		if other, ok := seen[name]; ok {
			return nil, fmt.Errorf("events %q and %q both map to %s", other, event, name)
		}
		seen[name] = event
		handlers = append(handlers, handler{Func: name, Event: event, Interface: iface})
	}
	sort.Slice(handlers, func(i, j int) bool { return handlers[i].Func < handlers[j].Func })
	return handlers, nil
}

func firesAtElements(e eventEntry) bool {
	for _, t := range e.Targets {
		if t.Target == "Element" || t.Target == "Node" || strings.HasSuffix(t.Target, "Element") {
			return true
		}
	}
	return false
}

func isEvent(s *idlSet, name string) bool {
	for name != "" {
		if name == "Event" {
			return true
		}
		iface := s.Interfaces[name]
		if iface == nil {
			return false
		}
		name = iface.Parent
	}
	return false
}

// eventWords splits lowercase event names into words: "pointerdown" becomes
// PointerDown. Event names have no separators, so the words are listed.
var eventWords = []string{
	"abort", "action", "animation", "auto", "aux", "before", "begin", "blur", "can", "cancel",
	"capture", "change", "click", "close", "command", "composition", "content", "context",
	"copy", "creation", "cue", "cut", "data", "dbl", "dismiss", "down", "drag", "drop",
	"duration", "emptied", "encrypted", "end", "ended", "enter", "error", "fenced", "focus",
	"for", "form", "fullscreen", "got", "in", "input", "install", "invalid", "iteration",
	"key", "leave", "load", "loaded", "location", "lost", "match", "menu", "message",
	"metadata", "mouse", "move", "nav", "no", "out", "over", "paste", "pause", "picture",
	"play", "playing", "pointer", "policy", "press", "progress", "prompt", "rate", "raw",
	"repeat", "reset", "resize", "restored", "result", "run", "scroll", "security", "seeked",
	"seeking", "select", "selection", "slot", "stalled", "start", "state", "status", "stream",
	"submit", "suspend", "target", "through", "time", "toggle", "touch", "track",
	"transition", "tree", "unload", "up", "update", "validation", "violation", "visibility",
	"volume", "waiting", "webgl", "wheel", "xr",
}

var wordCase = map[string]string{"webgl": "WebGL", "xr": "XR"}

// pascalEvent turns an event name into the suffix of its OnXxx function.
// Names that already have capitals (DOMActivate, textInput) keep them.
func pascalEvent(event string) string {
	if strings.ToLower(event) != event {
		r := []rune(event)
		r[0] = unicode.ToUpper(r[0])
		return string(r)
	}
	words, ok := splitWords(event)
	if !ok {
		return strings.ToUpper(event[:1]) + event[1:]
	}
	var b strings.Builder
	for _, w := range words {
		if c, ok := wordCase[w]; ok {
			b.WriteString(c)
		} else {
			b.WriteString(strings.ToUpper(w[:1]) + w[1:])
		}
	}
	return b.String()
}

// splitWords splits s into the fewest words from eventWords.
func splitWords(s string) ([]string, bool) {
	known := map[string]bool{}
	for _, w := range eventWords {
		known[w] = true
	}
	best := make([][]string, len(s)+1)
	best[0] = []string{}
	for i := 1; i <= len(s); i++ {
		for j := 0; j < i; j++ {
			if best[j] == nil || !known[s[j:i]] {
				continue
			}
			if best[i] == nil || len(best[j])+1 < len(best[i]) {
				best[i] = append(append([]string{}, best[j]...), s[j:i])
			}
		}
	}
	return best[len(s)], best[len(s)] != nil
}
