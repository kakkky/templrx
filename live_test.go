package templrx_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/kakkky/hotwire-go/turbo"

	"github.com/kakkky/templrx"
	"github.com/kakkky/templrx/runtime"
)

func TestHubPush(t *testing.T) {
	broker := turbo.NewStreamBroker()
	hub := templrx.NewHub(templrx.WithStreamBroker(broker))
	sub, err := broker.Subscribe(t.Context(), "todos")
	if err != nil {
		t.Fatal(err)
	}
	defer sub.Close()

	counter := runtime.Boundary("example.com/app.Counter", []any{3}, templ.Raw("<b>3</b>"))
	if err := hub.Push(context.Background(), "todos", counter); err != nil {
		t.Fatal(err)
	}

	select {
	case got := <-sub.PayloadCh:
		for _, want := range []string{
			`<turbo-stream action="replace"`,
			`method="morph"`,
			`targets="templrx-component[data-name=&#34;example.com/app.Counter&#34;][data-props]"`,
			`<template><templrx-component data-name="example.com/app.Counter" data-props="[3]"><b>3</b></templrx-component></template>`,
		} {
			if !strings.Contains(string(got), want) {
				t.Errorf("payload does not contain %q\n%s", want, got)
			}
		}
	case <-time.After(time.Second):
		t.Fatal("no payload")
	}
}

func TestHubPushRejectsPlainComponents(t *testing.T) {
	hub := templrx.NewHub()
	err := hub.Push(context.Background(), "todos", templ.Raw("<b>plain</b>"))
	if err == nil || !strings.Contains(err.Error(), "needs a component that uses templrx") {
		t.Fatalf("err = %v", err)
	}
}
