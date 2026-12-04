// Package httpserver wires the routes.
package httpserver

import (
	"net/http"

	"github.com/kakkky/templrx"

	"github.com/kakkky/templrx/examples/todo-app/assets"
	"github.com/kakkky/templrx/examples/todo-app/presentation/handler"
)

func NewHandler(todo *handler.TodoHandler, hub *templrx.Hub) http.Handler {
	mux := http.NewServeMux()
	mux.Handle(hub.Path(), hub.Handler())
	mux.HandleFunc("GET /{$}", todo.Index)
	mux.HandleFunc("GET /about", todo.About)
	mux.HandleFunc("GET /stats", todo.Stats)
	mux.HandleFunc("POST /todos", todo.Create)
	mux.HandleFunc("POST /todos/reorder", todo.Reorder)
	mux.HandleFunc("POST /todos/{id}/toggle", todo.Toggle)
	mux.HandleFunc("POST /todos/{id}/delete", todo.Delete)
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", cacheForever(http.FileServerFS(assets.FS()))))
	// Pages that subscribe to pushes need the session the middleware sets up.
	return hub.Middleware(mux)
}

// Asset URLs carry a content hash (assets.URL), so they can be cached forever.
func cacheForever(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("v") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		next.ServeHTTP(w, r)
	})
}
