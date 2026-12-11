package compiler

import (
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// parsedDecls are the declarations of a parsedPkg by their names.
type parsedDecls struct {
	// funcs are the names of functions, "ReceiverType.Name" for methods.
	funcs []string
	// vars are the names of variables without initializers.
	vars []string
	// varInits are the names on the left of each initialization ("a, b").
	varInits []string
}

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		// files maps paths from testdata (whose go.mod is example.com/app) to
		// sources, one line per element. All packages with files are loaded.
		files map[string][]string
		// want maps package paths to the declarations collected in them,
		// without packages from which nothing is collected.
		want map[string]parsedDecls
	}{
		{
			name: "collects the functions and variables reachable from components",
			files: map[string][]string{
				"a/a.go": {
					"package a",
					"",
					"import (",
					`	"github.com/a-h/templ"`,
					"",
					`	templrxruntime "github.com/kakkky/templrx/runtime"`,
					")",
					"",
					"var greeting = message()",
					"",
					"var empty string",
					"",
					"func Counter() templ.Component {",
					`	return templrxruntime.Component("example.com/app/a.Counter", nil, view(greeting, empty))`,
					"}",
					"",
					"func view(s, t string) templ.Component {",
					"	return nil",
					"}",
					"",
					"func message() string {",
					`	return "hello"`,
					"}",
					"",
					"func unused() templ.Component {",
					`	return view("", "")`,
					"}",
				},
			},
			want: map[string]parsedDecls{
				"example.com/app/a": {
					funcs:    []string{"Counter", "view", "message"},
					vars:     []string{"empty"},
					varInits: []string{"greeting"},
				},
			},
		},
		{
			name: "finds components only in the form binder writes",
			files: map[string][]string{
				"a/a.go": {
					"package a",
					"",
					"import (",
					`	"github.com/a-h/templ"`,
					`	templruntime "github.com/a-h/templ/runtime"`,
					"",
					`	templrxruntime "github.com/kakkky/templrx/runtime"`,
					")",
					"",
					"func Counter() templ.Component {",
					`	return templrxruntime.Component("example.com/app/a.Counter", nil, view())`,
					"}",
					"",
					"// Another statement precedes the return.",
					"func notOnlyReturn() templ.Component {",
					"	view()",
					`	return templrxruntime.Component("example.com/app/a.X", nil, other())`,
					"}",
					"",
					"// Calls a function of the templ runtime.",
					"func templOnly() templ.Component {",
					"	return templruntime.GeneratedTemplate(nil)",
					"}",
					"",
					"func view() templ.Component {",
					"	return nil",
					"}",
					"",
					"func other() templ.Component {",
					"	return nil",
					"}",
				},
			},
			want: map[string]parsedDecls{
				"example.com/app/a": {
					funcs: []string{"Counter", "view"},
				},
			},
		},
		{
			name: "treats methods in the form binder writes as components",
			files: map[string][]string{
				"a/a.go": {
					"package a",
					"",
					"import (",
					`	"github.com/a-h/templ"`,
					"",
					`	templrxruntime "github.com/kakkky/templrx/runtime"`,
					")",
					"",
					"type Data struct{}",
					"",
					"func (d Data) View() templ.Component {",
					`	return templrxruntime.Component("example.com/app/a.Data.View", []any{d}, view())`,
					"}",
					"",
					"func view() templ.Component {",
					"	return nil",
					"}",
				},
			},
			want: map[string]parsedDecls{
				"example.com/app/a": {
					funcs: []string{"Data.View", "view"},
				},
			},
		},
		{
			name: "collects each declaration once even if it is reached many times",
			files: map[string][]string{
				"a/a.go": {
					"package a",
					"",
					"import (",
					`	"github.com/a-h/templ"`,
					"",
					`	templrxruntime "github.com/kakkky/templrx/runtime"`,
					")",
					"",
					"var shared = 1",
					"",
					"func First() templ.Component {",
					`	return templrxruntime.Component("example.com/app/a.First", nil, ping(shared, shared))`,
					"}",
					"",
					"func Second() templ.Component {",
					`	return templrxruntime.Component("example.com/app/a.Second", nil, ping(shared, 0))`,
					"}",
					"",
					"// ping and pong call each other.",
					"func ping(a, b int) templ.Component {",
					"	return pong(a, b)",
					"}",
					"",
					"func pong(a, b int) templ.Component {",
					"	return ping(a, b)",
					"}",
				},
			},
			want: map[string]parsedDecls{
				"example.com/app/a": {
					funcs:    []string{"First", "Second", "ping", "pong"},
					varInits: []string{"shared"},
				},
			},
		},
		{
			name: "collects an initialization once even if it initializes many referenced variables",
			files: map[string][]string{
				"a/a.go": {
					"package a",
					"",
					"import (",
					`	"github.com/a-h/templ"`,
					"",
					`	templrxruntime "github.com/kakkky/templrx/runtime"`,
					")",
					"",
					"var a, b = pair()",
					"",
					"var _, c = pair()",
					"",
					"func Counter() templ.Component {",
					`	return templrxruntime.Component("example.com/app/a.Counter", nil, view(a, b, c))`,
					"}",
					"",
					"func view(a, b, c int) templ.Component {",
					"	return nil",
					"}",
					"",
					"func pair() (int, int) {",
					"	return 1, 2",
					"}",
				},
			},
			want: map[string]parsedDecls{
				"example.com/app/a": {
					funcs:    []string{"Counter", "view", "pair"},
					varInits: []string{"a, b", "_, c"},
				},
			},
		},
		{
			name: "orders initializations as Go initializes them, not as they are reached",
			files: map[string][]string{
				"a/a.go": {
					"package a",
					"",
					"import (",
					`	"github.com/a-h/templ"`,
					"",
					`	templrxruntime "github.com/kakkky/templrx/runtime"`,
					")",
					"",
					"// x depends on y, so y is initialized first.",
					"var x = id(y)",
					"",
					"var y = id(1)",
					"",
					"// q is reached before p, but p is initialized first as declared.",
					"var p = id(2)",
					"",
					"var q = id(3)",
					"",
					"func Counter() templ.Component {",
					`	return templrxruntime.Component("example.com/app/a.Counter", nil, view(x, q, p))`,
					"}",
					"",
					"func view(a, b, c int) templ.Component {",
					"	return nil",
					"}",
					"",
					"func id(n int) int {",
					"	return n",
					"}",
				},
			},
			want: map[string]parsedDecls{
				"example.com/app/a": {
					funcs:    []string{"Counter", "view", "id"},
					varInits: []string{"y", "x", "p", "q"},
				},
			},
		},
		{
			name: "collects a generic function once for all its instances",
			files: map[string][]string{
				"a/a.go": {
					"package a",
					"",
					"import (",
					`	"github.com/a-h/templ"`,
					"",
					`	templrxruntime "github.com/kakkky/templrx/runtime"`,
					")",
					"",
					"func Counter() templ.Component {",
					`	return templrxruntime.Component("example.com/app/a.Counter", nil, view(id(1), id("a")))`,
					"}",
					"",
					"func view(n int, s string) templ.Component {",
					"	return nil",
					"}",
					"",
					"func id[T any](x T) T {",
					"	return x",
					"}",
				},
			},
			want: map[string]parsedDecls{
				"example.com/app/a": {
					funcs: []string{"Counter", "view", "id"},
				},
			},
		},
		{
			name: "collects methods with declarations and skips the methods of interfaces",
			files: map[string][]string{
				"a/a.go": {
					"package a",
					"",
					"import (",
					`	"github.com/a-h/templ"`,
					"",
					`	templrxruntime "github.com/kakkky/templrx/runtime"`,
					")",
					"",
					"type T struct{}",
					"",
					"func (T) M() int {",
					"	return 0",
					"}",
					"",
					"type List[E any] struct{}",
					"",
					"func (List[E]) Len() int {",
					"	return 0",
					"}",
					"",
					"type I interface{ N() int }",
					"",
					"var t T",
					"",
					"var l List[int]",
					"",
					"var i I",
					"",
					"func Counter() templ.Component {",
					`	return templrxruntime.Component("example.com/app/a.Counter", nil, view(t.M(), l.Len(), i.N()))`,
					"}",
					"",
					"func view(a, b, c int) templ.Component {",
					"	return nil",
					"}",
				},
			},
			want: map[string]parsedDecls{
				"example.com/app/a": {
					funcs: []string{"Counter", "view", "T.M", "List[E].Len"},
					vars:  []string{"t", "l", "i"},
				},
			},
		},
		{
			name: "collects functions referenced as values and skips local variables",
			files: map[string][]string{
				"a/a.go": {
					"package a",
					"",
					"import (",
					`	"github.com/a-h/templ"`,
					"",
					`	templrxruntime "github.com/kakkky/templrx/runtime"`,
					")",
					"",
					"func Counter() templ.Component {",
					`	return templrxruntime.Component("example.com/app/a.Counter", nil, view(handler))`,
					"}",
					"",
					"func view(fn func(int) int) templ.Component {",
					"	n := fn(1)",
					"	_ = n",
					"	return nil",
					"}",
					"",
					"func handler(n int) int {",
					"	return n",
					"}",
				},
			},
			want: map[string]parsedDecls{
				"example.com/app/a": {
					funcs: []string{"Counter", "view", "handler"},
				},
			},
		},
		{
			name: "collects declarations of each loaded package and omits packages with none",
			files: map[string][]string{
				"app/app.go": {
					"package app",
					"",
					"import (",
					`	"strings"`,
					"",
					`	"github.com/a-h/templ"`,
					"",
					`	templrxruntime "github.com/kakkky/templrx/runtime"`,
					"",
					`	"example.com/app/ui"`,
					")",
					"",
					"func Page() templ.Component {",
					`	return templrxruntime.Component("example.com/app/app.Page", nil, ui.Icon(strings.ToUpper(ui.Name)))`,
					"}",
				},
				"ui/ui.go": {
					"package ui",
					"",
					`import "github.com/a-h/templ"`,
					"",
					`var Name = "star"`,
					"",
					"func Icon(name string) templ.Component {",
					"	return nil",
					"}",
					"",
					"func Unused() templ.Component {",
					"	return nil",
					"}",
				},
				"other/other.go": {
					"package other",
					"",
					"func Unused() int {",
					"	return 0",
					"}",
				},
			},
			want: map[string]parsedDecls{
				"example.com/app/app": {
					funcs: []string{"Page"},
				},
				"example.com/app/ui": {
					funcs:    []string{"Icon"},
					varInits: []string{"Name"},
				},
			},
		},
	}
	root, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overlay := map[string][]byte{}
			var patterns []string
			for path, src := range tt.files {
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
			for _, p := range pkgs {
				for _, e := range p.Errors {
					t.Fatal(e)
				}
			}

			got := map[string]parsedDecls{}
			for _, pp := range parse(pkgs) {
				var d parsedDecls
				for _, fn := range pp.funcs {
					name := fn.Name.Name
					if fn.Recv != nil {
						name = types.ExprString(fn.Recv.List[0].Type) + "." + name
					}
					d.funcs = append(d.funcs, name)
				}
				for _, v := range pp.vars {
					d.vars = append(d.vars, v.Name())
				}
				for _, init := range pp.varInits {
					var lhs []string
					for _, v := range init.Lhs {
						lhs = append(lhs, v.Name())
					}
					d.varInits = append(d.varInits, strings.Join(lhs, ", "))
				}
				got[pp.pkg.PkgPath] = d
			}
			if !maps.EqualFunc(got, tt.want, func(a, b parsedDecls) bool {
				return slices.Equal(a.funcs, b.funcs) && slices.Equal(a.vars, b.vars) && slices.Equal(a.varInits, b.varInits)
			}) {
				t.Errorf("parse = %+v, want %+v", got, tt.want)
			}
		})
	}
}
