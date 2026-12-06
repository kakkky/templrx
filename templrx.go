package templrx

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/kakkky/hotwire-go/turbo"

	"github.com/kakkky/templrx/internal/component"
)

// Head loads the templrx bundle. Put it inside <head> of your layout:
//
//	<head>
//		@templrx.Head("/templrx.gen.js")
//	</head>
//
// src is the URL where templrx.gen.js is served. `templrx generate` writes
// templrx.gen.js to the directory given by --out (the module root by default),
// so pass the URL that serves that file.
func Head(src string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		// Turbo settings. Both apply when a form submission redirects back to
		// the same page (a page refresh).
		//   - turbo-refresh-method=morph: by default the whole <body> is
		//     replaced and every <templrx-component> is recreated, so components
		//     hydrate again from data-props and lose the values of their State.
		//     Morphing applies only the differences and keeps the existing
		//     elements, so components keep running with their state.
		//   - turbo-refresh-scroll=preserve: together with morphing, makes the
		//     page after a submission look updated in place rather than
		//     reloaded. Without it, the page scrolls back to the top.
		for _, c := range []templ.Component{turbo.MetaRefreshMethodMorph(), turbo.MetaRefreshScrollPreserve()} {
			if err := c.Render(ctx, w); err != nil {
				return err
			}
		}
		// templrx elements only mark the boundaries of components, so keep them
		// out of the layout.
		style := `<style>templrx-component,templrx-external-component,templrx-slot{display:contents}</style>`
		script := `<script type="module" src="` + templ.EscapeString(src) + `"></script>`
		_, err := io.WriteString(w, style+script)
		return err
	})
}

// State declares a piece of component state and returns its initial value.
//
// A templ component that calls State becomes a templrx component and is
// treated as a component that runs on the client side. `templrx generate`
// compiles the Go code in the component to JavaScript, and the component is
// hydrated and runs in the browser.
//
// Assigning to the returned variable re-renders the component in the browser:
//
//	{{ n := templrx.State(0) }}
//	<button { templrx.OnClick(func() { n++ })... }>{ n }</button>
//
// State must be called at the top level of a component body (not inside if,
// for, or a closure).
func State[T any](initial T) T {
	return initial
}

// PersistedState declares a piece of component state and returns its initial
// value. The value is stored under key in the browser's localStorage, so it
// survives navigation, reloads, and closing the tab. Without a stored value, it
// starts from initial.
//
// A templ component that calls PersistedState becomes a templrx component and
// is treated as a component that runs on the client side. `templrx generate`
// compiles the Go code in the component to JavaScript, and the component is
// hydrated and runs in the browser.
//
// Assigning to the returned variable re-renders the component in the browser:
//
//	{{ v := templrx.PersistedState("key", "a") }}
//	<button { templrx.OnClick(func() { v = "b" })... }>{ v }</button>
//
// PersistedState must be called at the top level of a component body (not
// inside if, for, or a closure).
//
// key must not overlap with the key of another PersistedState.
//
// The value is stored in localStorage as JSON, so it must survive a JSON round
// trip: no functions, channels, or interfaces, and map keys must be strings or
// integers.
//
// The server always renders initial, so the stored value appears once the
// component hydrates.
func PersistedState[T any](key string, initial T) T {
	return initial
}

// Impl makes the templ component that calls it an external component. An
// external component is implemented in TypeScript: on the client side, the
// TypeScript implementation at src is mounted on the element of the templ
// component and makes its contents. src is relative to the .templ file:
//
//	templ Chart(values []int) {
//		{{ templrx.Impl("./chart.ts") }}
//	}
//
//	// chart.ts
//	export default defineExternal<Chart>((host, props) => {
//		// draw a chart of props.values in host (the element of Chart)
//	})
//
// The arguments of the templ component become the props, and the TypeScript
// implementation receives them by name (props.values). An external component
// can take funcs only as a child of a templrx component. As a root, its props
// are sent from the server, so they are limited to values that can be JSON.
//
// The TypeScript implementation makes the contents, so the templ component
// can have nothing other than Impl (no elements, children, State, OnClick, and
// so on).
func Impl(src string) {}

// ComponentKey is the type of the keys of Keyed. Keys are compared by value on
// the client side, so they are limited to integers and strings, for which that
// gives the same result as Go's ==.
type ComponentKey interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~string
}

// Keyed gives a key to a templrx component listed inside another templrx
// component. When the list is reordered, or items are added or removed in the
// middle, each state stays with its item:
//
//	for _, id := range ids {
//		@templrx.Keyed(id, Item(id))
//	}
//
// Without keys, states are carried over by position, so when the order
// changes, an item shows the state of another one. key must be unique within
// the same parent.
func Keyed[K ComponentKey](key K, c templ.Component) templ.Component {
	return c
}

// SlotKey is the type of the keys of a Slot. A key becomes part of the id of an
// element in the Slot, so keys are limited to integers and strings, which can
// be used in an id as is.
type SlotKey interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~string
}

// Slot is a hole left in a component, into which the server puts the contents.
// Only the server decides the contents, and it can add, replace, and remove
// their elements one by one. When placed in a templrx component, the contents
// are not affected by changes on the client side, such as re-renders of the
// templrx component.
//
// The component that places the Slot and the server code that returns updates
// of the contents need a Slot with the same id and key type, so it is best to
// define it once as a package variable and share it:
//
//	var List = templrx.NewSlot[int]("list")
//
// K is the type of the keys that identify the elements in the Slot (see Key).
type Slot[K SlotKey] struct {
	id string
}

// NewSlot defines a Slot. id must be unique on the page.
func NewSlot[K SlotKey](id string) Slot[K] {
	return Slot[K]{id: id}
}

// Render places the Slot. Pass the contents as children:
//
//	<ul>
//		@List {
//			for _, id := range ids {
//				<li { List.Key(id)... }>{ id }</li>
//			}
//		}
//	</ul>
//
// The server renders the contents. They stay as they are when the templrx
// component containing the Slot re-renders, and only [Append], [Prepend],
// [Replace], and [Remove] returned by the server change them.
//
// A templrx component placed in a Slot is hydrated as a root.
func (s Slot[K]) Render(ctx context.Context, w io.Writer) error {
	if _, err := io.WriteString(w, `<templrx-slot id="`+templ.EscapeString(s.id)+`">`); err != nil {
		return err
	}
	if err := component.ToRoot(templ.GetChildren(ctx)).Render(templ.ClearChildren(ctx), w); err != nil {
		return err
	}
	_, err := io.WriteString(w, `</templrx-slot>`)
	return err
}

// Key returns the attribute to put on an element in the Slot. An element with
// it can be changed with [Replace] and [Remove] by key:
//
//	<li { List.Key(id)... }>
//
// key must be unique within the Slot.
func (s Slot[K]) Key(key K) templ.Attributes {
	return templ.Attributes{"id": s.keyID(key)}
}

func (s Slot[K]) keyID(key K) string {
	return fmt.Sprintf("%s-%v", s.id, key)
}

// Action is an operation that the server sends to the page with Respond.
type Action struct {
	render func(ctx context.Context, w io.Writer) error
}

// Respond answers a form submission with Actions instead of a new page. The
// client side applies them in place, and templrx components keep their state:
//
//	templrx.Respond(w, r,
//		templrx.Append(slot, c1),
//		templrx.Rerender(c2),
//	)
//
// A request not sent by templrx.gen.js (such as when JavaScript is disabled)
// gets no Actions, and is redirected with 303 to the path and query of its
// Referer, or to / when it has no Referer.
//
// templrx.gen.js receives Actions only for form submissions other than GET, so
// Respond always redirects in a GET handler.
func Respond(w http.ResponseWriter, r *http.Request, actions ...Action) error {
	if !turbo.IsStreamRequest(r) {
		location := "/"
		// Use only the path and query, not the host, so that the redirect never
		// goes to another origin. The host is not compared because behind a
		// reverse proxy, r.Host can differ from the host the browser sees. A path
		// starting with // is excluded because Location reads it as a URL with a
		// host (//evil.example/...).
		if u, err := url.Parse(r.Referer()); err == nil && (u.Scheme == "http" || u.Scheme == "https") && !strings.HasPrefix(u.Path, "//") {
			location = u.RequestURI()
		}
		http.Redirect(w, r, location, http.StatusSeeOther)
		return nil
	}
	// Render everything before writing, so that an error halfway does not
	// leave a half-written response.
	var buf bytes.Buffer
	for _, a := range actions {
		if err := a.render(r.Context(), &buf); err != nil {
			return err
		}
	}
	turbo.StreamHeader(w)
	_, err := buf.WriteTo(w)
	return err
}

// Append adds c at the end of the Slot s.
func Append[K SlotKey](s Slot[K], c templ.Component) Action {
	return Action{render: func(ctx context.Context, w io.Writer) error {
		return turbo.StreamAppend(s.id).Render(templ.WithChildren(ctx, c), w)
	}}
}

// Prepend adds c at the beginning of the Slot s.
func Prepend[K SlotKey](s Slot[K], c templ.Component) Action {
	return Action{render: func(ctx context.Context, w io.Writer) error {
		return turbo.StreamPrepend(s.id).Render(templ.WithChildren(ctx, c), w)
	}}
}

// Replace replaces the element with key in the Slot s with c. Put [Slot.Key]
// with the same key on c too, so that Replace and Remove can target it again
// later.
func Replace[K SlotKey](s Slot[K], key K, c templ.Component) Action {
	return Action{render: func(ctx context.Context, w io.Writer) error {
		return turbo.StreamReplace(s.keyID(key)).Render(templ.WithChildren(ctx, c), w)
	}}
}

// Remove removes the element with key from the Slot s.
func Remove[K SlotKey](s Slot[K], key K) Action {
	return Action{render: turbo.StreamRemove(s.keyID(key)).Render}
}

// Rerender re-renders every root of the templrx component c on the page with
// the given c. State is not reset and keeps its values, and the contents of
// Slots are not affected either.
//
// c must be a templrx component.
func Rerender(c templ.Component) Action {
	return Action{render: func(ctx context.Context, w io.Writer) error {
		templrxComponent, ok := c.(*component.Component)
		if !ok {
			return fmt.Errorf("templrx: Rerender needs a templrx component, got %T (did you run templrx generate?)", c)
		}
		// The client side re-renders by itself from the name and the props it
		// receives, so the contents are not sent. Only roots have data-props.
		rootSelector := fmt.Sprintf(`templrx-component[data-name=%q][data-props]`, templrxComponent.Name())
		// rerender is a Turbo Streams custom action that templrx.gen.js
		// registers.
		stream := turbo.StreamCustomAction("rerender", "", turbo.AttrTargets(rootSelector))
		return stream.Render(templ.WithChildren(ctx, templrxComponent.Element()), w)
	}}
}
