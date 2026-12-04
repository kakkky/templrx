// Command server serves the pages the end-to-end tests drive.
package main

import (
	"cmp"
	"log"
	"net/http"
	"os"

	"github.com/a-h/templ"

	"github.com/kakkky/templrx/e2e/app/view"
)

func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /nesting/{$}", templ.Handler(view.NestingPage()))
	mux.Handle("GET /patching/{$}", templ.Handler(view.PatchingPage()))
	mux.Handle("GET /dist/", http.StripPrefix("/dist/", http.FileServer(http.Dir("dist"))))
	addr := ":" + cmp.Or(os.Getenv("PORT"), "8190")
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
