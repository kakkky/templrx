// Command webapigen generates the browser API bindings of templrx from the
// Web IDL and event data in data/ (from the W3C webref project):
//
//   - webapi/event_gen.go: the Go interfaces of the events in package webapi
//   - webapi/element_gen.go: the Go interfaces of the elements (and Node and
//     EventTarget) in package webapi
//   - event_handler_gen.go: the OnXxx functions of package templrx
//   - internal/generator/compiler/webapi_gen.go: how compiled code reaches
//     them in JS
//
// Run it with `go generate ./webapi`.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	root := flag.String("root", "..", "module root of templrx")
	flag.Parse()
	if err := run(*root); err != nil {
		fmt.Fprintln(os.Stderr, "webapigen:", err)
		os.Exit(1)
	}
}

func run(root string) error {
	c, err := collect(filepath.Join(root, "internal", "webapigen", "data"))
	if err != nil {
		return err
	}
	return generate(c, root)
}
