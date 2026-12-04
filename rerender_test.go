package templrx_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/kakkky/templrx"
	"github.com/kakkky/templrx/runtime"
)

func TestRerender(t *testing.T) {
	var b strings.Builder
	c := runtime.Boundary("example.com/app.Counter", []any{1}, templ.Raw("<b>1</b>"))
	if err := templrx.Rerender(c).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	want := `<turbo-stream action="replace" targets="templrx-component[data-name=&#34;example.com/app.Counter&#34;][data-props]" method="morph"><template><templrx-component data-name="example.com/app.Counter" data-props="[1]"><b>1</b></templrx-component></template></turbo-stream>`
	if b.String() != want {
		t.Errorf("got  %s\nwant %s", b.String(), want)
	}
}

func TestRerenderRejectsPlainComponents(t *testing.T) {
	err := templrx.Rerender(templ.Raw("<b>plain</b>")).Render(context.Background(), io.Discard)
	if err == nil || !strings.Contains(err.Error(), "Rerender needs a component that uses templrx") {
		t.Fatalf("err = %v", err)
	}
}
