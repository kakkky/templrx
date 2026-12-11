package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

func TestTranspile(t *testing.T) {
	tests := []struct {
		name string
		// src is the source of the package example.com/app/a (testdata/a/a.go),
		// one line per element. All functions and variables of the package are
		// translated.
		src []string
		// deps are the packages of the same module that a imports, mapping paths
		// from testdata to sources (one line per element like src). Only a is
		// translated.
		deps map[string][]string
		// want are the translated declarations of a, one line of JS per element.
		want []string
		// wantImports are the paths of the packages the translated declarations
		// of a import, with duplicates since they are appended on every reference.
		wantImports []string
		// wantErr are the strings in the error, one per error of a declaration.
		wantErr []string
	}{
		{
			name: "translates expression statements and returns",
			src: []string{
				"package a",
				"",
				"func f() int {",
				`	g()`,
				`	return 1`,
				"}",
				"",
				"func g() {}",
			},
			want: []string{
				"export function f() {",
				"g();",
				"return 1;",
				"}",
				"",
				"export function g() {",
				"}",
				"",
				"",
			},
		},
		{
			name: "returns no value, one value or multiple values as an array",
			src: []string{
				"package a",
				"",
				"func none() {",
				`	return`,
				"}",
				"",
				"func one() int {",
				`	return 1`,
				"}",
				"",
				"func two() (int, string) {",
				`	return 1, "a"`,
				"}",
			},
			want: []string{
				"export function none() {",
				"return;",
				"}",
				"",
				"export function one() {",
				"return 1;",
				"}",
				"",
				"export function two() {",
				`return [1, "a"];`,
				"}",
				"",
				"",
			},
		},
		{
			name: "names parameters by the positions of their declarations",
			src: []string{
				"package a",
				"",
				"func f(a, b int, c string) int {",
				`	return g(a, b, c)`,
				"}",
				"",
				"func g(int, int, string) int {",
				`	return 0`,
				"}",
				"",
				"func h(_ int, _ string) {}",
			},
			want: []string{
				"export function f(a$18, b$21, c$28) {",
				"return g(a$18, b$21, c$28);",
				"}",
				"",
				"export function g(_$73, _$78, _$83) {",
				"return 0;",
				"}",
				"",
				"export function h(_$117, _$124) {",
				"}",
				"",
				"",
			},
		},
		{
			name: "translates methods with their receivers as the first parameters",
			src: []string{
				"package a",
				"",
				"type T struct{}",
				"",
				"func (t T) Value(x int) int {",
				`	return x`,
				"}",
				"",
				"func (t *T) Pointer() {}",
				"",
				"func (T) Unnamed() {}",
				"",
				"type List[E any] struct{}",
				"",
				"func (l List[E]) Len() int {",
				`	return 0`,
				"}",
			},
			want: []string{
				"export function T$Value(t$34, x$45) {",
				"return x$45;",
				"}",
				"",
				"export function T$Pointer(t$77) {",
				"}",
				"",
				"export function T$Unnamed(_$103) {",
				"}",
				"",
				"export function List$Len(l$153) {",
				"return 0;",
				"}",
				"",
				"",
			},
		},
		{
			name: "appends $ to the names of package-level declarations reserved in JS",
			src: []string{
				"package a",
				"",
				"var Map = delete()",
				"",
				"func delete() int {",
				`	return class(Object)`,
				"}",
				"",
				"func class(x int) int {",
				`	return x`,
				"}",
				"",
				"var Object int",
			},
			want: []string{
				"export function delete$() {",
				"return class$(Object$);",
				"}",
				"",
				"export function class$(x$87) {",
				"return x$87;",
				"}",
				"",
				"export let Object$ = 0;",
				"export let Map$ = delete$();",
				"",
			},
		},
		{
			name: "keeps parentheses",
			src: []string{
				"package a",
				"",
				"func f(x int) int {",
				`	return (x)`,
				"}",
				"",
				"func g() int {",
				`	return (f)(1)`,
				"}",
			},
			want: []string{
				"export function f(x$18) {",
				"return (x$18);",
				"}",
				"",
				"export function g() {",
				"return (f)(1);",
				"}",
				"",
				"",
			},
		},
		{
			name: "embeds boolean constants",
			src: []string{
				"package a",
				"",
				"type Flag bool",
				"",
				"const B = true",
				"",
				"const F Flag = false",
				"",
				"func use(a, b bool, c Flag) {}",
				"",
				"func f() {",
				`	use(true, B, F)`,
				"}",
			},
			want: []string{
				"export function use(a$74, b$77, c$85) {",
				"}",
				"",
				"export function f() {",
				"use(true, true, false);",
				"}",
				"",
				"",
			},
		},
		{
			name: "embeds string constants as JS string literals",
			src: []string{
				"package a",
				"",
				`const S = "hi"`,
				"",
				"func use(a, b, c, d, e string) {}",
				"",
				"func f() {",
				"\tuse(S, \"a\\\"b\\\\c\\n\\t\", \"日本語\", `raw\\n`, \"<&>\")",
				"}",
			},
			want: []string{
				"export function use(a$36, b$39, c$42, d$45, e$48) {",
				"}",
				"",
				"export function f() {",
				`use("hi", "a\"b\\c\n\t", "日本語", "raw\\n", "\u003c\u0026\u003e");`,
				"}",
				"",
				"",
			},
		},
		{
			name: "embeds integer constants",
			src: []string{
				"package a",
				"",
				"const Max = 10",
				"",
				"const (",
				`	Zero = iota`,
				`	One`,
				")",
				"",
				"func use(a, b, c, d, e, f, g, h int) {}",
				"",
				"func f() {",
				`	use(0, 42, -1, 0xff, Max*2+1, 'a', int(int64(3)), One)`,
				"}",
			},
			want: []string{
				"export function use(a$65, b$68, c$71, d$74, e$77, f$80, g$83, h$86) {",
				"}",
				"",
				"export function f() {",
				"use(0, 42, -1, 255, 21, 97, 3, 1);",
				"}",
				"",
				"",
			},
		},
		{
			name: "embeds floating-point constants",
			src: []string{
				"package a",
				"",
				"func use(a, b, c, d, e, f float64) {}",
				"",
				"func f() {",
				`	use(1.5, 0.1, 1e21, -2.5, float64(1), 1/3.0)`,
				"}",
			},
			want: []string{
				"export function use(a$20, b$23, c$26, d$29, e$32, f$35) {",
				"}",
				"",
				"export function f() {",
				"use(1.5, 0.1, 1e+21, -2.5, 1, 0.3333333333333333);",
				"}",
				"",
				"",
			},
		},
		{
			name: "embeds constants computed by builtins and constants of other packages",
			src: []string{
				"package a",
				"",
				"import (",
				`	"math"`,
				`	"time"`,
				")",
				"",
				"func use(a int, b time.Duration, c float64) {}",
				"",
				"func f() {",
				`	use(len("abc"), time.Second, math.Pi)`,
				"}",
			},
			want: []string{
				"export function use(a$48, b$55, c$72) {",
				"}",
				"",
				"export function f() {",
				"use(3, 1000000000, 3.141592653589793);",
				"}",
				"",
				"",
			},
		},
		{
			name: "reports complex constants as unsupported",
			src: []string{
				"package a",
				"",
				"func f() complex128 {",
				`	return 1i`,
				"}",
			},
			wantErr: []string{"a.go:4:9: unsupported constant (0 + 1i)"},
		},
		{
			name: "translates nil to null",
			src: []string{
				"package a",
				"",
				"func f() *int {",
				`	return nil`,
				"}",
				"",
				"func g() error {",
				`	return nil`,
				"}",
			},
			want: []string{
				"export function f() {",
				"return null;",
				"}",
				"",
				"export function g() {",
				"return null;",
				"}",
				"",
				"",
			},
		},
		{
			name: "refers to package-level declarations by their names and to parameters by the positions",
			src: []string{
				"package a",
				"",
				"var x int",
				"",
				"func f() int {",
				`	return g(x, h)`,
				"}",
				"",
				"// The parameter x gets a name distinct from the package-level x.",
				"func g(x int, fn func() int) int {",
				`	return x`,
				"}",
				"",
				"func h() int {",
				`	return 0`,
				"}",
			},
			want: []string{
				"export function f() {",
				"return g(x, h);",
				"}",
				"",
				"export function g(x$129, fn$136) {",
				"return x$129;",
				"}",
				"",
				"export function h() {",
				"return 0;",
				"}",
				"",
				"export let x = 0;",
				"",
			},
		},
		{
			name: "reports builtins and type conversions as unsupported identifiers",
			src: []string{
				"package a",
				"",
				"type MyInt int",
				"",
				"func f(s string) int {",
				`	return len(s)`,
				"}",
				"",
				"func g(x int) MyInt {",
				`	return MyInt(x)`,
				"}",
			},
			wantErr: []string{
				"a.go:6:9: unsupported identifier len",
				"a.go:10:9: unsupported identifier MyInt",
			},
		},
		{
			name: "imports other packages for qualified identifiers each time they are referenced",
			src: []string{
				"package a",
				"",
				"import (",
				`	"os"`,
				`	"strings"`,
				")",
				"",
				"func f() string {",
				`	return strings.ToUpper(strings.ToLower("A"))`,
				"}",
				"",
				"func g() []string {",
				`	return os.Args`,
				"}",
			},
			want: []string{
				"export function f() {",
				`return $strings.ToUpper($strings.ToLower("A"));`,
				"}",
				"",
				"export function g() {",
				"return $os.Args;",
				"}",
				"",
				"",
			},
			wantImports: []string{"strings", "strings", "os"},
		},
		{
			name: "imports packages in the same module",
			src: []string{
				"package a",
				"",
				`import "example.com/app/ui"`,
				"",
				"func f() string {",
				`	return ui.Icon(ui.Name)`,
				"}",
			},
			deps: map[string][]string{
				"ui/ui.go": {
					"package ui",
					"",
					`var Name = "star"`,
					"",
					"func Icon(name string) string {",
					`	return name`,
					"}",
				},
			},
			want: []string{
				"export function f() {",
				"return $example$2ecom$2fapp$2fui.Icon($example$2ecom$2fapp$2fui.Name);",
				"}",
				"",
				"",
			},
			wantImports: []string{"example.com/app/ui", "example.com/app/ui"},
		},
		{
			name: "imports packages by their paths regardless of their names in the file",
			src: []string{
				"package a",
				"",
				"import (",
				`	o "os"`,
				`	. "strings"`,
				")",
				"",
				"func f() string {",
				`	return ToUpper("a")`,
				"}",
				"",
				"func g() []string {",
				`	return o.Args`,
				"}",
			},
			want: []string{
				"export function f() {",
				`return $strings.ToUpper("a");`,
				"}",
				"",
				"export function g() {",
				"return $os.Args;",
				"}",
				"",
				"",
			},
			wantImports: []string{"strings", "os"},
		},
		{
			name: "escapes package paths into distinct aliases",
			src: []string{
				"package a",
				"",
				"import (",
				`	"example.com/app/foo/bar"`,
				`	"example.com/app/foo-bar"`,
				`	"example.com/app/foo_bar"`,
				`	"example.com/app/p+q"`,
				`	"example.com/app/x~y"`,
				")",
				"",
				"func f() {",
				`	bar.F()`,
				`	foobar.F()`,
				`	foo_bar.F()`,
				`	pq.F()`,
				`	xy.F()`,
				"}",
			},
			deps: map[string][]string{
				"foo/bar/x.go": {
					"package bar",
					"",
					"func F() {}",
				},
				"foo-bar/x.go": {
					"package foobar",
					"",
					"func F() {}",
				},
				"foo_bar/x.go": {
					"package foo_bar",
					"",
					"func F() {}",
				},
				"p+q/x.go": {
					"package pq",
					"",
					"func F() {}",
				},
				"x~y/x.go": {
					"package xy",
					"",
					"func F() {}",
				},
			},
			want: []string{
				"export function f() {",
				"$example$2ecom$2fapp$2ffoo$2fbar.F();",
				"$example$2ecom$2fapp$2ffoo$2dbar.F();",
				"$example$2ecom$2fapp$2ffoo_bar.F();",
				"$example$2ecom$2fapp$2fp$2bq.F();",
				"$example$2ecom$2fapp$2fx$7ey.F();",
				"}",
				"",
				"",
			},
			wantImports: []string{"example.com/app/foo/bar", "example.com/app/foo-bar", "example.com/app/foo_bar", "example.com/app/p+q", "example.com/app/x~y"},
		},
		{
			name: "reports type conversions, fields and methods of other packages or values as unsupported",
			src: []string{
				"package a",
				"",
				`import "time"`,
				"",
				"type P struct{ X int }",
				"",
				"func (p P) M() {}",
				"",
				"func f(n int64) time.Duration {",
				`	return time.Duration(n)`,
				"}",
				"",
				"func g(p P) int {",
				`	return p.X`,
				"}",
				"",
				"func h(p P) {",
				`	p.M()`,
				"}",
			},
			wantErr: []string{
				"a.go:10:14: unsupported identifier Duration",
				"a.go:14:9: unsupported selector X",
				"a.go:18:2: unsupported selector M",
			},
		},
		{
			name: "translates calls to generic functions without type arguments",
			src: []string{
				"package a",
				"",
				"func id[T any](x T) T {",
				`	return x`,
				"}",
				"",
				"func f() int {",
				`	return id(1)`,
				"}",
			},
			want: []string{
				"export function id(x$26) {",
				"return x$26;",
				"}",
				"",
				"export function f() {",
				"return id(1);",
				"}",
				"",
				"",
			},
		},
		{
			name: "reports unsupported statements with their positions, only the first one in each declaration",
			src: []string{
				"package a",
				"",
				"var x int",
				"",
				"func goStmt() {",
				`	go goStmt()`,
				"}",
				"",
				"func ifStmt() {",
				`	if true {`,
				`	}`,
				"}",
				"",
				"func define() {",
				`	y := 1`,
				`	_ = y`,
				"}",
				"",
				"func assign() {",
				`	x = 1`,
				"}",
				"",
				"func declare() {",
				`	var y int`,
				`	_ = y`,
				"}",
				"",
				"func forStmt() {",
				`	for {`,
				`	}`,
				"}",
				"",
				"func deferStmt() {",
				`	defer deferStmt()`,
				`	go deferStmt()`,
				"}",
			},
			wantErr: []string{
				"a.go:6:2: unsupported statement *ast.GoStmt",
				"a.go:10:2: unsupported statement *ast.IfStmt",
				"a.go:15:2: unsupported statement *ast.AssignStmt",
				"a.go:20:2: unsupported statement *ast.AssignStmt",
				"a.go:24:2: unsupported statement *ast.DeclStmt",
				"a.go:29:2: unsupported statement *ast.ForStmt",
				"a.go:34:2: unsupported statement *ast.DeferStmt",
			},
		},
		{
			name: "reports unsupported expressions with their positions",
			src: []string{
				"package a",
				"",
				"func id[T any](x T) T {",
				`	return x`,
				"}",
				"",
				"func binary(a, b int) int {",
				`	return a + b`,
				"}",
				"",
				"func unary(a int) int {",
				`	return -a`,
				"}",
				"",
				"func composite(a int) []int {",
				`	return []int{a}`,
				"}",
				"",
				"func index(s []int) int {",
				`	return s[0]`,
				"}",
				"",
				"func star(p *int) int {",
				`	return *p`,
				"}",
				"",
				"func typeArgs() int {",
				`	return id[int](1)`,
				"}",
			},
			wantErr: []string{
				"a.go:8:9: unsupported expression *ast.BinaryExpr",
				"a.go:12:9: unsupported expression *ast.UnaryExpr",
				"a.go:16:9: unsupported expression *ast.CompositeLit",
				"a.go:20:9: unsupported expression *ast.IndexExpr",
				"a.go:24:9: unsupported expression *ast.StarExpr",
				"a.go:28:9: unsupported expression *ast.IndexExpr",
			},
		},
		{
			name: "translates function literals",
			src: []string{
				"package a",
				"",
				"func f() func(int) int {",
				`	return func(x int) int {`,
				`		return x`,
				`	}`,
				"}",
			},
			want: []string{
				"export function f() {",
				"return function(x$49) {",
				"return x$49;",
				"};",
				"}",
				"",
				"",
			},
		},
		{
			name: "translates State and PersistedState in component bodies into State objects read through .value",
			src: []string{
				"package a",
				"",
				"import (",
				`	"github.com/a-h/templ"`,
				`	templruntime "github.com/a-h/templ/runtime"`,
				"",
				`	"github.com/kakkky/templrx"`,
				`	templrxruntime "github.com/kakkky/templrx/runtime"`,
				")",
				"",
				"func Counter(start int) templ.Component {",
				`	return templrxruntime.Component("example.com/app/a.Counter", nil, templruntime.GeneratedTemplate(func(in templruntime.GeneratedComponentInput) error {`,
				`		n := templrx.State(start)`,
				`		v := templrx.PersistedState[string]("key", "a")`,
				`		show(n, v)`,
				`		show(func() int { return n }(), v)`,
				`		return nil`,
				`	}))`,
				"}",
				"",
				"func show(n int, v string) {}",
			},
			want: []string{
				"export function Counter(start$187) {",
				`return $github$2ecom$2fkakkky$2ftemplrx$2fruntime.Component("example.com/app/a.Counter", null, $github$2ecom$2fa$2dh$2ftempl$2fruntime.GeneratedTemplate(function(in$319) {`,
				"const n$370 = $github$2ecom$2fkakkky$2ftemplrx.State(() => (start$187));",
				`const v$398 = $github$2ecom$2fkakkky$2ftemplrx.PersistedState("key", () => ("a"));`,
				"show(n$370.value, v$398.value);",
				"show(function() {",
				"return n$370.value;",
				"}(), v$398.value);",
				"return null;",
				"}));",
				"}",
				"",
				"export function show(n$527, v$534) {",
				"}",
				"",
				"",
			},
			wantImports: []string{
				"github.com/kakkky/templrx/runtime",
				"github.com/a-h/templ/runtime",
				"github.com/kakkky/templrx",
				"github.com/kakkky/templrx",
			},
		},
		{
			name: "translates State assigned with = as other assignments",
			src: []string{
				"package a",
				"",
				`import "github.com/kakkky/templrx"`,
				"",
				"var n int",
				"",
				"func f() {",
				`	n = templrx.State(0)`,
				"}",
			},
			wantErr: []string{
				"a.go:8:2: unsupported statement *ast.AssignStmt",
			},
		},
		{
			name: "initializes variables without initializers with zero values",
			src: []string{
				"package a",
				"",
				"type S string",
				"",
				"var (",
				`	b  bool`,
				`	i  int`,
				`	f  float64`,
				`	s  string`,
				`	n  S`,
				`	p  *int`,
				`	sl []int`,
				`	m  map[string]int`,
				`	fn func()`,
				`	a  any`,
				`	e  error`,
				`	ch chan int`,
				")",
			},
			want: []string{
				"export let b = false;",
				"export let i = 0;",
				"export let f = 0;",
				`export let s = "";`,
				`export let n = "";`,
				"export let p = null;",
				"export let sl = null;",
				"export let m = null;",
				"export let fn = null;",
				"export let a = null;",
				"export let e = null;",
				"export let ch = null;",
				"",
			},
		},
		{
			name: "reports variables whose zero values are not supported",
			src: []string{
				"package a",
				"",
				"var v struct{ X int }",
				"",
				"var arr [2]int",
			},
			wantErr: []string{
				"a.go:3:5: unsupported zero value of struct{X int}",
				"a.go:5:5: unsupported zero value of [2]int",
			},
		},
		{
			name: "initializes variables with initializers in the order Go initializes them",
			src: []string{
				"package a",
				"",
				"var x = y",
				"",
				"var y = f()",
				"",
				"var a, b = pair()",
				"",
				"var _, c = pair()",
				"",
				`var d, e = 1, "e"`,
				"",
				"func f() int {",
				`	return 0`,
				"}",
				"",
				"func pair() (int, int) {",
				`	return 1, 2`,
				"}",
			},
			want: []string{
				"export function f() {",
				"return 0;",
				"}",
				"",
				"export function pair() {",
				"return [1, 2];",
				"}",
				"",
				"export let y = f();",
				"export let x = y;",
				"export let [a, b] = pair();",
				"export let [, c] = pair();",
				"export let d = 1;",
				`export let e = "e";`,
				"",
			},
		},
	}
	root, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overlay := map[string][]byte{filepath.Join(root, "a", "a.go"): []byte(strings.Join(tt.src, "\n"))}
			patterns := []string{"./a"}
			for path, src := range tt.deps {
				overlay[filepath.Join(root, path)] = []byte(strings.Join(src, "\n"))
				patterns = append(patterns, "./"+filepath.Dir(path))
			}
			pkgs, err := packages.Load(&packages.Config{
				Dir:     "testdata",
				Mode:    packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
				Overlay: overlay,
			}, patterns...)
			if err != nil {
				t.Fatal(err)
			}
			var pkg *packages.Package
			for _, p := range pkgs {
				for _, e := range p.Errors {
					t.Fatal(e)
				}
				if p.PkgPath == "example.com/app/a" {
					pkg = p
				}
			}

			// parse collects declarations by following dependencies, but this
			// translates all declarations of a.
			pp := &parsedPkg{pkg: pkg, varInits: pkg.TypesInfo.InitOrder}
			for _, file := range pkg.Syntax {
				for _, d := range file.Decls {
					switch d := d.(type) {
					case *ast.FuncDecl:
						pp.funcs = append(pp.funcs, d)
					case *ast.GenDecl:
						if d.Tok != token.VAR {
							continue
						}
						for _, spec := range d.Specs {
							if spec := spec.(*ast.ValueSpec); len(spec.Values) == 0 {
								for _, name := range spec.Names {
									pp.vars = append(pp.vars, pkg.TypesInfo.Defs[name].(*types.Var))
								}
							}
						}
					}
				}
			}

			modules, err := transpile([]*parsedPkg{pp})
			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("err = nil, want %q", tt.wantErr)
				}
				if n := len(strings.Split(err.Error(), "\n")); n != len(tt.wantErr) {
					t.Errorf("err = %q, want %d errors", err, len(tt.wantErr))
				}
				for _, want := range tt.wantErr {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("err = %q, want it to contain %q", err, want)
					}
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			m := modules["example.com/app/a"]
			if got, want := strings.Join(m.decls, ""), strings.Join(tt.want, "\n"); got != want {
				t.Errorf("decls =\n%s\nwant\n%s", got, want)
			}
			if !slices.Equal(m.imports, tt.wantImports) {
				t.Errorf("imports = %q, want %q", m.imports, tt.wantImports)
			}
		})
	}
}
