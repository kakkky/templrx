// Package component is the server side of templrx components.
//
// templrx components form a tree of roots and their children. A templrx
// component rendered inside another templrx component is a child, and the
// others are roots. When rendering on the server, a root puts a value that
// marks children into the ctx it renders its contents with, and the templrx
// components inside see it and know they are children. The contents of a Slot
// remove that value with ToRoot, so the templrx components inside become new
// roots.
//
//	templ component
//	├── templrx component              // Root
//	│   ├── templrx component          // Child
//	│   │   └── templrx component      // Child
//	│   └── Slot
//	│       └── templrx component      // Root
//	└── templrx component              // Root
package component

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// childKey is the key of the value in ctx that marks children.
type childKey struct{}

// Component is the server side of a templrx component. It wraps the output in
// a <templrx-component> element.
type Component struct {
	name  string
	props []any
	inner templ.Component
}

// NewComponent creates a templrx component with the name name, the props
// props, and the contents inner.
func NewComponent(name string, props []any, inner templ.Component) *Component {
	return &Component{name: name, props: props, inner: inner}
}

// Name returns the name by which the client side identifies the component.
// templrx.Rerender uses it to choose the targets.
func (b *Component) Name() string {
	return b.name
}

// Element returns the element of this templrx component. An element has only
// the name and the props, and does not render the contents.
// templrx.Rerender uses it to send only the name and the props to the client
// side.
func (b *Component) Element() *Component {
	return &Component{name: b.name, props: b.props, inner: templ.NopComponent}
}

// Render wraps the contents, writing the name and the props for a root, and
// only the name for a child.
func (b *Component) Render(ctx context.Context, w io.Writer) error {
	if ctx.Value(childKey{}) != nil {
		// Child: the props come from the parent, so only the name.
		if _, err := io.WriteString(w, `<templrx-component data-name="`+html.EscapeString(b.name)+`">`); err != nil {
			return err
		}
	} else {
		// Root: also write the props the browser needs to start running it.
		encoded, err := encodeProps(b.props)
		if err != nil {
			return fmt.Errorf("templrx: props of %s: %w", b.name, err)
		}
		if _, err := io.WriteString(w, `<templrx-component data-name="`+html.EscapeString(b.name)+`" data-props='`+encoded+`'>`); err != nil {
			return err
		}
		// templrx components inside the root are its children.
		ctx = context.WithValue(ctx, childKey{}, true)
	}
	if err := b.inner.Render(ctx, w); err != nil {
		return err
	}
	_, err := io.WriteString(w, `</templrx-component>`)
	return err
}

// ToRoot renders c with the templrx components in it turned into roots.
func ToRoot(c templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return c.Render(context.WithValue(ctx, childKey{}, nil), w)
	})
}

// encodeProps encodes props as JSON. The browser parses the value of
// data-props with JSON.parse and passes it to the compiled component.
//
// Compiled code handles props in the same shape as the Go values, so the JSON
// has to keep that shape. encoding/json cannot be used because it changes the
// shape: it renames fields after their json tags and drops unexported ones.
//
// The output goes into data-props='...' as is, without HTML escaping. HTML
// escaping would turn every " of the JSON syntax into &#34; and bloat it.
func encodeProps(v any) (string, error) {
	return encodeValue(reflect.ValueOf(v))
}

func encodeValue(v reflect.Value) (string, error) {
	if !v.IsValid() {
		return "null", nil
	}
	switch v.Kind() {
	case reflect.Bool:
		return strconv.FormatBool(v.Bool()), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(v.Uint(), 10), nil
	case reflect.Float32, reflect.Float64:
		f := v.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			// JSON cannot represent NaN or ±Inf.
			return "null", nil
		}
		// The decimal form with the fewest digits that JSON.parse reads back as the same float64.
		return strconv.FormatFloat(f, 'g', -1, 64), nil
	case reflect.String:
		return quoteString(v.String()), nil
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return "null", nil
		}
		items := make([]string, v.Len())
		for i := range v.Len() {
			item, err := encodeValue(v.Index(i))
			if err != nil {
				return "", err
			}
			items[i] = item
		}
		return fmt.Sprintf("[%s]", strings.Join(items, ",")), nil
	case reflect.Map:
		if v.IsNil() {
			return "null", nil
		}
		keys := v.MapKeys()
		// Go randomizes map iteration order, so sort the keys to keep the output stable.
		slices.SortFunc(keys, func(a, b reflect.Value) int {
			return strings.Compare(fmt.Sprint(a.Interface()), fmt.Sprint(b.Interface()))
		})
		entries := make([]string, len(keys))
		for i, k := range keys {
			value, err := encodeValue(v.MapIndex(k))
			if err != nil {
				return "", err
			}
			// JSON keys are strings, so keys of other types such as int become strings.
			key := quoteString(fmt.Sprint(k.Interface()))
			entries[i] = fmt.Sprintf("%s:%s", key, value)
		}
		return fmt.Sprintf("{%s}", strings.Join(entries, ",")), nil
	case reflect.Struct:
		t := v.Type()
		fields := make([]string, t.NumField())
		for i := range t.NumField() {
			value, err := encodeValue(v.Field(i))
			if err != nil {
				return "", err
			}
			fields[i] = fmt.Sprintf("%s:%s", quoteString(t.Field(i).Name), value)
		}
		return fmt.Sprintf("{%s}", strings.Join(fields, ",")), nil
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return "null", nil
		}
		return encodeValue(v.Elem())
	case reflect.Func:
		if v.IsNil() {
			return "null", nil
		}
		return "", fmt.Errorf("a func prop cannot be sent from the server; render this component inside another templrx component")
	default:
		return "", fmt.Errorf("unsupported prop type %s", v.Type())
	}
}

// quoteString returns s quoted and escaped as encoding/json does. The result
// goes into data-props='...', so it also replaces ', which encoding/json leaves
// as is, with \u0027.
func quoteString(s string) string {
	// Marshal never fails for a string.
	out, _ := json.Marshal(s)
	return strings.ReplaceAll(string(out), "'", `\u0027`)
}
