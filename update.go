package templrx

import (
	"bytes"
	"context"
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	"github.com/kakkky/hotwire-go/turbo"
)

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
