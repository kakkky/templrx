package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/packages"
)

// funcCompiler compiles one top-level function (including the closures inside
// it) to JS.
type funcCompiler struct {
	c    *compiler
	pkg  *packages.Package
	info *types.Info
	out  strings.Builder

	names     map[types.Object]string
	usedNames map[string]bool
	// states are the variables declared with templrx.State or PersistedState; they
	// are JS State objects read and written through .value.
	states map[types.Object]bool
	// stateStmts are the statements where State and PersistedState may appear.
	stateStmts map[ast.Stmt]bool
	frames     []*frame
	tmp        int
	indent     int
}

// frame is the function (or closure) currently being compiled.
type frame struct {
	results  []string // JS names of named results
	nresults int
	hasDefer bool
}

func newFuncCompiler(c *compiler, pkg *packages.Package) *funcCompiler {
	return &funcCompiler{
		c:          c,
		pkg:        pkg,
		info:       pkg.TypesInfo,
		names:      map[types.Object]string{},
		usedNames:  map[string]bool{},
		states:     map[types.Object]bool{},
		stateStmts: map[ast.Stmt]bool{},
	}
}

func (fc *funcCompiler) topLevelFunc(name string, fn *ast.FuncDecl) {
	if body := componentBody(fc.info, fn); body != nil {
		for _, s := range body.List {
			fc.stateStmts[s] = true
		}
	}
	var params []string
	if fn.Recv != nil {
		params = append(params, fc.fieldNames(fn.Recv)...)
	}
	params = append(params, fc.fieldNames(fn.Type.Params)...)
	fmt.Fprintf(&fc.out, "function %s(%s) ", name, strings.Join(params, ", "))
	fc.funcBody(fn.Type, fn.Body)
	fc.out.WriteString("\n")
}

func (fc *funcCompiler) fieldNames(fl *ast.FieldList) []string {
	var names []string
	if fl == nil {
		return nil
	}
	for _, f := range fl.List {
		if len(f.Names) == 0 {
			names = append(names, fc.fresh("_"))
			continue
		}
		for _, n := range f.Names {
			names = append(names, fc.define(n))
		}
	}
	return names
}

var jsReserved = map[string]bool{
	"arguments": true, "await": true, "catch": true, "class": true, "delete": true, "do": true,
	"enum": true, "eval": true, "export": true, "extends": true, "false": true, "finally": true,
	"function": true, "implements": true, "in": true, "instanceof": true, "let": true, "new": true,
	"null": true, "of": true, "private": true, "protected": true, "public": true, "static": true,
	"super": true, "this": true, "throw": true, "true": true, "try": true, "typeof": true,
	"undefined": true, "void": true, "while": true, "with": true, "yield": true, "Object": true,
	"Array": true, "Map": true, "String": true, "Number": true, "Math": true, "Error": true,
}

func (fc *funcCompiler) fresh(base string) string {
	name := base
	if base == "_" || jsReserved[base] {
		name = base + "$"
	}
	for i := 1; fc.usedNames[name]; i++ {
		name = fmt.Sprintf("%s$%d", base, i)
	}
	fc.usedNames[name] = true
	return name
}

// define gives a fresh JS name to the object defined by id. Every Go object
// gets its own name, so shadowing (`x := x`) never hits JS's temporal dead zone.
func (fc *funcCompiler) define(id *ast.Ident) string {
	obj := fc.info.Defs[id]
	if obj == nil {
		return fc.fresh("_")
	}
	name := fc.fresh(id.Name)
	fc.names[obj] = name
	return name
}

func (fc *funcCompiler) temp() string {
	fc.tmp++
	return fmt.Sprintf("$t%d", fc.tmp)
}

func (fc *funcCompiler) line(format string, args ...any) {
	fc.out.WriteString(strings.Repeat("\t", fc.indent))
	fmt.Fprintf(&fc.out, format, args...)
	fc.out.WriteString("\n")
}

// funcBody writes `{ ... }` for a function with the given type and body.
func (fc *funcCompiler) funcBody(ft *ast.FuncType, body *ast.BlockStmt) {
	fr := &frame{}
	if ft.Results != nil {
		for _, f := range ft.Results.List {
			n := len(f.Names)
			if n == 0 {
				n = 1
			}
			fr.nresults += n
			for _, name := range f.Names {
				fr.results = append(fr.results, fc.define(name))
			}
		}
	}
	fr.hasDefer = hasDefer(body)
	fc.frames = append(fc.frames, fr)
	defer func() { fc.frames = fc.frames[:len(fc.frames)-1] }()

	fc.out.WriteString("{\n")
	fc.indent++
	if ft.Results != nil {
		for _, f := range ft.Results.List {
			for _, name := range f.Names {
				fc.line("let %s = %s;", fc.names[fc.info.Defs[name]], fc.zero(fc.info.Defs[name].Type()))
			}
		}
	}
	if fr.hasDefer {
		fc.line("const $defers = [];")
		fc.line("let $returned = false;")
		fc.line("try {")
		fc.indent++
	}
	for _, s := range body.List {
		fc.stmt(s)
	}
	if fr.hasDefer {
		fc.indent--
		fc.line("} finally {")
		fc.indent++
		fc.line("for (let $i = $defers.length - 1; $i >= 0; $i--) $defers[$i]();")
		if len(fr.results) > 0 {
			fc.line("if ($returned) return %s;", fc.resultTuple(fr))
		}
		fc.indent--
		fc.line("}")
	}
	fc.indent--
	fc.out.WriteString(strings.Repeat("\t", fc.indent) + "}")
}

func (fc *funcCompiler) resultTuple(fr *frame) string {
	if len(fr.results) == 1 {
		return fr.results[0]
	}
	return "[" + strings.Join(fr.results, ", ") + "]"
}

func hasDefer(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.DeferStmt:
			found = true
		}
		return !found
	})
	return found
}

func (fc *funcCompiler) frame() *frame {
	return fc.frames[len(fc.frames)-1]
}

// ---- statements ----

func (fc *funcCompiler) block(list []ast.Stmt) {
	fc.indent++
	for _, s := range list {
		fc.stmt(s)
	}
	fc.indent--
}

func (fc *funcCompiler) stmt(s ast.Stmt) {
	switch s := s.(type) {
	case *ast.ExprStmt:
		fc.line("%s;", fc.expr(s.X))
	case *ast.AssignStmt:
		fc.assign(s)
	case *ast.IncDecStmt:
		op := "+"
		if s.Tok == token.DEC {
			op = "-"
		}
		if m, k, ok := fc.mapIndex(s.X); ok {
			fc.line("%s.set(%s, %s %s 1);", m, k, fc.expr(s.X), op)
			return
		}
		fc.line("%s%s%s;", fc.expr(s.X), op, op)
	case *ast.BlockStmt:
		fc.line("{")
		fc.block(s.List)
		fc.line("}")
	case *ast.IfStmt:
		fc.ifStmt(s, false)
	case *ast.ForStmt:
		fc.forStmt(s, "")
	case *ast.RangeStmt:
		fc.rangeStmt(s, "")
	case *ast.SwitchStmt:
		fc.switchStmt(s, "")
	case *ast.ReturnStmt:
		fc.returnStmt(s)
	case *ast.DeclStmt:
		fc.declStmt(s)
	case *ast.DeferStmt:
		fc.line("$defers.push(() => %s);", fc.expr(s.Call))
	case *ast.BranchStmt:
		switch s.Tok {
		case token.BREAK, token.CONTINUE:
			label := ""
			if s.Label != nil {
				label = " " + s.Label.Name
			}
			fc.line("%s%s;", s.Tok, label)
		default:
			fc.c.errorf(s.Pos(), "%s is not supported in templrx components", s.Tok)
		}
	case *ast.LabeledStmt:
		switch inner := s.Stmt.(type) {
		case *ast.ForStmt:
			fc.forStmt(inner, s.Label.Name)
		case *ast.RangeStmt:
			fc.rangeStmt(inner, s.Label.Name)
		case *ast.SwitchStmt:
			fc.switchStmt(inner, s.Label.Name)
		default:
			fc.line("%s:", s.Label.Name)
			fc.stmt(s.Stmt)
		}
	case *ast.EmptyStmt:
	case *ast.GoStmt:
		fc.c.errorf(s.Pos(), "goroutines are not supported in templrx components yet")
	case *ast.SendStmt, *ast.SelectStmt:
		fc.c.errorf(s.Pos(), "channels are not supported in templrx components yet")
	case *ast.TypeSwitchStmt:
		fc.c.errorf(s.Pos(), "type switches are not supported in templrx components yet")
	default:
		fc.c.errorf(s.Pos(), "unsupported statement %T", s)
	}
}

func (fc *funcCompiler) ifStmt(s *ast.IfStmt, isElse bool) {
	if s.Init != nil {
		if isElse {
			fc.out.WriteString("{\n")
		} else {
			fc.line("{")
		}
		fc.indent++
		fc.stmt(s.Init)
		fc.line("if (%s) {", fc.expr(s.Cond))
	} else if isElse {
		fc.out.WriteString(fmt.Sprintf("if (%s) {\n", fc.expr(s.Cond)))
	} else {
		fc.line("if (%s) {", fc.expr(s.Cond))
	}
	fc.block(s.Body.List)
	switch e := s.Else.(type) {
	case nil:
		fc.line("}")
	case *ast.IfStmt:
		fc.out.WriteString(strings.Repeat("\t", fc.indent) + "} else ")
		fc.ifStmt(e, true)
	case *ast.BlockStmt:
		fc.line("} else {")
		fc.block(e.List)
		fc.line("}")
	}
	if s.Init != nil {
		fc.indent--
		fc.line("}")
	}
}

func labelPrefix(label string) string {
	if label == "" {
		return ""
	}
	return label + ": "
}

func (fc *funcCompiler) forStmt(s *ast.ForStmt, label string) {
	// Declaring the loop variables in the head of a JS `for (let ...)` gives
	// them per-iteration copies, matching Go 1.22 semantics for closures.
	init := ""
	if s.Init != nil {
		init = strings.TrimSpace(fc.capture(func() { fc.stmt(s.Init) }))
	}
	wrapped := strings.Contains(init, "\n")
	if wrapped {
		fc.line("{")
		fc.indent++
		fc.line("%s", init)
		init = ""
	}
	init = strings.TrimSuffix(init, ";")
	cond := ""
	if s.Cond != nil {
		cond = fc.expr(s.Cond)
	}
	post := ""
	if s.Post != nil {
		post = strings.TrimSuffix(strings.TrimSpace(fc.capture(func() { fc.stmt(s.Post) })), ";")
	}
	fc.line("%sfor (%s; %s; %s) {", labelPrefix(label), init, cond, post)
	fc.block(s.Body.List)
	fc.line("}")
	if wrapped {
		fc.indent--
		fc.line("}")
	}
}

func (fc *funcCompiler) capture(f func()) string {
	saved := fc.out
	savedIndent := fc.indent
	fc.out = strings.Builder{}
	fc.indent = 0
	f()
	s := fc.out.String()
	fc.out = saved
	fc.indent = savedIndent
	return s
}

func (fc *funcCompiler) rangeStmt(s *ast.RangeStmt, label string) {
	t := fc.info.TypeOf(s.X).Underlying()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem().Underlying()
	}
	x := fc.expr(s.X)
	src := fc.temp()
	fc.line("{")
	fc.indent++
	fc.line("const %s = %s;", src, x)

	bind := func(e ast.Expr, value string) {
		if e == nil {
			return
		}
		if id, ok := e.(*ast.Ident); ok && id.Name == "_" {
			return
		}
		if s.Tok == token.DEFINE {
			fc.line("const %s = %s;", fc.define(e.(*ast.Ident)), value)
		} else {
			fc.line("%s = %s;", fc.expr(e), value)
		}
	}

	switch t := t.(type) {
	case *types.Basic:
		i := fc.temp()
		if t.Info()&types.IsString != 0 {
			r := fc.temp()
			fc.line("%sfor (const [%s, %s] of $b.runes(%s)) {", labelPrefix(label), i, r, src)
			fc.indent++
			bind(s.Key, i)
			bind(s.Value, r)
		} else {
			fc.line("%sfor (let %s = 0; %s < %s; %s++) {", labelPrefix(label), i, i, src, i)
			fc.indent++
			bind(s.Key, i)
		}
	case *types.Slice, *types.Array:
		i := fc.temp()
		fc.line("%sfor (let %s = 0; %s < $b.len(%s); %s++) {", labelPrefix(label), i, i, src, i)
		fc.indent++
		bind(s.Key, i)
		elem := t.(interface{ Elem() types.Type }).Elem()
		bind(s.Value, fc.copyIfStruct(elem, fmt.Sprintf("%s[%s]", src, i)))
	case *types.Map:
		k, v := fc.temp(), fc.temp()
		fc.line("%sfor (const [%s, %s] of $b.mapEntries(%s)) {", labelPrefix(label), k, v, src)
		fc.indent++
		bind(s.Key, k)
		bind(s.Value, fc.copyIfStruct(t.Elem(), v))
	default:
		fc.c.errorf(s.Pos(), "range over %s is not supported in templrx components", t)
		fc.line("{")
		fc.indent++
	}
	fc.block(s.Body.List)
	fc.indent--
	fc.line("}")
	fc.indent--
	fc.line("}")
}

func (fc *funcCompiler) switchStmt(s *ast.SwitchStmt, label string) {
	fc.line("{")
	fc.indent++
	if s.Init != nil {
		fc.stmt(s.Init)
	}
	tag := ""
	var tagType types.Type
	if s.Tag != nil {
		tag = fc.temp()
		tagType = fc.info.TypeOf(s.Tag)
		fc.line("const %s = %s;", tag, fc.expr(s.Tag))
	}
	fc.line("%sswitch (true) {", labelPrefix(label))
	fc.indent++
	for _, cs := range s.Body.List {
		cc := cs.(*ast.CaseClause)
		if cc.List == nil {
			fc.line("default: {")
		} else {
			conds := make([]string, len(cc.List))
			for i, e := range cc.List {
				if tag == "" {
					conds[i] = fc.expr(e)
				} else {
					conds[i] = fc.equal(tag, fc.expr(e), tagType)
				}
			}
			fc.line("case (%s): {", strings.Join(conds, " || "))
		}
		for _, st := range cc.Body {
			if br, ok := st.(*ast.BranchStmt); ok && br.Tok == token.FALLTHROUGH {
				fc.c.errorf(br.Pos(), "fallthrough is not supported in templrx components")
			}
		}
		fc.block(cc.Body)
		fc.indent++
		fc.line("break;")
		fc.indent--
		fc.line("}")
	}
	fc.indent--
	fc.line("}")
	fc.indent--
	fc.line("}")
}

func (fc *funcCompiler) returnStmt(s *ast.ReturnStmt) {
	fr := fc.frame()
	var value string
	switch {
	case len(s.Results) == 0 && len(fr.results) > 0:
		value = fc.resultTuple(fr)
	case len(s.Results) == 0:
		fc.line("return;")
		return
	case len(s.Results) == 1 && fr.nresults > 1:
		value = fc.expr(s.Results[0]) // a call returning a tuple
	case len(s.Results) == 1:
		value = fc.valueCopy(s.Results[0])
	default:
		parts := make([]string, len(s.Results))
		for i, r := range s.Results {
			parts[i] = fc.valueCopy(r)
		}
		value = "[" + strings.Join(parts, ", ") + "]"
	}
	if fr.hasDefer && len(fr.results) > 0 {
		if len(fr.results) == 1 {
			fc.line("%s = %s;", fr.results[0], value)
		} else {
			fc.line("[%s] = %s;", strings.Join(fr.results, ", "), value)
		}
		fc.line("$returned = true;")
		fc.line("return %s;", fc.resultTuple(fr))
		return
	}
	fc.line("return %s;", value)
}

func (fc *funcCompiler) declStmt(s *ast.DeclStmt) {
	gd := s.Decl.(*ast.GenDecl)
	if gd.Tok != token.VAR {
		return // consts are inlined, types need no runtime representation
	}
	for _, spec := range gd.Specs {
		vs := spec.(*ast.ValueSpec)
		switch {
		case len(vs.Values) == 0:
			for _, n := range vs.Names {
				fc.line("let %s = %s;", fc.define(n), fc.zero(fc.info.Defs[n].Type()))
			}
		case len(vs.Values) == len(vs.Names):
			vals := make([]string, len(vs.Values))
			for i, v := range vs.Values {
				vals[i] = fc.valueCopy(v)
			}
			for i, n := range vs.Names {
				fc.line("let %s = %s;", fc.define(n), vals[i])
			}
		default:
			val := fc.expr(vs.Values[0])
			names := make([]string, len(vs.Names))
			for i, n := range vs.Names {
				names[i] = fc.define(n)
			}
			fc.line("let [%s] = %s;", strings.Join(names, ", "), val)
		}
	}
}

func (fc *funcCompiler) isStateCall(e ast.Expr) (string, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return "", false
	}
	for _, name := range []string{"State", "PersistedState"} {
		if isPkgFunc(fc.info, call.Fun, TemplrxPath, name) {
			return name, true
		}
	}
	return "", false
}

func (fc *funcCompiler) assign(s *ast.AssignStmt) {
	// {{ x := templrx.State(v) }}
	if len(s.Rhs) == 1 {
		if kind, ok := fc.isStateCall(s.Rhs[0]); ok {
			if s.Tok != token.DEFINE || len(s.Lhs) != 1 || !fc.stateStmts[s] {
				fc.c.errorf(s.Pos(), "templrx.%s must be assigned with := at the top level of a component", kind)
				return
			}
			id := s.Lhs[0].(*ast.Ident)
			args := s.Rhs[0].(*ast.CallExpr).Args
			if kind == "PersistedState" {
				// Persisted values are stored as JSON in localStorage and
				// decoded back into their Go representation.
				t := fc.info.TypeOf(s.Rhs[0])
				if err := storable(t); err != nil {
					fc.c.errorf(s.Pos(), "templrx.PersistedState cannot store %s: %v", t, err)
					return
				}
				decode := decoder(t, 0)
				if decode == "" {
					decode = "null"
				}
				key := fc.expr(args[0])
				init := fc.valueCopy(args[1])
				name := fc.define(id)
				fc.states[fc.info.Defs[id]] = true
				fc.line("const %s = $templrx.persistedState(%s, () => %s, %s);", name, key, init, decode)
				return
			}
			init := fc.valueCopy(args[0])
			name := fc.define(id)
			fc.states[fc.info.Defs[id]] = true
			fc.line("const %s = $templrx.state(() => %s);", name, init)
			return
		}
	}
	for _, r := range s.Rhs {
		if kind, ok := fc.isStateCall(r); ok {
			fc.c.errorf(r.Pos(), "templrx.%s must be assigned with := to a single variable", kind)
			return
		}
	}

	switch s.Tok {
	case token.DEFINE, token.ASSIGN:
	default:
		// x op= y
		op := strings.TrimSuffix(s.Tok.String(), "=")
		lhs, rhs := s.Lhs[0], s.Rhs[0]
		value := fc.binary(op, fc.expr(lhs), fc.expr(rhs), fc.info.TypeOf(lhs))
		if m, k, ok := fc.mapIndex(lhs); ok {
			fc.line("%s.set(%s, %s);", m, k, value)
			return
		}
		fc.line("%s = %s;", fc.expr(lhs), value)
		return
	}

	// Declare the new variables of := first, then assign.
	var decls []string
	lhs := make([]string, len(s.Lhs))
	hasMap := false
	for i, l := range s.Lhs {
		if id, ok := l.(*ast.Ident); ok {
			if id.Name == "_" {
				lhs[i] = ""
				continue
			}
			if s.Tok == token.DEFINE && fc.info.Defs[id] != nil {
				name := fc.define(id)
				decls = append(decls, name)
				lhs[i] = name
				continue
			}
		}
		if _, _, ok := fc.mapIndex(l); ok {
			hasMap = true
		}
		lhs[i] = fc.expr(l)
	}

	// Comma-ok forms.
	if len(s.Lhs) == 2 && len(s.Rhs) == 1 {
		switch r := ast.Unparen(s.Rhs[0]).(type) {
		case *ast.IndexExpr:
			if mt, ok := fc.info.TypeOf(r.X).Underlying().(*types.Map); ok {
				fc.declare(decls)
				fc.line("[%s] = $b.mapGet2(%s, %s, %s);", strings.Join(lhs, ", "), fc.expr(r.X), fc.expr(r.Index), fc.zero(mt.Elem()))
				return
			}
		case *ast.TypeAssertExpr:
			js, ok := fc.webAPIAssertion(r, true)
			if !ok {
				fc.c.errorf(r.Pos(), "type assertions are only supported to webapi interfaces in templrx components")
				return
			}
			fc.declare(decls)
			fc.line("[%s] = %s;", strings.Join(lhs, ", "), js)
			return
		case *ast.UnaryExpr:
			if r.Op == token.ARROW {
				fc.c.errorf(r.Pos(), "channels are not supported in templrx components yet")
				return
			}
		}
	}

	if len(s.Lhs) == 1 {
		value := fc.valueCopy(s.Rhs[0])
		if m, k, ok := fc.mapIndex(s.Lhs[0]); ok {
			fc.line("%s.set(%s, %s);", m, k, value)
			return
		}
		if lhs[0] == "" {
			fc.line("%s;", value)
			return
		}
		if len(decls) == 1 {
			fc.line("let %s = %s;", decls[0], value)
			return
		}
		fc.line("%s = %s;", lhs[0], value)
		return
	}

	var rhs string
	if len(s.Rhs) == 1 {
		rhs = fc.expr(s.Rhs[0])
	} else {
		parts := make([]string, len(s.Rhs))
		for i, r := range s.Rhs {
			parts[i] = fc.valueCopy(r)
		}
		rhs = "[" + strings.Join(parts, ", ") + "]"
	}
	fc.declare(decls)
	if !hasMap {
		fc.line("[%s] = %s;", strings.Join(lhs, ", "), rhs)
		return
	}
	tmp := fc.temp()
	fc.line("const %s = %s;", tmp, rhs)
	for i, l := range s.Lhs {
		if lhs[i] == "" {
			continue
		}
		if m, k, ok := fc.mapIndex(l); ok {
			fc.line("%s.set(%s, %s[%d]);", m, k, tmp, i)
		} else {
			fc.line("%s = %s[%d];", lhs[i], tmp, i)
		}
	}
}

func (fc *funcCompiler) declare(names []string) {
	if len(names) > 0 {
		fc.line("let %s;", strings.Join(names, ", "))
	}
}

// mapIndex reports whether e is m[k] on a map and returns the compiled parts.
func (fc *funcCompiler) mapIndex(e ast.Expr) (string, string, bool) {
	ie, ok := ast.Unparen(e).(*ast.IndexExpr)
	if !ok {
		return "", "", false
	}
	if _, ok := fc.info.TypeOf(ie.X).Underlying().(*types.Map); !ok {
		return "", "", false
	}
	return fc.expr(ie.X), fc.expr(ie.Index), true
}
