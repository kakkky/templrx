package main

import (
	"cmp"
	"log"
	"net/http"
	"os"

	"github.com/kakkky/templrx/benchmark/apps/templrx/view"
)

func main() {
	dist := cmp.Or(os.Getenv("DIST"), "dist")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /bench/{$}", func(w http.ResponseWriter, r *http.Request) {
		view.BenchPage().Render(r.Context(), w)
	})
	mux.HandleFunc("GET /rows/{$}", func(w http.ResponseWriter, r *http.Request) {
		view.RowsPage().Render(r.Context(), w)
	})
	mux.HandleFunc("GET /counter/{$}", func(w http.ResponseWriter, r *http.Request) {
		view.CounterPage().Render(r.Context(), w)
	})
	mux.Handle("GET /dist/", http.StripPrefix("/dist/", http.FileServer(http.Dir(dist))))
	addr := ":" + cmp.Or(os.Getenv("PORT"), "8090")
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
