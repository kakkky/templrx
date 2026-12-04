package templrx

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"

	"github.com/kakkky/templrx/runtime"
)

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
// Components inside a slot run on their own.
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
		// Components inside the slot are not rendered by the enclosing
		// component in the browser, so they hydrate on their own.
		if err := templ.GetChildren(ctx).Render(runtime.WithoutBoundary(templ.ClearChildren(ctx)), w); err != nil {
			return err
		}
		_, err := io.WriteString(w, `</templrx-slot>`)
		return err
	})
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
