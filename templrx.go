package templrx

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"
	"github.com/kakkky/hotwire-go/turbo"

	"github.com/kakkky/templrx/internal/ctree"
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
		style := `<style>templrx-component,templrx-external,templrx-slot{display:contents}</style>`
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
//	{{ count := templrx.State(0) }}
//	<button { templrx.OnClick(func() { count++ })... }>{ count }</button>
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
//	{{ theme := templrx.PersistedState("theme", "light") }}
//	<button { templrx.OnClick(func() { theme = "dark" })... }>{ theme }</button>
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
//	for _, t := range todos {
//		@templrx.Keyed(t.ID, TodoItem(t))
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
//	var TodoList = templrx.NewSlot[int]("todo-list")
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
//		@TodoList {
//			for _, t := range todos {
//				<li { TodoList.Key(t.ID)... }>{ t.Title }</li>
//			}
//		}
//	</ul>
//
// The server renders the contents. They stay as they are when the templrx
// component containing the Slot re-renders, and only templrx.Append,
// templrx.Prepend, templrx.Replace, and templrx.Remove returned by the server
// change them.
//
// A templrx component placed in a Slot is hydrated as a root.
func (s Slot[K]) Render(ctx context.Context, w io.Writer) error {
	if _, err := io.WriteString(w, `<templrx-slot id="`+templ.EscapeString(s.id)+`">`); err != nil {
		return err
	}
	if err := ctree.ToRootComponent(templ.GetChildren(ctx)).Render(templ.ClearChildren(ctx), w); err != nil {
		return err
	}
	_, err := io.WriteString(w, `</templrx-slot>`)
	return err
}

// Key returns the attribute to put on an element in the Slot. An element with
// it can be changed with templrx.Replace and templrx.Remove by key:
//
//	<li { TodoList.Key(t.ID)... }>
//
// key must be unique within the Slot.
func (s Slot[K]) Key(key K) templ.Attributes {
	return templ.Attributes{"id": fmt.Sprintf("%s-%v", s.id, key)}
}
