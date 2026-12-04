package runtime

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
)

// encodeProps encodes Go values into the JSON shape the compiled components
// expect. It differs from encoding/json on purpose: struct fields keep their Go
// names (json tags are ignored) because compiled code accesses them by name.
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
		fmt.Fprint(b, v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		fmt.Fprint(b, v.Uint())
	case reflect.Float32, reflect.Float64:
		f := v.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			b.WriteString("null")
		} else {
			fmt.Fprint(b, f)
		}
	case reflect.String:
		s, _ := json.Marshal(v.String())
		b.Write(s)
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
			k, _ := json.Marshal(names[i])
			b.Write(k)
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
			k, _ := json.Marshal(t.Field(i).Name)
			b.Write(k)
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

func isFunc(v reflect.Value) bool {
	for v.Kind() == reflect.Interface && !v.IsNil() {
		v = v.Elem()
	}
	return v.Kind() == reflect.Func
}
