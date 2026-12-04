// Server of the round-trip benchmark. It holds the rows in memory and serves
// them three ways: a templrx page answered with HTML updates (/templrx/), a
// JSON API (/api/) for the Svelte SPA and for SvelteKit, and the files of the
// Svelte SPA (/spa/).
package main

import (
	"cmp"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/kakkky/templrx"

	"github.com/kakkky/templrx/benchmark/apps/templrx-roundtrip/view"
)

type store struct {
	mu   sync.Mutex
	rows []view.Row
}

func label(id int) string {
	return "row " + strconv.Itoa(id)
}

func (s *store) reset(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows = make([]view.Row, n)
	for i := range s.rows {
		s.rows[i] = view.Row{ID: i + 1, Label: label(i + 1)}
	}
}

func (s *store) all() []view.Row {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]view.Row(nil), s.rows...)
}

func (s *store) add() (view.Row, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := 1
	if len(s.rows) > 0 {
		id = s.rows[len(s.rows)-1].ID + 1
	}
	r := view.Row{ID: id, Label: label(id)}
	s.rows = append(s.rows, r)
	return r, len(s.rows)
}

func (s *store) update(id int) (view.Row, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.rows {
		if s.rows[i].ID == id {
			s.rows[i].Label += " !!!"
			return s.rows[i], true
		}
	}
	return view.Row{}, false
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func main() {
	s := &store{}
	s.reset(1000)
	mux := http.NewServeMux()

	mux.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.URL.Query().Get("rows"))
		if err != nil {
			http.Error(w, "rows", http.StatusBadRequest)
			return
		}
		s.reset(n)
	})

	mux.HandleFunc("GET /templrx/{$}", func(w http.ResponseWriter, r *http.Request) {
		view.Page(s.all()).Render(r.Context(), w)
	})
	mux.HandleFunc("POST /templrx/rows", func(w http.ResponseWriter, r *http.Request) {
		row, count := s.add()
		templrx.Respond(w, r, templrx.Append(view.Rows, view.RowItem(row)), templrx.Rerender(view.Board(count)))
	})
	mux.HandleFunc("POST /templrx/rows/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		row, ok := s.update(id)
		if !ok {
			http.NotFound(w, r)
			return
		}
		templrx.Respond(w, r, templrx.Replace(view.Rows, id, view.RowItem(row)))
	})

	mux.HandleFunc("GET /api/rows", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.all())
	})
	mux.HandleFunc("POST /api/rows", func(w http.ResponseWriter, r *http.Request) {
		row, _ := s.add()
		writeJSON(w, row)
	})
	mux.HandleFunc("POST /api/rows/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		row, ok := s.update(id)
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, row)
	})

	mux.Handle("GET /dist/", http.StripPrefix("/dist/", http.FileServer(http.Dir(cmp.Or(os.Getenv("DIST"), "dist")))))
	mux.Handle("GET /spa/", http.StripPrefix("/spa/", http.FileServer(http.Dir(cmp.Or(os.Getenv("SPA_DIST"), "../../dist/svelte/spa")))))

	addr := ":" + cmp.Or(os.Getenv("PORT"), "8110")
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
