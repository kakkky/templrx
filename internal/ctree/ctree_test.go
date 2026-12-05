package ctree_test

import (
	"context"
	"io"
	"testing"

	"github.com/a-h/templ"

	"github.com/kakkky/templrx/internal/ctree"
)

func TestIsChildComponent(t *testing.T) {
	tests := []struct {
		name string
		ctx  func(t *testing.T) context.Context
		want bool
	}{
		{
			name: "outside of any root",
			ctx:  func(t *testing.T) context.Context { return t.Context() },
			want: false,
		},
		{
			name: "inside a root",
			ctx: func(t *testing.T) context.Context {
				// The value that marks children cannot be set from outside the
				// package, so take the ctx a component rendered by
				// ToChildComponent receives.
				var inner context.Context
				c := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
					inner = ctx
					return nil
				})
				if err := ctree.ToChildComponent(c).Render(t.Context(), io.Discard); err != nil {
					t.Fatal(err)
				}
				return inner
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ctree.IsChildComponent(tt.ctx(t)); got != tt.want {
				t.Errorf("IsChildComponent = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToChildComponent(t *testing.T) {
	var isChild bool
	c := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		isChild = ctree.IsChildComponent(ctx)
		return nil
	})
	if err := ctree.ToChildComponent(c).Render(t.Context(), io.Discard); err != nil {
		t.Fatal(err)
	}
	if !isChild {
		t.Error("component rendered by ToChildComponent is a root, want a child")
	}
}

func TestToRootComponent(t *testing.T) {
	var isChild bool
	c := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		isChild = ctree.IsChildComponent(ctx)
		return nil
	})
	// Even inside a root (where a Slot is placed), the contents become roots.
	if err := ctree.ToChildComponent(ctree.ToRootComponent(c)).Render(t.Context(), io.Discard); err != nil {
		t.Fatal(err)
	}
	if isChild {
		t.Error("component rendered by ToRootComponent is a child, want a root")
	}
}
