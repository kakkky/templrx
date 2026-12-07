package event_test

import (
	"maps"
	"testing"

	"github.com/a-h/templ"

	"github.com/kakkky/templrx/internal/event"
)

func TestAttr(t *testing.T) {
	tests := []struct {
		name      string
		eventName string
		want      templ.Attributes
	}{
		{
			name:      "data-rx-on- followed by the event name",
			eventName: "click",
			want:      templ.Attributes{"data-rx-on-click": ""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := event.Attr(tt.eventName); !maps.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
