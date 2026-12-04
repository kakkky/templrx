package compiler

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

func (fc *funcCompiler) expr(e ast.Expr) string {
	if tv, ok := fc.info.Types[e]; ok && tv.Value != nil {
		return constLit(tv.Value, tv.Type)
	}
	switch e := e.(type) {
	case *ast.ParenExpr:
		return "(" + fc.expr(e.X) + ")"
	case *ast.Ident:
		return fc.ident(e)
	case *ast.BasicLit:
		return "undefined" // constants are handled above
	case *ast.CompositeLit:
		return fc.compositeLit(e)
	case *ast.FuncLit:
		return fc.funcLit(e)
	case *ast.SelectorExpr:
		return fc.selector(e)
	case *ast.IndexExpr:
		return fc.index(e)
	case *ast.IndexListExpr:
		return fc.expr(e.X) // generic instantiation
	case *ast.SliceExpr:
		return fc.sliceExpr(e)
	case *ast.StarExpr:
		return fc.expr(e.X) // pointers to structs are the objects themselves
	case *ast.CallExpr:
		return fc.call(e)
	case *ast.UnaryExpr:
		return fc.unary(e)
	case *ast.BinaryExpr:
		return fc.binary(e.Op.String(), fc.expr(e.X), fc.expr(e.Y), fc.info.TypeOf(e.X))
	case *ast.KeyValueExpr:
		fc.c.errorf(e.Pos(), "unexpected key-value expression")
	case *ast.TypeAssertExpr:
		if js, ok := fc.webAPIAssertion(e, false); ok {
			return js
		}
		fc.c.errorf(e.Pos(), "type assertions are only supported to webapi interfaces in browser components")
	default:
		fc.c.errorf(e.Pos(), "unsupported expression %T", e)
	}
	return "undefined"
}

func constLit(v constant.Value, t types.Type) string {
	switch v.Kind() {
	case constant.Bool:
		return strconv.FormatBool(constant.BoolVal(v))
	case constant.String:
		b, _ := json.Marshal(constant.StringVal(v))
		return string(b)
	case constant.Int:
		return v.ExactString()
	case constant.Float:
		f, _ := constant.Float64Val(v)
		return strconv.FormatFloat(f, 'g', -1, 64)
	}
	return "undefined"
}

func (fc *funcCompiler) ident(id *ast.Ident) string {
	if id.Name == "_" {
		return "undefined"
	}
	obj := fc.info.Uses[id]
	if obj == nil {
		obj = fc.info.Defs[id]
	}
	switch obj := obj.(type) {
	case *types.Nil:
		return "null"
	case *types.Var:
		if name, ok := fc.names[obj]; ok {
			if fc.states[obj] {
				return name + ".value"
			}
			return name
		}
		if obj.Pkg() != nil && obj.Parent() == obj.Pkg().Scope() {
			return fc.pkgObject(obj, id.Pos())
		}
		fc.c.errorf(id.Pos(), "unknown variable %s", id.Name)
	case *types.Func:
		return fc.pkgObject(obj, id.Pos())
	case *types.Builtin:
		fc.c.errorf(id.Pos(), "builtin %s cannot be used as a value", id.Name)
	default:
		fc.c.errorf(id.Pos(), "unsupported identifier %s", id.Name)
	}
	return "undefined"
}

// pkgObject returns a reference to a package-level function or variable.
func (fc *funcCompiler) pkgObject(obj types.Object, pos token.Pos) string {
	if fc.c.isModule(obj.Pkg()) {
		return fc.c.declName(obj)
	}
	alias, exports, ok := fc.c.shim(obj.Pkg().Path(), pos)
	if !ok {
		return "undefined"
	}
	if !exports[obj.Name()] {
		fc.c.errorf(pos, "%s.%s is not supported in browser components", obj.Pkg().Path(), obj.Name())
		return "undefined"
	}
	return alias + "." + obj.Name()
}

func (fc *funcCompiler) funcLit(e *ast.FuncLit) string {
	var params []string
	params = append(params, fc.fieldNames(e.Type.Params)...)
	body := fc.capture(func() {
		fc.indent = 0
		fc.funcBody(e.Type, e.Body)
	})
	return fmt.Sprintf("((%s) => %s)", strings.Join(params, ", "), indentTail(body, fc.indent))
}

func indentTail(s string, n int) string {
	if n == 0 {
		return s
	}
	return strings.ReplaceAll(s, "\n", "\n"+strings.Repeat("\t", n))
}

// ---- values ----

// valueCopy compiles e as a value that is about to be stored somewhere. Struct
// values are copied, as Go assigns structs by value.
func (fc *funcCompiler) valueCopy(e ast.Expr) string {
	s := fc.expr(e)
	t := fc.info.TypeOf(e)
	if t == nil {
		return s
	}
	switch ast.Unparen(e).(type) {
	case *ast.CompositeLit, *ast.CallExpr, *ast.FuncLit:
		return s
	}
	return fc.copyIfStruct(t, s)
}

func (fc *funcCompiler) copyIfStruct(t types.Type, s string) string {
	switch t.Underlying().(type) {
	case *types.Struct:
		return "$b.clone(" + s + ")"
	case *types.Array:
		return "$b.slice(" + s + ")"
	}
	return s
}

func (fc *funcCompiler) zero(t types.Type) string {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case u.Info()&types.IsBoolean != 0:
			return "false"
		case u.Info()&types.IsString != 0:
			return `""`
		case u.Info()&types.IsNumeric != 0:
			return "0"
		}
		return "null"
	case *types.Struct:
		fields := make([]string, u.NumFields())
		for i := range u.NumFields() {
			f := u.Field(i)
			fields[i] = fmt.Sprintf("%s: %s", f.Name(), fc.zero(f.Type()))
		}
		return "{" + strings.Join(fields, ", ") + "}"
	case *types.Array:
		return fmt.Sprintf("Array.from({length: %d}, () => (%s))", u.Len(), fc.zero(u.Elem()))
	}
	return "null"
}

func (fc *funcCompiler) equal(a, b string, t types.Type) string {
	if t != nil {
		switch t.Underlying().(type) {
		case *types.Struct, *types.Array:
			return fmt.Sprintf("$b.equal(%s, %s)", a, b)
		}
	}
	if a == "null" || b == "null" {
		return fmt.Sprintf("(%s == %s)", a, b)
	}
	return fmt.Sprintf("(%s === %s)", a, b)
}

func isInteger(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsInteger != 0
}

func isString(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsString != 0
}

func (fc *funcCompiler) binary(op, x, y string, xt types.Type) string {
	switch op {
	case "==":
		return fc.equal(x, y, xt)
	case "!=":
		return "!" + fc.equal(x, y, xt)
	case "/":
		if xt != nil && isInteger(xt) {
			return fmt.Sprintf("$b.idiv(%s, %s)", x, y)
		}
	case "&^":
		return fmt.Sprintf("(%s & ~%s)", x, y)
	}
	return fmt.Sprintf("(%s %s %s)", x, op, y)
}

func (fc *funcCompiler) unary(e *ast.UnaryExpr) string {
	x := fc.expr(e.X)
	switch e.Op {
	case token.NOT:
		return "!" + x
	case token.SUB:
		return "(-" + x + ")"
	case token.ADD:
		return x
	case token.XOR:
		return "(~" + x + ")"
	case token.AND:
		t := fc.info.TypeOf(e.X)
		if _, ok := t.Underlying().(*types.Struct); !ok {
			fc.c.errorf(e.Pos(), "only pointers to structs are supported in browser components")
		}
		return x
	case token.ARROW:
		fc.c.errorf(e.Pos(), "channels are not supported in browser components yet")
	}
	return "undefined"
}

// ---- composite literals ----

func (fc *funcCompiler) compositeLit(e *ast.CompositeLit) string {
	t := fc.info.TypeOf(e)
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	switch u := t.Underlying().(type) {
	case *types.Slice, *types.Array:
		elems := make([]string, 0, len(e.Elts))
		for _, el := range e.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				fc.c.errorf(kv.Pos(), "indexed slice literals are not supported in browser components")
				continue
			}
			elems = append(elems, fc.valueCopy(el))
		}
		if a, ok := u.(*types.Array); ok {
			for int64(len(elems)) < a.Len() {
				elems = append(elems, fc.zero(a.Elem()))
			}
		}
		return "[" + strings.Join(elems, ", ") + "]"
	case *types.Map:
		entries := make([]string, len(e.Elts))
		for i, el := range e.Elts {
			kv := el.(*ast.KeyValueExpr)
			entries[i] = fmt.Sprintf("[%s, %s]", fc.expr(kv.Key), fc.valueCopy(kv.Value))
		}
		return "new Map([" + strings.Join(entries, ", ") + "])"
	case *types.Struct:
		values := map[string]string{}
		for i, el := range e.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				values[kv.Key.(*ast.Ident).Name] = fc.valueCopy(kv.Value)
			} else {
				values[u.Field(i).Name()] = fc.valueCopy(el)
			}
		}
		fields := make([]string, u.NumFields())
		for i := range u.NumFields() {
			f := u.Field(i)
			v, ok := values[f.Name()]
			if !ok {
				v = fc.zero(f.Type())
			}
			fields[i] = fmt.Sprintf("%s: %s", f.Name(), v)
		}
		return "{" + strings.Join(fields, ", ") + "}"
	}
	fc.c.errorf(e.Pos(), "unsupported composite literal of type %s", t)
	return "undefined"
}

// ---- selectors, index, slices ----

func (fc *funcCompiler) selector(e *ast.SelectorExpr) string {
	if id, ok := e.X.(*ast.Ident); ok {
		if _, ok := fc.info.Uses[id].(*types.PkgName); ok {
			return fc.pkgObject(fc.info.Uses[e.Sel], e.Pos())
		}
	}
	sel := fc.info.Selections[e]
	if sel == nil {
		fc.c.errorf(e.Pos(), "unsupported selector %s", e.Sel.Name)
		return "undefined"
	}
	x := fc.expr(e.X)
	switch sel.Kind() {
	case types.FieldVal:
		return fc.fieldPath(x, sel.Recv(), sel.Index())
	case types.MethodVal:
		recv := fc.fieldPath(x, sel.Recv(), sel.Index()[:len(sel.Index())-1])
		method := sel.Obj().(*types.Func)
		if isWebAPI(method) {
			fc.c.errorf(e.Pos(), "webapi methods must be called, not used as values")
			return "undefined"
		}
		if fc.isStaticMethod(method) {
			return fmt.Sprintf("((...$a) => %s(%s, ...$a))", fc.c.declName(method), recv)
		}
		return fmt.Sprintf("%s.%s.bind(%s)", recv, method.Name(), recv)
	}
	fc.c.errorf(e.Pos(), "method expressions are not supported in browser components")
	return "undefined"
}

// fieldPath follows embedded fields along index.
func (fc *funcCompiler) fieldPath(x string, t types.Type, index []int) string {
	for _, i := range index {
		if p, ok := t.Underlying().(*types.Pointer); ok {
			t = p.Elem()
		}
		st, ok := t.Underlying().(*types.Struct)
		if !ok {
			break
		}
		f := st.Field(i)
		x = x + "." + f.Name()
		t = f.Type()
	}
	return x
}

// isStaticMethod reports whether calls to m are compiled to direct function
// calls. Methods of module types are; methods of shimmed types and interface
// methods are dispatched on the JS object.
func (fc *funcCompiler) isStaticMethod(m *types.Func) bool {
	recv := m.Signature().Recv()
	if recv == nil || types.IsInterface(recv.Type()) {
		return false
	}
	return fc.c.isModule(m.Pkg())
}

func (fc *funcCompiler) index(e *ast.IndexExpr) string {
	if tv, ok := fc.info.Types[e.X]; ok && !tv.IsValue() {
		return fc.expr(e.X) // generic instantiation
	}
	if _, ok := fc.info.Uses[identOf(e.X)].(*types.Func); ok {
		return fc.expr(e.X)
	}
	x := fc.expr(e.X)
	i := fc.expr(e.Index)
	t := fc.info.TypeOf(e.X).Underlying()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem().Underlying()
	}
	switch t := t.(type) {
	case *types.Map:
		return fmt.Sprintf("$b.mapGet(%s, %s, %s)", x, i, fc.zero(t.Elem()))
	case *types.Basic:
		return fmt.Sprintf("$b.byteAt(%s, %s)", x, i)
	}
	return fmt.Sprintf("%s[%s]", x, i)
}

func identOf(e ast.Expr) *ast.Ident {
	switch e := e.(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return e.Sel
	}
	return nil
}

func (fc *funcCompiler) sliceExpr(e *ast.SliceExpr) string {
	x := fc.expr(e.X)
	lo, hi := "undefined", "undefined"
	if e.Low != nil {
		lo = fc.expr(e.Low)
	}
	if e.High != nil {
		hi = fc.expr(e.High)
	}
	if isString(fc.info.TypeOf(e.X)) {
		return fmt.Sprintf("$b.substr(%s, %s, %s)", x, lo, hi)
	}
	return fmt.Sprintf("$b.slice(%s, %s, %s)", x, lo, hi)
}

// ---- calls ----

func (fc *funcCompiler) call(e *ast.CallExpr) string {
	if tv, ok := fc.info.Types[e.Fun]; ok && tv.IsType() {
		return fc.conversion(tv.Type, e.Args[0])
	}
	if id, ok := ast.Unparen(e.Fun).(*ast.Ident); ok {
		if b, ok := fc.info.Uses[id].(*types.Builtin); ok {
			return fc.builtin(b.Name(), e)
		}
	}
	if kind, ok := fc.isStateCall(e); ok {
		fc.c.errorf(e.Pos(), "templrx.%s must be assigned with := at the top level of a component", kind)
		return "undefined"
	}
	sig, _ := fc.info.TypeOf(e.Fun).Underlying().(*types.Signature)

	fun := unwrapIndex(e.Fun)
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok {
			if _, ok := fc.info.Uses[id].(*types.PkgName); ok {
				obj := fc.info.Uses[sel.Sel]
				if js, ok := fc.eventHandlerCall(e, obj); ok {
					return js
				}
				callee := fc.pkgObject(obj, sel.Pos())
				if fc.c.isModule(obj.Pkg()) {
					return fmt.Sprintf("%s(%s)", callee, fc.goArgs(e, sig))
				}
				return fmt.Sprintf("%s(%s)", callee, fc.shimArgs(e))
			}
		}
		if s := fc.info.Selections[sel]; s != nil && s.Kind() == types.MethodVal {
			method := s.Obj().(*types.Func)
			recv := fc.fieldPath(fc.expr(sel.X), s.Recv(), s.Index()[:len(s.Index())-1])
			if isWebAPI(method) {
				return fc.webAPICall(e, recv, method)
			}
			if fc.isStaticMethod(method) {
				args := fc.goArgs(e, sig)
				if args != "" {
					args = ", " + args
				}
				return fmt.Sprintf("%s(%s%s)", fc.c.declName(method), recv, args)
			}
			return fmt.Sprintf("%s.%s(%s)", recv, method.Name(), fc.shimArgs(e))
		}
	}
	if id, ok := fun.(*ast.Ident); ok {
		if obj, ok := fc.info.Uses[id].(*types.Func); ok && !fc.c.isModule(obj.Pkg()) {
			return fmt.Sprintf("%s(%s)", fc.pkgObject(obj, id.Pos()), fc.shimArgs(e))
		}
	}
	return fmt.Sprintf("%s(%s)", fc.expr(fun), fc.goArgs(e, sig))
}

// goArgs compiles arguments for a function compiled from Go: variadic
// arguments are packed into a slice, as in Go.
func (fc *funcCompiler) goArgs(e *ast.CallExpr, sig *types.Signature) string {
	if len(e.Args) == 1 && sig != nil && sig.Params().Len() > 1 {
		// f(g()) where g returns multiple values
		return "..." + fc.expr(e.Args[0])
	}
	var args []string
	n := len(e.Args)
	variadic := sig != nil && sig.Variadic() && !e.Ellipsis.IsValid()
	fixed := n
	if variadic {
		fixed = sig.Params().Len() - 1
	}
	for i := 0; i < fixed && i < n; i++ {
		args = append(args, fc.argValue(e.Args[i]))
	}
	if variadic {
		if n <= fixed {
			args = append(args, "null")
		} else {
			rest := make([]string, 0, n-fixed)
			for _, a := range e.Args[fixed:] {
				rest = append(rest, fc.argValue(a))
			}
			args = append(args, "["+strings.Join(rest, ", ")+"]")
		}
	}
	return strings.Join(args, ", ")
}

// shimArgs compiles arguments for a function implemented in JS: variadic
// arguments are passed as JS rest arguments.
func (fc *funcCompiler) shimArgs(e *ast.CallExpr) string {
	args := make([]string, len(e.Args))
	for i, a := range e.Args {
		args[i] = fc.argValue(a)
	}
	if e.Ellipsis.IsValid() && len(args) > 0 {
		args[len(args)-1] = "...$b.arr(" + args[len(args)-1] + ")"
	}
	if len(e.Args) == 1 {
		if tup, ok := fc.info.TypeOf(e.Args[0]).(*types.Tuple); ok && tup.Len() > 1 {
			args[0] = "..." + args[0]
		}
	}
	return strings.Join(args, ", ")
}

func (fc *funcCompiler) argValue(e ast.Expr) string {
	return fc.valueCopy(e)
}

func (fc *funcCompiler) conversion(to types.Type, arg ast.Expr) string {
	x := fc.expr(arg)
	from := fc.info.TypeOf(arg)
	// Foreign named types with behavior (e.g. templ.CSSClasses) have a JS
	// constructor of the same name.
	if n, ok := to.(*types.Named); ok && n.Obj().Pkg() != nil && !fc.c.isModule(n.Obj().Pkg()) {
		if _, exports, ok := fc.c.shims.Module(n.Obj().Pkg().Path()); ok && exports[n.Obj().Name()] {
			return fc.pkgObject(n.Obj(), arg.Pos()) + "(" + x + ")"
		}
	}
	switch tu := to.Underlying().(type) {
	case *types.Basic:
		switch {
		case tu.Info()&types.IsString != 0:
			if isInteger(from) {
				return "String.fromCodePoint(" + x + ")"
			}
			if s, ok := from.Underlying().(*types.Slice); ok {
				if b, ok := s.Elem().Underlying().(*types.Basic); ok && b.Kind() == types.Byte {
					return "$b.bytesToString(" + x + ")"
				}
				return "String.fromCodePoint(...$b.arr(" + x + "))"
			}
			return x
		case tu.Info()&types.IsInteger != 0:
			if b, ok := from.Underlying().(*types.Basic); ok && b.Info()&types.IsFloat != 0 {
				return "Math.trunc(" + x + ")"
			}
			return x
		}
		return x
	case *types.Slice:
		if isString(from) {
			if b, ok := tu.Elem().Underlying().(*types.Basic); ok && b.Kind() == types.Byte {
				return "$b.stringToBytes(" + x + ")"
			}
			return "$b.stringToRunes(" + x + ")"
		}
	}
	return x
}

func (fc *funcCompiler) builtin(name string, e *ast.CallExpr) string {
	args := make([]string, len(e.Args))
	for i, a := range e.Args {
		if name == "make" || name == "new" {
			if i == 0 {
				continue
			}
		}
		args[i] = fc.valueCopy(a)
	}
	switch name {
	case "len":
		return "$b.len(" + args[0] + ")"
	case "cap":
		return "$b.len(" + args[0] + ")"
	case "append":
		if e.Ellipsis.IsValid() {
			if isString(fc.info.TypeOf(e.Args[1])) {
				return fmt.Sprintf("$b.append(%s, ...$b.stringToBytes(%s))", args[0], args[1])
			}
			return fmt.Sprintf("$b.append(%s, ...$b.arr(%s))", args[0], args[1])
		}
		return "$b.append(" + strings.Join(args, ", ") + ")"
	case "copy":
		return fmt.Sprintf("$b.copy(%s, %s)", args[0], args[1])
	case "delete":
		return fmt.Sprintf("$b.mapDelete(%s, %s)", args[0], args[1])
	case "clear":
		return fmt.Sprintf("$b.clear(%s)", args[0])
	case "min":
		return "Math.min(" + strings.Join(args, ", ") + ")"
	case "max":
		return "Math.max(" + strings.Join(args, ", ") + ")"
	case "panic":
		return "$b.panic(" + args[0] + ")"
	case "print", "println":
		return "console.log(" + strings.Join(args, ", ") + ")"
	case "new":
		t := fc.info.TypeOf(e.Args[0])
		if _, ok := t.Underlying().(*types.Struct); !ok {
			fc.c.errorf(e.Pos(), "new is only supported for struct types in browser components")
		}
		return fc.zero(t)
	case "make":
		t := fc.info.TypeOf(e.Args[0])
		switch u := t.Underlying().(type) {
		case *types.Slice:
			n := "0"
			if len(args) > 1 {
				n = args[1]
			}
			return fmt.Sprintf("Array.from({length: %s}, () => (%s))", n, fc.zero(u.Elem()))
		case *types.Map:
			return "new Map()"
		}
		fc.c.errorf(e.Pos(), "make(%s) is not supported in browser components", t)
		return "undefined"
	}
	fc.c.errorf(e.Pos(), "builtin %s is not supported in browser components", name)
	return "undefined"
}

// ---- props decoding ----

// propsDecoder returns a JS function that turns the JSON props written by the
// server into the JS representation of the parameter types.
func propsDecoder(sig *types.Signature) string {
	parts := make([]string, sig.Params().Len())
	for i := range sig.Params().Len() {
		d := decoder(sig.Params().At(i).Type(), 0)
		if d == "" {
			parts[i] = fmt.Sprintf("p[%d]", i)
		} else {
			parts[i] = fmt.Sprintf("(%s)(p[%d])", d, i)
		}
	}
	return "(p) => [" + strings.Join(parts, ", ") + "]"
}

// storable reports whether values of t survive a JSON round trip, which
// templrx.Persist relies on.
func storable(t types.Type) error {
	return storableDepth(t, 0)
}

func storableDepth(t types.Type, depth int) error {
	if depth > 16 {
		return nil
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return nil
	case *types.Slice:
		return storableDepth(u.Elem(), depth+1)
	case *types.Array:
		return storableDepth(u.Elem(), depth+1)
	case *types.Map:
		if !isString(u.Key()) && !isInteger(u.Key()) {
			return fmt.Errorf("map keys must be strings or integers")
		}
		return storableDepth(u.Elem(), depth+1)
	case *types.Pointer:
		return storableDepth(u.Elem(), depth+1)
	case *types.Struct:
		for i := range u.NumFields() {
			if err := storableDepth(u.Field(i).Type(), depth+1); err != nil {
				return fmt.Errorf("field %s: %w", u.Field(i).Name(), err)
			}
		}
		return nil
	case *types.Signature:
		return fmt.Errorf("functions cannot be stored")
	case *types.Chan:
		return fmt.Errorf("channels cannot be stored")
	case *types.Interface:
		return fmt.Errorf("interface values cannot be stored")
	}
	return fmt.Errorf("unsupported type")
}

// decoder returns a JS function expression converting JSON to t, or "" when
// JSON already has the right shape.
func decoder(t types.Type, depth int) string {
	if depth > 8 {
		return ""
	}
	switch u := t.Underlying().(type) {
	case *types.Map:
		key := "k"
		if isInteger(u.Key()) {
			key = "Number(k)"
		}
		val := "v"
		if d := decoder(u.Elem(), depth+1); d != "" {
			val = "(" + d + ")(v)"
		}
		return fmt.Sprintf("(x) => x == null ? null : new Map(Object.entries(x).map(([k, v]) => [%s, %s]))", key, val)
	case *types.Slice:
		if d := decoder(u.Elem(), depth+1); d != "" {
			return fmt.Sprintf("(x) => x == null ? null : x.map(%s)", d)
		}
	case *types.Array:
		if d := decoder(u.Elem(), depth+1); d != "" {
			return fmt.Sprintf("(x) => x.map(%s)", d)
		}
	case *types.Pointer:
		return decoder(u.Elem(), depth+1)
	case *types.Struct:
		var fields []string
		for i := range u.NumFields() {
			f := u.Field(i)
			if d := decoder(f.Type(), depth+1); d != "" {
				fields = append(fields, fmt.Sprintf("%s: (%s)(x.%s)", f.Name(), d, f.Name()))
			}
		}
		if len(fields) > 0 {
			return fmt.Sprintf("(x) => x == null ? null : ({...x, %s})", strings.Join(fields, ", "))
		}
	}
	return ""
}
