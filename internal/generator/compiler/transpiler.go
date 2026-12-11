package compiler

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

const templrxPath = "github.com/kakkky/templrx"

// jsModule holds the parts of the JS module translated from one Go package.
type jsModule struct {
	// imports are the paths of the packages to import. They are appended on
	// every reference, so they contain duplicates.
	imports []string
	// decls are the translated declarations.
	decls []string
}

// declTranspiler translates one declaration from Go to JS. transpile creates one
// for each declaration.
type declTranspiler struct {
	// pkg is the package of the declaration. Declarations in the same package
	// are referenced by their names, and those in other packages are imported.
	pkg *packages.Package
	// imports are the paths of the packages the translated declaration
	// imports. They are appended on every reference, so they contain duplicates.
	imports []string
	// states are the variables declared with State and PersistedState. In JS,
	// they are State objects whose values are read and written through .value.
	states []*types.Var
}

// transpileError is an error for syntax that cannot be translated.
type transpileError struct {
	pos token.Position
	msg string
}

func (e *transpileError) Error() string { return fmt.Sprintf("%s: %s", e.pos, e.msg) }

// reservedJSDeclNames are the names that cannot be used as they are for the JS
// names of package-level declarations: the JS reserved words and the JS
// built-ins (such as Map) whose shadowing would break the compiler's output.
var reservedJSDeclNames = map[string]struct{}{
	"arguments": {}, "await": {}, "catch": {}, "class": {}, "delete": {}, "do": {},
	"enum": {}, "eval": {}, "export": {}, "extends": {}, "false": {}, "finally": {},
	"function": {}, "implements": {}, "in": {}, "instanceof": {}, "let": {}, "new": {},
	"null": {}, "of": {}, "private": {}, "protected": {}, "public": {}, "static": {},
	"super": {}, "this": {}, "throw": {}, "true": {}, "try": {}, "typeof": {},
	"undefined": {}, "void": {}, "while": {}, "with": {}, "yield": {}, "Object": {},
	"Array": {}, "Map": {}, "String": {}, "Number": {}, "Math": {}, "Error": {},
}

// transpile translates the declarations of each package into JS one by one.
// For syntax that cannot be translated, it reports the first one in each
// declaration as an error with its position.
func transpile(parsed []*parsedPkg) (map[string]*jsModule, error) {
	modules := map[string]*jsModule{}
	var errs []error
	for _, pp := range parsed {
		m := &jsModule{}
		modules[pp.pkg.PkgPath] = m
		for _, fn := range pp.funcs {
			tp := &declTranspiler{pkg: pp.pkg}
			js, err := tp.transpileFunc(fn)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			m.decls = append(m.decls, js)
			m.imports = append(m.imports, tp.imports...)
		}
		for _, v := range pp.vars {
			tp := &declTranspiler{pkg: pp.pkg}
			js, err := tp.transpileVar(v)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			m.decls = append(m.decls, js)
			m.imports = append(m.imports, tp.imports...)
		}
		for _, init := range pp.varInits {
			tp := &declTranspiler{pkg: pp.pkg}
			js, err := tp.transpileVarInit(init)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			m.decls = append(m.decls, js)
			m.imports = append(m.imports, tp.imports...)
		}
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return modules, nil
}

// transpileFunc translates a function declaration into JS.
func (tp *declTranspiler) transpileFunc(fn *ast.FuncDecl) (string, error) {
	if fn.Body == nil {
		return "", tp.errorf(fn.Pos(), "%s has no body", fn.Name.Name)
	}
	name := toJSDeclName(tp.pkg.TypesInfo.Defs[fn.Name])
	params := append(tp.toJSParamNames(fn.Recv), tp.toJSParamNames(fn.Type.Params)...)
	body, err := tp.transpileBlock(fn.Body)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("export function %s(%s) {\n%s}\n\n", name, strings.Join(params, ", "), body), nil
}

// transpileVar translates a variable declaration without an initializer into
// JS, initializing the variable with its zero value.
func (tp *declTranspiler) transpileVar(v *types.Var) (string, error) {
	zero, err := tp.zero(v.Type(), v.Pos())
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("export let %s = %s;\n", toJSDeclName(v), zero), nil
}

// transpileVarInit translates a variable declaration with an initializer into
// JS. Even when one initialization sets multiple variables, as in
// var a, b = f(), it calls f() only once. _ becomes a hole in the destructuring
// assignment.
func (tp *declTranspiler) transpileVarInit(init *types.Initializer) (string, error) {
	// Name the variables on the left in JS. _ is left empty to discard its value
	// in the destructuring assignment.
	lhsNames := make([]string, len(init.Lhs))
	for i, v := range init.Lhs {
		if v.Name() != "_" {
			lhsNames[i] = toJSDeclName(v)
		}
	}
	// Use a destructuring assignment ([a, b]) for two or more variables, and the
	// name for one.
	lhs := "[" + strings.Join(lhsNames, ", ") + "]"
	if len(lhsNames) == 1 {
		lhs = lhsNames[0]
	}
	rhs, err := tp.transpileExpr(init.Rhs)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("export let %s = %s;\n", lhs, rhs), nil
}

// transpileBlock translates the statements in a block into JS, one per line.
func (tp *declTranspiler) transpileBlock(body *ast.BlockStmt) (string, error) {
	var b strings.Builder
	for _, s := range body.List {
		js, err := tp.transpileStmt(s)
		if err != nil {
			return "", err
		}
		b.WriteString(js)
		b.WriteString("\n")
	}
	return b.String(), nil
}

// transpileStmt translates a statement into JS.
func (tp *declTranspiler) transpileStmt(s ast.Stmt) (string, error) {
	switch s := s.(type) {
	case *ast.ExprStmt:
		x, err := tp.transpileExpr(s.X)
		if err != nil {
			return "", err
		}
		return x + ";", nil
	case *ast.ReturnStmt:
		results, err := tp.transpileExprs(s.Results)
		if err != nil {
			return "", err
		}
		switch len(results) {
		case 0:
			return "return;", nil
		case 1:
			return fmt.Sprintf("return %s;", results[0]), nil
		}
		// Return multiple values as an array.
		return fmt.Sprintf("return [%s];", strings.Join(results, ", ")), nil
	case *ast.AssignStmt:
		// TODO: Support the assignments other than State. Until then, they fall
		// out of the switch into the unsupported error.
		switch s.Tok {
		case token.DEFINE:
			// If the right side is a single function call, fn is the called
			// function.
			var fn *types.Func
			call, isCall := s.Rhs[0].(*ast.CallExpr)
			if len(s.Rhs) == 1 && isCall {
				fn, _ = typeutil.Callee(tp.pkg.TypesInfo, call).(*types.Func)
			}
			switch {
			case fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == templrxPath && (fn.Name() == "State" || fn.Name() == "PersistedState"):
				// {{ n := templrx.State(v) }} creates a State object and stores it
				// in n.
				args, err := tp.transpileExprs(call.Args)
				if err != nil {
					return "", err
				}
				// Pass the initial value wrapped in an arrow function returning
				// the expression. The initial value is the last argument of both
				// State(initial) and PersistedState(key, initial), so wrap the
				// last of args.
				// On the client side, every re-render calls the component
				// function again, and so State. State uses the initial value only
				// on the first render, where it creates the State object, and
				// returns the previous State object afterwards. Passing the value
				// as is would evaluate the unused initial expression every time,
				// so pass a function State calls only when it needs the value.
				// The parentheses keep a struct literal ({...}) from being read
				// as the block of the arrow function.
				args[len(args)-1] = "() => (" + args[len(args)-1] + ")"
				id := s.Lhs[0].(*ast.Ident)
				tp.states = append(tp.states, tp.pkg.TypesInfo.Defs[id].(*types.Var))
				return fmt.Sprintf("const %s = %s(%s);", tp.toJSLocalName(id.Name, id.Pos()), tp.toJSDeclRef(fn), strings.Join(args, ", ")), nil
			default:
				// Other := declare with let (info.Defs tells which variables are
				// new). Multiple variables on the left become a destructuring
				// assignment with holes for _.
			}
		case token.ASSIGN:
			// = assigns as is, with a destructuring assignment like :=.
		default:
			// x op= y.
		}
	// TODO: Support the statements below. Until then, they fall out of the
	// switch into the unsupported error.
	case *ast.DeclStmt:
		// var x T initializes x with its zero value. With an initializer, it is
		// translated like :=.
	case *ast.IfStmt:
	case *ast.ForStmt:
	case *ast.RangeStmt:
	case *ast.SwitchStmt:
	case *ast.LabeledStmt:
	case *ast.DeferStmt:
	}
	return "", tp.errorf(s.Pos(), "unsupported statement %T", s)
}

// transpileExpr translates an expression into JS.
func (tp *declTranspiler) transpileExpr(e ast.Expr) (string, error) {
	info := tp.pkg.TypesInfo
	// Embed the values of constants.
	if tv, ok := info.Types[e]; ok && tv.Value != nil {
		switch v := tv.Value; v.Kind() {
		case constant.Bool:
			return strconv.FormatBool(constant.BoolVal(v)), nil
		case constant.String:
			b, _ := json.Marshal(constant.StringVal(v))
			return string(b), nil
		case constant.Int:
			return v.ExactString(), nil
		case constant.Float:
			f, _ := constant.Float64Val(v)
			return strconv.FormatFloat(f, 'g', -1, 64), nil
		}
		return "", tp.errorf(e.Pos(), "unsupported constant %s", tv.Value)
	}
	switch e := e.(type) {
	case *ast.ParenExpr:
		// Keep the parentheses.
		x, err := tp.transpileExpr(e.X)
		if err != nil {
			return "", err
		}
		return "(" + x + ")", nil
	case *ast.Ident:
		// _ has no value, so it becomes undefined.
		if e.Name == "_" {
			return "undefined", nil
		}
		switch obj := info.Uses[e].(type) {
		case *types.Nil:
			return "null", nil
		case *types.Var:
			switch {
			case obj.Parent() == obj.Pkg().Scope():
				// Package-level variables are named after their declarations.
				return tp.toJSDeclRef(obj), nil
			default:
				// Local variables (including parameters) are named with the
				// positions of their declarations.
				name := tp.toJSLocalName(obj.Name(), obj.Pos())
				// Variables declared with State and PersistedState read and
				// write the values of their State objects.
				if slices.Contains(tp.states, obj) {
					return name + ".value", nil
				}
				return name, nil
			}
		case *types.Func:
			return tp.toJSDeclRef(obj), nil
		}
		return "", tp.errorf(e.Pos(), "unsupported identifier %s", e.Name)
	case *ast.SelectorExpr:
		// A qualified identifier (pkg.Name) is translated as the identifier Name.
		if id, ok := e.X.(*ast.Ident); ok {
			if _, ok := info.Uses[id].(*types.PkgName); ok {
				return tp.transpileExpr(e.Sel)
			}
		}
		return "", tp.errorf(e.Pos(), "unsupported selector %s", e.Sel.Name)
	case *ast.FuncLit:
		body, err := tp.transpileBlock(e.Body)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("function(%s) {\n%s}", strings.Join(tp.toJSParamNames(e.Type.Params), ", "), body), nil
	case *ast.CallExpr:
		// Translate the function and the arguments, and call it as is.
		fun, err := tp.transpileExpr(e.Fun)
		if err != nil {
			return "", err
		}
		args, err := tp.transpileExprs(e.Args)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s(%s)", fun, strings.Join(args, ", ")), nil
	}
	return "", tp.errorf(e.Pos(), "unsupported expression %T", e)
}

// transpileExprs translates a list of expressions one by one.
func (tp *declTranspiler) transpileExprs(es []ast.Expr) ([]string, error) {
	js := make([]string, len(es))
	for i, e := range es {
		x, err := tp.transpileExpr(e)
		if err != nil {
			return nil, err
		}
		js[i] = x
	}
	return js, nil
}

// zero returns the JS of the zero value of type t. pos is the position of the
// error for an unsupported type.
func (tp *declTranspiler) zero(t types.Type, pos token.Pos) (string, error) {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case u.Info()&types.IsBoolean != 0:
			return "false", nil
		case u.Info()&types.IsNumeric != 0:
			return "0", nil
		case u.Info()&types.IsString != 0:
			return `""`, nil
		}
	case *types.Pointer, *types.Slice, *types.Map, *types.Signature, *types.Interface, *types.Chan:
		return "null", nil
	}
	return "", tp.errorf(pos, "unsupported zero value of %s", t)
}

// toJSParamNames returns the JS names of the Go names in a list of parameters
// (or a receiver). An unnamed parameter is named _ at the position of its type.
func (tp *declTranspiler) toJSParamNames(fl *ast.FieldList) []string {
	if fl == nil {
		return nil
	}
	var names []string
	for _, f := range fl.List {
		if len(f.Names) == 0 {
			names = append(names, tp.toJSLocalName("_", f.Pos()))
			continue
		}
		for _, id := range f.Names {
			names = append(names, tp.toJSLocalName(id.Name, id.Pos()))
		}
	}
	return names
}

// toJSDeclRef returns the JS referencing a package-level declaration (a
// function or a variable). One in the same package is referenced by its name,
// and one in another package is imported and referenced as $alias.Name.
func (tp *declTranspiler) toJSDeclRef(obj types.Object) string {
	if _, ok := obj.(*types.Func); ok {
		// TODO: Handle this when supporting method calls. The type checker makes
		// the methods of an instantiated generic type separate objects from the
		// original methods, so map them back to the declared methods with
		// fn.Origin().
	}
	switch {
	case obj.Pkg() == tp.pkg.Types:
		return toJSDeclName(obj)
	default:
		tp.imports = append(tp.imports, obj.Pkg().Path())
		return importAlias(obj.Pkg().Path()) + "." + toJSDeclName(obj)
	}
}

// toJSDeclName returns the JS name of the Go name of a package-level
// declaration. It keeps the Go name (Type$Method for methods), but appends $ to
// the names in reservedJSDeclNames, which cannot be declared in JS or would
// shadow JS built-ins. Go identifiers cannot contain $, so it never collides
// with other Go names. Other packages look up declarations by this name, so the
// JS implementations of the packages not passed to Compile export the same
// names.
func toJSDeclName(obj types.Object) string {
	name := obj.Name()
	fn, isFunc := obj.(*types.Func)
	_, reserved := reservedJSDeclNames[name]
	switch {
	case isFunc && fn.Signature().Recv() != nil:
		// The receiver is T or *T, where T is always a named type (the aliased
		// type for an alias).
		t := types.Unalias(fn.Signature().Recv().Type())
		if p, ok := t.(*types.Pointer); ok {
			t = types.Unalias(p.Elem())
		}
		return t.(*types.Named).Obj().Name() + "$" + name
	case reserved:
		return name + "$"
	}
	return name
}

// toJSLocalName returns the JS name of the local variable (including a
// parameter) name declared at pos. It appends the position of the declaration
// (the byte offset from the start of the file), so the name never collides even
// with shadowing (x := x), package-level declarations of the same name, or JS
// reserved words. For an unnamed parameter, name is _.
func (tp *declTranspiler) toJSLocalName(name string, pos token.Pos) string {
	return fmt.Sprintf("%s$%d", name, tp.pkg.Fset.Position(pos).Offset)
}

// importAlias returns the alias for importing a package in JS. It keeps
// alphanumerics and _, and turns the other characters (/ . - ~ +) into $ and
// two hex digits. Replacing them with _ would give foo-bar and foo_bar the same
// alias, so the alias corresponds one-to-one with the path. Go identifiers
// cannot contain $, so it never collides with the names of declarations or
// local variables.
func importAlias(pkgPath string) string {
	var b strings.Builder
	b.WriteString("$")
	for _, c := range []byte(pkgPath) {
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', c == '_':
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "$%02x", c)
		}
	}
	return b.String()
}

// errorf returns a transpileError for syntax that cannot be translated at pos.
func (tp *declTranspiler) errorf(pos token.Pos, format string, args ...any) error {
	return &transpileError{pos: tp.pkg.Fset.Position(pos), msg: fmt.Sprintf(format, args...)}
}
