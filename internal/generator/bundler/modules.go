package bundler

// The JavaScript that ships in templrx.gen.js besides the compiled
// components. Together it is the runtime of the compiled code:
//
//   - templrx.js: templrx itself (state, rendering, events, external
//     components, Turbo integration). User TypeScript imports it as "templrx".
//   - builtin.js: Go's builtins and value semantics (len, append, ...).
//   - shim/*.js: Go packages (fmt, strings, ...) and templ's runtime.
//   - vendor/turbo.js: Turbo.
//
// Modules are addressed with "templrx..." specifiers that Build resolves to
// these embedded files.

import (
	"embed"
	"regexp"
	"strings"
	"sync"
)

//go:embed templrx.js builtin.js shim/*.js vendor/turbo.js
var files embed.FS

// Specifiers of the embedded modules.
const (
	coreSpecifier    = "templrx" // also what user TypeScript imports
	builtinSpecifier = "templrx:builtin"
	turboSpecifier   = "templrx:turbo"
)

var shimFiles = map[string]string{
	"github.com/a-h/templ":              "templ",
	"github.com/a-h/templ/runtime":      "templ_runtime",
	"github.com/kakkky/templrx":         "templrx",
	"github.com/kakkky/templrx/runtime": "templrx_runtime",
	"context":                           "context",
	"errors":                            "errors",
	"fmt":                               "fmt",
	"math":                              "math",
	"slices":                            "slices",
	"strconv":                           "strconv",
	"strings":                           "strings",
	"unicode/utf8":                      "unicode_utf8",
}

// load returns the source of an embedded module.
func load(specifier string) (string, bool) {
	var path string
	switch {
	case specifier == coreSpecifier:
		path = "templrx.js"
	case specifier == builtinSpecifier:
		path = "builtin.js"
	case specifier == turboSpecifier:
		path = "vendor/turbo.js"
	case strings.HasPrefix(specifier, "templrx:shim/"):
		path = "shim/" + strings.TrimPrefix(specifier, "templrx:shim/") + ".js"
	default:
		return "", false
	}
	b, err := files.ReadFile(path)
	if err != nil {
		return "", false
	}
	return string(b), true
}

// Shims implements compiler.Shims with the embedded shim modules.
type Shims struct{}

var (
	exportRe    = regexp.MustCompile(`(?m)^export (?:async )?(?:function|const|let|class) (\w+)`)
	reexportRe  = regexp.MustCompile(`(?m)^export \{([^}]*)\}`)
	exportsOnce sync.Map // pkgPath -> map[string]bool
)

func (Shims) Module(pkgPath string) (string, map[string]bool, bool) {
	name, ok := shimFiles[pkgPath]
	if !ok {
		return "", nil, false
	}
	spec := "templrx:shim/" + name
	if v, ok := exportsOnce.Load(pkgPath); ok {
		return spec, v.(map[string]bool), true
	}
	src, _ := load(spec)
	exports := map[string]bool{}
	for _, m := range exportRe.FindAllStringSubmatch(src, -1) {
		exports[m[1]] = true
	}
	for _, m := range reexportRe.FindAllStringSubmatch(src, -1) {
		for _, n := range strings.Split(m[1], ",") {
			if n = strings.TrimSpace(n); n != "" {
				exports[n] = true
			}
		}
	}
	exportsOnce.Store(pkgPath, exports)
	return spec, exports, true
}
