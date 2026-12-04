// Command templrx compiles templ components that use templrx to JavaScript.
//
//	templrx generate [-o dir] [-minify] [dir]
//	templrx build [-o dir] [-- go build flags and packages]
//	templrx dev [-o dir] package
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/kakkky/templrx/internal/generate"
)

const usage = `templrx makes templ components reactive.

Usage:

	templrx generate [-o dir] [-minify] [dir]
		Rewrite *_templ.go, compile browser components, and write
		templrx.gen.js and templrx.gen.d.ts. Run it after templ generate.

	templrx build [-o dir] [-- go build args]
		templ generate, templrx generate -minify, then go build.

	templrx dev [-o dir] package
		Watch .templ, .go and .ts files, regenerate on change, and
		(re)start the server built from package.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "generate":
		err = runGenerate(os.Args[2:])
	case "build":
		err = runBuild(os.Args[2:])
	case "dev":
		err = runDev(os.Args[2:])
	case "help", "-h", "--help":
		fmt.Print(usage)
		return
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "templrx:", err)
		os.Exit(1)
	}
}

func runGenerate(args []string) error {
	fs := flag.NewFlagSet("generate", flag.ExitOnError)
	out := fs.String("o", "", "output directory for templrx.gen.js and templrx.gen.d.ts (default: module root)")
	minify := fs.Bool("minify", false, "minify templrx.gen.js")
	fs.Parse(args)
	dir := "."
	if fs.NArg() > 0 {
		dir = fs.Arg(0)
	}
	return generateOnce(dir, *out, *minify)
}

func generateOnce(dir, out string, minify bool) error {
	res, err := generate.Run(generate.Options{
		Dir:    dir,
		Out:    out,
		Minify: minify,
		Log:    func(format string, args ...any) { fmt.Printf("templrx: "+format+"\n", args...) },
	})
	if err != nil {
		return err
	}
	fmt.Printf("templrx: %d component(s), %d external(s), rewrote %d file(s) -> %s (%d KB)\n",
		res.Components, res.Externals, len(res.Rewritten), res.BundlePath, res.BundleSize/1024)
	return nil
}
