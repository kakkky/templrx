package compiler

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

const runtimePath = "github.com/kakkky/templrx/runtime"

// parsedPkg holds the declarations of one package collected by parse. JS let
// cannot be referenced before its declaration, so JS outputs them in this
// order (functions, variables without initializers, variables with
// initializers) to declare variables before they are referenced.
type parsedPkg struct {
	pkg   *packages.Package
	funcs []*ast.FuncDecl
	// vars are the variables without initializers.
	vars []*types.Var
	// varInits are the initializations of variables, in the order Go
	// initializes them.
	varInits []*types.Initializer
}

// parse collects templrx components (marked by binder) and the functions and
// variables they depend on for each package. The result is in the order of
// pkgs, without the packages from which nothing is collected.
func parse(pkgs []*packages.Package) []*parsedPkg {
	// loadedPkgs maps the package of a dependency (dep.Pkg()) to the loaded
	// package. It has no packages outside pkgs, so dependencies are followed
	// only within pkgs.
	loadedPkgs := map[*types.Package]*packages.Package{}
	// funcDecls maps the *types.Func of a function to its declaration, to look
	// into the bodies of callees while following dependencies.
	funcDecls := map[*types.Func]*ast.FuncDecl{}
	// varInits maps a variable with an initializer to its initialization.
	varInits := map[*types.Var]*types.Initializer{}
	// components are the templrx components, where following dependencies
	// starts.
	var components []types.Object
	// parsed are the declarations collected for each package.
	parsed := map[*packages.Package]*parsedPkg{}
	// Build the indexes (loadedPkgs / funcDecls / varInits) and components.
	for _, p := range pkgs {
		loadedPkgs[p.Types] = p
		parsed[p] = &parsedPkg{pkg: p}
		// Register functions in funcDecls and add templrx components to
		// components.
		for _, file := range p.Syntax {
			for _, d := range file.Decls {
				decl, ok := d.(*ast.FuncDecl)
				if !ok {
					continue
				}
				fn := p.TypesInfo.Defs[decl.Name].(*types.Func)
				funcDecls[fn] = decl
				if call := runtimeCall(p.TypesInfo, decl); call != nil {
					switch call.Fun.(*ast.SelectorExpr).Sel.Name {
					case "Component":
						components = append(components, fn)
					}
				}
			}
		}
		// Register the variables with initializers in varInits. Variables
		// without initializers are told apart while following dependencies.
		for _, init := range p.TypesInfo.InitOrder {
			for _, v := range init.Lhs {
				varInits[v] = init
			}
		}
	}

	// depQueue is the queue of dependencies to follow. It starts with templrx
	// components, and the referenced functions and variables are added along
	// the way.
	depQueue := slices.Clone(components)
	// seen are the functions and variables taken from depQueue, so that nothing
	// is collected twice and mutually recursive functions terminate.
	seen := map[types.Object]struct{}{}
	// seenInits are the initializations of the variables taken from depQueue.
	// One initialization may set multiple variables, so they are recorded per
	// initialization apart from seen. At the end, they are sorted in the order
	// Go initializes them into varInits.
	seenInits := map[*types.Initializer]struct{}{}
	// Follow dependencies from templrx components and collect the declarations
	// into parsed.
	for len(depQueue) > 0 {
		// Take one dependent function or variable (dep), skipping those outside
		// pkgs and those already processed.
		dep := depQueue[0]
		depQueue = depQueue[1:]
		pkg := loadedPkgs[dep.Pkg()]
		if pkg == nil {
			continue
		}
		if _, ok := seen[dep]; ok {
			continue
		}
		seen[dep] = struct{}{}
		// Collect the declaration and choose the syntax (node) to follow
		// dependencies in.
		var node ast.Node
		switch dep := dep.(type) {
		case *types.Func:
			// Skip functions without declarations, such as interface methods.
			decl, ok := funcDecls[dep]
			if !ok {
				continue
			}
			parsed[pkg].funcs = append(parsed[pkg].funcs, decl)
			node = decl
		case *types.Var:
			init, hasInit := varInits[dep]
			_, initSeen := seenInits[init]
			switch {
			case dep.Parent() != dep.Pkg().Scope():
				// Collect only package-level variables.
				continue
			case !hasInit:
				// Collect a variable without an initializer.
				parsed[pkg].vars = append(parsed[pkg].vars, dep)
				// It depends on nothing, so there is nothing to follow.
				continue
			case initSeen:
				// Already followed from another variable of the same
				// initialization.
				continue
			}
			seenInits[init] = struct{}{}
			node = init.Rhs
		}
		// Add the functions and variables referenced in node to depQueue.
		ast.Inspect(node, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			switch used := pkg.TypesInfo.Uses[id].(type) {
			case *types.Func:
				// Map instances of generics to their original declarations.
				depQueue = append(depQueue, used.Origin())
			case *types.Var:
				depQueue = append(depQueue, used)
			}
			return true
		})
	}

	// Order by pkgs, sort seenInits in the order Go initializes them, and drop
	// the packages from which nothing is collected.
	var result []*parsedPkg
	for _, p := range pkgs {
		pp := parsed[p]
		for _, init := range p.TypesInfo.InitOrder {
			if _, ok := seenInits[init]; ok {
				pp.varInits = append(pp.varInits, init)
			}
		}
		if len(pp.funcs) > 0 || len(pp.vars) > 0 || len(pp.varInits) > 0 {
			result = append(result, pp)
		}
	}
	return result
}

// runtimeCall returns the call to the runtime function if fn is in the form
// binder writes (a function of only return runtime.Xxx(...)), or nil
// otherwise. fn may be a function or a method.
//
// templ makes the body of a templ component the single statement
// return templruntime.GeneratedTemplate(...), and binder wraps the expression
// in runtime.Component(...) and the like. So this form alone identifies the
// functions binder rewrote.
func runtimeCall(info *types.Info, fn *ast.FuncDecl) *ast.CallExpr {
	// The body is a single statement,
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return nil
	}
	// which is a return of one value,
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	// which is a function call,
	call, ok := ret.Results[0].(*ast.CallExpr)
	if !ok {
		return nil
	}
	// which calls a function of the templrx runtime package. Check it with the
	// type information to tell it from the templ runtime
	// (templruntime.GeneratedTemplate).
	callee := typeutil.Callee(info, call)
	if callee == nil || callee.Pkg() == nil || callee.Pkg().Path() != runtimePath {
		return nil
	}
	return call
}
