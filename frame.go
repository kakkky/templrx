package templrx

import (
	"github.com/a-h/templ"
	"github.com/kakkky/hotwire-go/turbo"
)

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

// Lazy loads src when the region scrolls into view and shows the Frame with
// the same id from the response in its place. The children are shown until
// then.
//
//	@templrx.Lazy("stats", "/stats") {
//		<p>Loading…</p>
//	}
//
// The page at src must contain @templrx.Frame(id).
func Lazy(id, src string) templ.Component {
	return turbo.Frame(id, turbo.AttrSrc(src), turbo.AttrLoadingLazy())
}
