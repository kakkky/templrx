package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/kakkky/templrx/benchmark/apps/templrx/view"
)

func rowsParam(r *http.Request) int {
	n, err := strconv.Atoi(r.URL.Query().Get("rows"))
	if err != nil {
		return 1000
	}
	return n
}

func main() {
	dist := cmp.Or(os.Getenv("DIST"), "dist")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /bench/{$}", func(w http.ResponseWriter, r *http.Request) {
		view.BenchPage().Render(r.Context(), w)
	})
	mux.HandleFunc("GET /ssr/{$}", func(w http.ResponseWriter, r *http.Request) {
		view.SSRPage(view.BuildRows(1, rowsParam(r))).Render(r.Context(), w)
	})
	mux.HandleFunc("GET /ssr-plain/{$}", func(w http.ResponseWriter, r *http.Request) {
		view.SSRPlainPage(view.BuildRows(1, rowsParam(r))).Render(r.Context(), w)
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
