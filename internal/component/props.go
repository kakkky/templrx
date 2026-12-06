package component

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// props are the props of a component that the server writes to data-props.
// Their JSON shape depends on who writes the code that receives them.
//
//   - templrx component: an array ([]any). Generated code takes them by
//     position.
//   - external component: an object (map[string]any). TypeScript written by
//     hand takes them by name.
//
// A templrx component uses an array because the props are received by the
// code that the compiler generates from the templ component. binder also
// writes them in the order of the parameters of the same declaration, so the
// order always matches. No one reads them by name, so positions keep the HTML
// small. They also work for parameters without names (_, or a receiver without
// a name):
//
//	templ Item(id int, label string)
//	→ data-props='[1,"a"]'
//	→ the compiled Item(id, label) is called with them
//
// An external component uses an object because the props are received by
// TypeScript written by hand, which reads them by name as props.id. With
// names, reordering the parameters in Go does not mix up the values, and
// renaming one makes the old name a type error in the generated d.ts:
//
//	templ Item(id int, label string)
//	→ data-props='{"id":1,"label":"a"}'
//	→ props.id and props.label in the TypeScript implementation
type props[T []any | map[string]any] struct {
	value T
}

// encode encodes the props as JSON. The browser parses the value of
// data-props with JSON.parse and passes it to the component.
//
// Compiled code handles props in the same shape as the Go values, so the JSON
// has to keep that shape. encoding/json cannot be used because it changes the
// shape: it renames fields after their json tags and drops unexported ones.
//
// The output goes into data-props='...' as is, without HTML escaping. HTML
// escaping would turn every " of the JSON syntax into &#34; and bloat it.
func (p props[T]) encode() (string, error) {
	return encodeValue(reflect.ValueOf(p.value))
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
