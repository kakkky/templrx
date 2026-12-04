package templrx

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"
	"github.com/kakkky/hotwire-go/turbo"
)

// pushable is implemented by components that run in the browser once
// `templrx generate` has processed them.
type pushable interface {
	ComponentName() string
}

// Rerender returns a Turbo Stream that sends new props to every instance of
// the component c on the page. The instances re-render in the browser and
// keep their state. c must use templrx.
//
// Answer a form submission with it instead of redirecting:
//
//	if turbo.IsStreamRequest(r) {
//		turbo.StreamHeader(w)
//		templrx.Rerender(components.TodoBoard(vm)).Render(r.Context(), w)
//		return
//	}
//
// Any other way of delivering Turbo Streams works too.
//
// Changing props is the only way the server changes a component: its DOM is
// derived from props and state, so other edits would be undone by the next
// render. To add or remove elements around components, use the Turbo Stream
// actions of github.com/kakkky/hotwire-go/turbo with DOM ids.
func Rerender(c templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		p, ok := c.(pushable)
		if !ok {
			return fmt.Errorf("templrx: Rerender needs a component that uses templrx, got %T (did you run templrx generate?)", c)
		}
		// Only hydrated roots carry props, so nested instances are skipped.
		selector := fmt.Sprintf(`templrx-component[data-name=%q][data-props]`, p.ComponentName())
		stream := turbo.StreamReplace("", turbo.AttrTargets(selector), turbo.AttrMethodMorph())
		return stream.Render(templ.WithChildren(ctx, c), w)
	})
}
