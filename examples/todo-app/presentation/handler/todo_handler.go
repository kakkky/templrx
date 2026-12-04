// Package handler holds the HTTP handlers. They render templ components as
// usual; nothing here knows about templrx.
package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/kakkky/hotwire-go/turbo"
	"github.com/kakkky/templrx"

	"github.com/kakkky/templrx/examples/todo-app/domain"
	"github.com/kakkky/templrx/examples/todo-app/presentation/view/components"
	"github.com/kakkky/templrx/examples/todo-app/presentation/view/pages"
	"github.com/kakkky/templrx/examples/todo-app/usecase"
)

type TodoHandler struct {
	uc *usecase.TodoUsecase
}

func NewTodoHandler(uc *usecase.TodoUsecase) *TodoHandler {
	return &TodoHandler{uc: uc}
}

func (h *TodoHandler) Index(w http.ResponseWriter, r *http.Request) {
	todos, err := h.uc.List(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	pages.TodosPage(buildTodosPageViewModel(todos)).Render(r.Context(), w)
}

func (h *TodoHandler) Create(w http.ResponseWriter, r *http.Request) {
	err := h.uc.Add(r.Context(), r.FormValue("title"))
	if err != nil && !errors.Is(err, domain.ErrInvalidTitle) {
		serverError(w, err)
		return
	}
	h.respondChanged(w, r)
}

func (h *TodoHandler) Toggle(w http.ResponseWriter, r *http.Request) {
	h.withID(w, r, h.uc.Toggle)
}

func (h *TodoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	h.withID(w, r, h.uc.Delete)
}

func (h *TodoHandler) Reorder(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ids := make([]int, 0, len(r.Form["id"]))
	for _, s := range r.Form["id"] {
		id, err := strconv.Atoi(s)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		ids = append(ids, id)
	}
	if err := h.uc.Reorder(r.Context(), ids); err != nil {
		serverError(w, err)
		return
	}
	h.respondChanged(w, r)
}

func (h *TodoHandler) About(w http.ResponseWriter, r *http.Request) {
	tip, _ := strconv.Atoi(r.URL.Query().Get("tip"))
	pages.AboutPage(pages.BuildAboutPageViewModel(tip)).Render(r.Context(), w)
}

// Stats is loaded lazily by the todos page.
func (h *TodoHandler) Stats(w http.ResponseWriter, r *http.Request) {
	todos, err := h.uc.List(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	done := 0
	for _, t := range todos {
		if t.Done {
			done++
		}
	}
	pages.StatsPage(pages.StatsPageViewModel{Total: len(todos), Done: done}).Render(r.Context(), w)
}

func (h *TodoHandler) withID(w http.ResponseWriter, r *http.Request, op func(ctx context.Context, id int) error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := op(r.Context(), id); err != nil && !errors.Is(err, domain.ErrTodoNotFound) {
		serverError(w, err)
		return
	}
	h.respondChanged(w, r)
}

// respondChanged answers a form that changed todos. Turbo receives only new
// props for TodoBoard (one round trip, no full page render); browsers without
// Turbo are redirected back to the list.
func (h *TodoHandler) respondChanged(w http.ResponseWriter, r *http.Request) {
	if !turbo.IsStreamRequest(r) {
		redirectHome(w, r)
		return
	}
	todos, err := h.uc.List(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	turbo.StreamHeader(w)
	board := components.TodoBoard(buildTodosPageViewModel(todos).Board)
	if err := templrx.Rerender(board).Render(r.Context(), w); err != nil {
		slog.Error("render failed", "err", err)
	}
}

func buildTodosPageViewModel(todos []domain.Todo) pages.TodosPageViewModel {
	items := make([]components.TodoItem, len(todos))
	for i, t := range todos {
		items[i] = components.TodoItem{ID: t.ID, Title: t.Title, Done: t.Done}
	}
	return pages.TodosPageViewModel{
		MaxTitleLength: domain.MaxTitleLength,
		Board:          components.TodoBoardViewModel{Todos: items},
	}
}

// Turbo expects a 303 when a form is answered with a redirect.
func redirectHome(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func serverError(w http.ResponseWriter, err error) {
	slog.Error("request failed", "err", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}
