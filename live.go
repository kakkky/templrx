package templrx

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/a-h/templ"
	"github.com/kakkky/hotwire-go/turbo"
)

// Hub pushes new props from the server to components open in browsers.
//
// Wire it once:
//
//	hub := templrx.NewHub()
//	mux.Handle(hub.Path(), hub.Handler())
//	handler := hub.Middleware(mux) // pages that call Subscribe need it
//
// Subscribe a page to a channel in templ:
//
//	@templrx.Subscribe(ctx, "todos")
//
// and push from any handler or worker:
//
//	hub.Push(ctx, "todos", components.TodoBoard(vm))
//
// Every instance of the pushed component on subscribed pages re-renders with
// the new props and keeps its state, as if the page had been refreshed.
type Hub struct {
	broker turbo.StreamBroker
}

type HubOption func(*Hub)

// WithStreamBroker replaces the in-process broker, e.g. with a Redis-backed
// one so that pushes reach browsers connected to other server processes:
//
//	templrx.NewHub(templrx.WithStreamBroker(redisbroker.NewStreamBroker(rdb)))
//
// (redisbroker is github.com/kakkky/hotwire-go/turbo/redisbroker.)
func WithStreamBroker(b turbo.StreamBroker) HubOption {
	return func(h *Hub) { h.broker = b }
}

// NewHub returns a Hub backed by an in-process broker unless configured
// otherwise. Build one at start-up and share it.
func NewHub(opts ...HubOption) *Hub {
	h := &Hub{}
	for _, o := range opts {
		o(h)
	}
	if h.broker == nil {
		h.broker = turbo.NewStreamBroker()
	}
	return h
}

// Path is where Handler must be mounted.
func (h *Hub) Path() string {
	return turbo.StreamSSEBroadcastPath
}

// Handler streams pushes to subscribed browsers over server-sent events.
func (h *Hub) Handler() http.Handler {
	return turbo.StreamSSEBroadcastHandler(h.broker)
}

// Middleware identifies the browser session that Subscribe binds its
// subscription to. Wrap every route that renders a page calling Subscribe.
func (h *Hub) Middleware(next http.Handler) http.Handler {
	return turbo.StreamSSEBroadcastMiddleware(next)
}

// pushable is implemented by components that run in the browser once
// `templrx generate` has processed them.
type pushable interface {
	ComponentName() string
}

// Push sends components to every page subscribed to channel. Each component
// must use templrx (so that the browser knows it); every instance of it on
// those pages receives the new props. See Rerender.
func (h *Hub) Push(ctx context.Context, channel string, components ...templ.Component) error {
	contents := make([]turbo.StreamContent, len(components))
	for i, c := range components {
		contents[i] = Rerender(c)
	}
	return turbo.Broadcast(ctx, h.broker, channel, contents...)
}

// Rerender returns a Turbo Stream that sends new props to every instance of
// the component c on the page. The instances re-render in the browser and
// keep their state. c must use templrx.
//
// Changing props is the only way the server changes a component: its DOM is
// derived from props and state, so other edits would be undone by the next
// render. To add or remove elements around components, use the Turbo Stream
// actions of github.com/kakkky/hotwire-go/turbo with DOM ids.
//
// Hub.Push delivers it over server-sent events. It also works as a response
// to a form submission, after turbo.StreamHeader(w).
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

// Subscribe subscribes the page to pushes on channel. ctx is the templ
// context; the request must have gone through Hub.Middleware. Place it
// inside <body>.
//
// Subscribe cannot be used inside components that run in the browser.
func Subscribe(ctx context.Context, channel string) templ.Component {
	return turbo.StreamSSEBroadcastSource(ctx, channel)
}
