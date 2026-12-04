package runtime

import (
	"context"
	"fmt"
	"html"
	"io"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ"
)

type parentKey struct{}

// ServerOwned renders c as content that belongs to the server, like the page
// outside of any component (used by templrx.Slot). Components in it are
// rendered the same way as on the page itself.
func ServerOwned(c templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return c.Render(context.WithValue(ctx, parentKey{}, nil), w)
	})
}

// Component marks a templ component that runs in the browser. The outermost
// one writes the component name and its props so that the browser runtime can
// hydrate it. Nested ones are rendered by their parent in the browser, so they
// only write the name.
func Component(name string, props []any, c templ.Component) templ.Component {
	return &component{name: name, props: props, inner: c}
}

type component struct {
	name  string
	props []any
	inner templ.Component
}

// ComponentName returns the name the browser runtime knows the component by.
// templrx.Rerender uses it to address the component.
func (b *component) ComponentName() string {
	return b.name
}

func (b *component) Render(ctx context.Context, w io.Writer) error {
	if ctx.Value(parentKey{}) != nil {
		if _, err := io.WriteString(w, `<templrx-component data-name="`+html.EscapeString(b.name)+`">`); err != nil {
			return err
		}
	} else {
		encoded, err := encodeProps(b.props, false)
		if err != nil {
			return fmt.Errorf("templrx: props of %s: %w", b.name, err)
		}
		if _, err := io.WriteString(w, `<templrx-component data-name="`+html.EscapeString(b.name)+`" data-props='`); err != nil {
			return err
		}
		if _, err := io.WriteString(w, encoded); err != nil {
			return err
		}
		if _, err := io.WriteString(w, `'>`); err != nil {
			return err
		}
		ctx = context.WithValue(ctx, parentKey{}, true)
	}
	if err := b.inner.Render(ctx, w); err != nil {
		return err
	}
	_, err := io.WriteString(w, `</templrx-component>`)
	return err
}

// External renders the box of a component implemented in TypeScript. Its
// children, if any, are rendered inside the box.
//
// hasChildren is decided by `templrx generate` from the call site, because
// templ.GetChildren cannot tell "no children" apart at runtime.
//
// Function props are not encoded: an External placed outside of any templrx
// component cannot call back into Go.
func External(name, src string, hasChildren bool, names []string, values ...any) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		props := make(map[string]any, len(names))
		for i, n := range names {
			props[n] = values[i]
		}
		encoded, err := encodeProps(props, true)
		if err != nil {
			return fmt.Errorf("templrx: props of %s: %w", name, err)
		}
		open := `<templrx-external data-name="` + html.EscapeString(name) + `" data-props='` + encoded + `'`
		if hasChildren {
			open += ` data-children`
		}
		if _, err := io.WriteString(w, open+`>`); err != nil {
			return err
		}
		if hasChildren {
			if err := templ.GetChildren(ctx).Render(templ.ClearChildren(ctx), w); err != nil {
				return err
			}
		}
		_, err = io.WriteString(w, `</templrx-external>`)
		return err
	})
}

// encodeProps encodes Go values into the JSON shape the compiled components
// expect. It differs from encoding/json on purpose: struct fields keep their Go
// names (json tags are ignored) because compiled code accesses them by name.
//
// The result goes into a single-quoted attribute as is: strings escape ', <,
// > and & as \u0027, \u003c, \u003e and \u0026, so the JSON contains none of
// them and needs no HTML escaping (which turned every " into &#34;).
func encodeProps(v any, skipFuncs bool) (string, error) {
	var b strings.Builder
	if err := encodeValue(&b, reflect.ValueOf(v), skipFuncs); err != nil {
		return "", err
	}
	return b.String(), nil
}

func encodeValue(b *strings.Builder, v reflect.Value, skipFuncs bool) error {
	if !v.IsValid() {
		b.WriteString("null")
		return nil
	}
	switch v.Kind() {
	case reflect.Bool:
		if v.Bool() {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var buf [20]byte
		b.Write(strconv.AppendInt(buf[:0], v.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		var buf [20]byte
		b.Write(strconv.AppendUint(buf[:0], v.Uint(), 10))
	case reflect.Float32, reflect.Float64:
		f := v.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			b.WriteString("null")
		} else {
			fmt.Fprint(b, f)
		}
	case reflect.String:
		writeString(b, v.String())
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			b.WriteString("null")
			return nil
		}
		b.WriteByte('[')
		for i := range v.Len() {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := encodeValue(b, v.Index(i), skipFuncs); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	case reflect.Map:
		if v.IsNil() {
			b.WriteString("null")
			return nil
		}
		keys := v.MapKeys()
		names := make([]string, len(keys))
		for i, k := range keys {
			names[i] = fmt.Sprint(k.Interface())
		}
		order := make([]int, len(keys))
		for i := range order {
			order[i] = i
		}
		sort.Slice(order, func(i, j int) bool { return names[order[i]] < names[order[j]] })
		b.WriteByte('{')
		written := 0
		for _, i := range order {
			val := v.MapIndex(keys[i])
			if skipFuncs && isFunc(val) {
				continue
			}
			if written > 0 {
				b.WriteByte(',')
			}
			written++
			writeString(b, names[i])
			b.WriteByte(':')
			if err := encodeValue(b, val, skipFuncs); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	case reflect.Struct:
		b.WriteByte('{')
		t := v.Type()
		for i := range t.NumField() {
			if i > 0 {
				b.WriteByte(',')
			}
			writeString(b, t.Field(i).Name)
			b.WriteByte(':')
			if err := encodeValue(b, v.Field(i), skipFuncs); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			b.WriteString("null")
			return nil
		}
		return encodeValue(b, v.Elem(), skipFuncs)
	case reflect.Func:
		if skipFuncs || v.IsNil() {
			b.WriteString("null")
			return nil
		}
		return fmt.Errorf("a func prop cannot be sent from the server; render this component inside another templrx component")
	default:
		return fmt.Errorf("unsupported prop type %s", v.Type())
	}
	return nil
}

// writeString writes s as a JSON string, escaping like encoding/json (with
// HTML escaping) and also escaping ' so that it can stay in a single-quoted
// attribute.
func writeString(b *strings.Builder, s string) {
	const hex = "0123456789abcdef"
	b.WriteByte('"')
	start := 0
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			if c >= 0x20 && c != '"' && c != '\\' && c != '\'' && c != '<' && c != '>' && c != '&' {
				i++
				continue
			}
			b.WriteString(s[start:i])
			switch c {
			case '"', '\\':
				b.WriteByte('\\')
				b.WriteByte(c)
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '\t':
				b.WriteString(`\t`)
			default:
				b.WriteString(`\u00`)
				b.WriteByte(hex[c>>4])
				b.WriteByte(hex[c&0xf])
			}
			i++
			start = i
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			b.WriteString(s[start:i])
			b.WriteRune(utf8.RuneError)
			i += size
			start = i
			continue
		}
		// U+2028 and U+2029 are valid JSON but end a line in JavaScript.
		if r == '\u2028' || r == '\u2029' {
			b.WriteString(s[start:i])
			b.WriteString(`\u202`)
			b.WriteByte(hex[r&0xf])
			i += size
			start = i
			continue
		}
		i += size
	}
	b.WriteString(s[start:])
	b.WriteByte('"')
}

func isFunc(v reflect.Value) bool {
	for v.Kind() == reflect.Interface && !v.IsNil() {
		v = v.Elem()
	}
	return v.Kind() == reflect.Func
}
