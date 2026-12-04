package templrx

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/a-h/templ"
	"github.com/kakkky/hotwire-go/turbo"

	"github.com/kakkky/templrx/runtime"
)

// State declares a piece of component state and returns its initial value.
//
// Assigning to the returned variable re-renders the component in the browser:
//
//	{{ count := templrx.State(0) }}
//	<button { templrx.OnClick(func() { count++ })... }>{ count }</button>
//
// State must be called at the top level of a component body (not inside if,
// for, or a closure).
func State[T any](initial T) T {
	return initial
}

// Persist is like State, but the value is kept in the browser tab's
// sessionStorage: it survives page navigation and reloads in the same tab, and
// starts from initial in a new tab.
//
// The value must survive a JSON round trip: no functions, channels, or
// interfaces, and map keys must be strings or integers. The server always
// renders the initial value, so the stored value appears once the component
// hydrates.
func Persist[T any](initial T) T {
	return initial
}

// Event handlers (OnClick, OnInput, ... one per DOM event) are generated in
// event_handler_gen.go. Spread one into an element's attributes:
//
//	<button { templrx.OnClick(func() { open = !open })... }>Toggle</button>
//
// Each accepts either a function without arguments or one that takes the
// typed event from package webapi. The browser re-renders the component
// after the handler runs.

// The server renders the same handler attribute as the browser, so that the
// browser's first render (hydration) finds the server's markup unchanged. The
// attribute only marks the element; the handler is found by the order of the
// elements its component rendered.
func eventAttr(name string) templ.Attributes {
	if a, ok := eventAttrCache.Load(name); ok {
		return a.(templ.Attributes)
	}
	a := templ.Attributes{"data-rx-on-" + name: ""}
	eventAttrCache.Store(name, a)
	return a
}

// eventAttrCache holds one read-only attribute map per event.
var eventAttrCache sync.Map

// External declares a component implemented in TypeScript.
//
//	templ MarkdownEditor(value string, onChange func(doc string)) {
//		@templrx.External("./markdown_editor.ts")
//	}
//
// The arguments of the enclosing templ function become the props of the TS
// implementation. src is relative to the .templ file.
//
// `templrx generate` instruments this call so that it carries the name and the
// props. Without it, only the box and the children are rendered.
func External(src string) templ.Component {
	return runtime.External("", src, true, nil)
}

// Head loads the templrx bundle. Put it inside <head> of your layout:
//
//	<head>
//		@templrx.Head("/static/templrx.gen.js")
//	</head>
//
// src is the URL where templrx.gen.js is served.
func Head(src string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		// A redirect back to the same page is applied with morphing, so
		// components on it keep their state.
		for _, c := range []templ.Component{turbo.MetaRefreshMethodMorph(), turbo.MetaRefreshScrollPreserve()} {
			if err := c.Render(ctx, w); err != nil {
				return err
			}
		}
		_, err := io.WriteString(w, `<style>templrx-component,templrx-external,templrx-slot{display:contents}</style>`+
			`<script type="module" src="`+templ.EscapeString(src)+`"></script>`)
		return err
	})
}

// Frame marks a region of the page that navigates on its own. Links and
// forms inside it load the next page as usual, but only the Frame with the
// same id is taken from the response and swapped in; the rest of the page
// stays as it is.
//
//	@templrx.Frame("comments") {
//		for _, c := range page.Comments { ... }
//		<a href={ nextPageURL }>Older comments</a>
//	}
//
// The server needs no special handling: it renders the full page, and the
// browser picks the Frame out of it.
//
// Frames cannot be placed inside components that run in the browser, because
// the content a Frame loads is not part of the component's Go state. Put the
// component inside the Frame instead.
func Frame(id string) templ.Component {
	return turbo.Frame(id)
}

// LazyFrame loads src when the region scrolls into view and shows the Frame with
// the same id from the response in its place. The children are shown until
// then.
//
//	@templrx.LazyFrame("stats", "/stats") {
//		<p>Loading…</p>
//	}
//
// The page at src must contain @templrx.Frame(id).
// It loads once: content that changes after a form belongs in a component
// (sent with Rerender) or a slot.
func LazyFrame(id, src string) templ.Component {
	return turbo.Frame(id, turbo.AttrSrc(src), turbo.AttrLoadingLazy())
}

// SlotID names a region of the page whose contents belong to the server.
// Define it once and share it between templ and handlers:
//
//	var TodoList = templrx.NewSlot[int]("todo-list")
//
// K is the type of the keys of the elements inside the slot (see SlotKey).
type SlotID[K comparable] struct {
	id string
}

// NewSlot defines a slot. id must be unique on the page.
func NewSlot[K comparable](id string) SlotID[K] {
	return SlotID[K]{id: id}
}

func (s SlotID[K]) keyID(key K) string {
	return fmt.Sprintf("%s-%v", s.id, key)
}

type rerenderKey struct{}

// Slot places the region s. Its children are rendered by the server, and the
// contents stay owned by the server: a component that contains the slot never
// re-renders them, and the server changes them with Append, Prepend, Replace,
// and Remove.
//
//	<ul>
//		@templrx.Slot(TodoList) {
//			{ children... }
//		}
//	</ul>
//
// The contents are the server's, just like the page around components, so
// the same rules apply inside: components in a slot work as they would
// anywhere on the page.
func Slot[K comparable](s SlotID[K]) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		// Rerender only sends props; the slot keeps what the browser has.
		if ctx.Value(rerenderKey{}) != nil {
			_, err := io.WriteString(w, `<templrx-slot id="`+templ.EscapeString(s.id)+`" data-rx-keep></templrx-slot>`)
			return err
		}
		if _, err := io.WriteString(w, `<templrx-slot id="`+templ.EscapeString(s.id)+`">`); err != nil {
			return err
		}
		if err := runtime.ServerOwned(templ.GetChildren(ctx)).Render(templ.ClearChildren(ctx), w); err != nil {
			return err
		}
		_, err := io.WriteString(w, `</templrx-slot>`)
		return err
	})
}

// Keyed renders the component c with a key. A component keeps its state by
// its position among the components its parent renders; with a key it keeps
// it by key instead, so that the state stays with its item when a list is
// reordered, filtered, or added to:
//
//	for _, t := range todos {
//		@templrx.Keyed(t.ID, TodoItem(t))
//	}
//
// key must be unique among the components rendered by the same component. On
// the server c renders as is.
func Keyed[K comparable](key K, c templ.Component) templ.Component {
	return c
}

// SlotKey identifies an element inside the slot s by key, so that Replace and
// Remove can address it. Spread it on the element:
//
//	<li { templrx.SlotKey(TodoList, t.ID)... }>
//
// key must be unique within the slot.
func SlotKey[K comparable](s SlotID[K], key K) templ.Attributes {
	return templ.Attributes{"id": s.keyID(key)}
}

// Update is a change the server sends to the page with Respond.
type Update struct {
	render func(ctx context.Context, buf *bytes.Buffer) error
}

// Respond answers a form submission with updates instead of a new page. The
// browser applies them in place; components keep their state.
//
//	templrx.Respond(w, r,
//		templrx.Append(components.TodoList, components.TodoRow(t)),
//		templrx.Rerender(components.TodoBoard(counts)),
//	)
//
// Requests not made by the templrx runtime (e.g. with JavaScript disabled)
// are redirected back to the page they came from.
func Respond(w http.ResponseWriter, r *http.Request, updates ...Update) error {
	if !turbo.IsStreamRequest(r) {
		back := r.Referer()
		if back == "" {
			back = "/"
		}
		http.Redirect(w, r, back, http.StatusSeeOther)
		return nil
	}
	// Render everything first so that an error does not leave a half-written
	// response.
	var buf bytes.Buffer
	for _, u := range updates {
		if err := u.render(r.Context(), &buf); err != nil {
			return err
		}
	}
	turbo.StreamHeader(w)
	_, err := buf.WriteTo(w)
	return err
}

func stream(action templ.Component, content templ.Component) Update {
	return Update{render: func(ctx context.Context, buf *bytes.Buffer) error {
		if content == nil {
			return action.Render(ctx, buf)
		}
		return action.Render(templ.WithChildren(ctx, content), buf)
	}}
}

// Rerender sends new props to every instance of the component c on the page.
// The instances re-render in the browser and keep their state; slots inside
// them keep their contents. c must use templrx.
func Rerender(c templ.Component) Update {
	return Update{render: func(ctx context.Context, buf *bytes.Buffer) error {
		named, ok := c.(interface{ ComponentName() string })
		if !ok {
			return fmt.Errorf("templrx: Rerender needs a component that uses templrx, got %T (did you run templrx generate?)", c)
		}
		// Only hydrated roots carry props, so nested instances are skipped.
		selector := fmt.Sprintf(`templrx-component[data-name=%q][data-props]`, named.ComponentName())
		action := turbo.StreamReplace("", turbo.AttrTargets(selector), turbo.AttrMethodMorph())
		return action.Render(templ.WithChildren(context.WithValue(ctx, rerenderKey{}, true), c), buf)
	}}
}

// Append adds c at the end of the slot s.
func Append[K comparable](s SlotID[K], c templ.Component) Update {
	return stream(turbo.StreamAppend(s.id), c)
}

// Prepend adds c at the beginning of the slot s.
func Prepend[K comparable](s SlotID[K], c templ.Component) Update {
	return stream(turbo.StreamPrepend(s.id), c)
}

// Replace replaces the element with key in the slot s by c. c should carry
// the same SlotKey to stay addressable.
func Replace[K comparable](s SlotID[K], key K, c templ.Component) Update {
	return stream(turbo.StreamReplace(s.keyID(key)), c)
}

// Remove removes the element with key from the slot s.
func Remove[K comparable](s SlotID[K], key K) Update {
	return stream(turbo.StreamRemove(s.keyID(key)), nil)
}
