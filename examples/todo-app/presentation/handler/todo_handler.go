// Package handler holds the HTTP handlers. Pages are rendered with templ as
// usual; forms are answered with templrx.Respond.
package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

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

// Create appends the new todo to the list; the list is not read again.
func (h *TodoHandler) Create(w http.ResponseWriter, r *http.Request) {
	t, err := h.uc.Add(r.Context(), r.FormValue("title"))
	if errors.Is(err, domain.ErrInvalidTitle) {
		h.respond(w, r)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	h.respond(w, r, templrx.Append(components.TodoList, components.TodoRow(toItem(t))))
}

func (h *TodoHandler) Toggle(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	t, err := h.uc.Toggle(r.Context(), id)
	if errors.Is(err, domain.ErrTodoNotFound) {
		h.respond(w, r, templrx.Remove(components.TodoList, id))
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	h.respond(w, r, templrx.Replace(components.TodoList, id, components.TodoRow(toItem(t))))
}

func (h *TodoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.uc.Delete(r.Context(), id); err != nil && !errors.Is(err, domain.ErrTodoNotFound) {
		serverError(w, err)
		return
	}
	h.respond(w, r, templrx.Remove(components.TodoList, id))
}

func (h *TodoHandler) About(w http.ResponseWriter, r *http.Request) {
	tip, _ := strconv.Atoi(r.URL.Query().Get("tip"))
	pages.AboutPage(pages.BuildAboutPageViewModel(tip)).Render(r.Context(), w)
}

// Stats is loaded lazily by the todos page.
func (h *TodoHandler) Stats(w http.ResponseWriter, r *http.Request) {
	total, done, err := h.uc.Counts(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	pages.StatsPage(pages.StatsPageViewModel{Total: total, Done: done}).Render(r.Context(), w)
}

// respond sends the updates together with new counts for the board, which
// the board renders itself (filter buttons and the progress ring).
func (h *TodoHandler) respond(w http.ResponseWriter, r *http.Request, updates ...templrx.Update) {
	total, done, err := h.uc.Counts(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	counts := components.TodoCounts{Total: total, Done: done}
	updates = append(updates, templrx.Rerender(components.TodoBoard(counts)))
	if err := templrx.Respond(w, r, updates...); err != nil {
		serverError(w, err)
	}
}

func pathID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return 0, false
	}
	return id, true
}

func toItem(t domain.Todo) components.TodoItem {
	return components.TodoItem{ID: t.ID, Title: t.Title, Done: t.Done}
}

func buildTodosPageViewModel(todos []domain.Todo) pages.TodosPageViewModel {
	items := make([]components.TodoItem, len(todos))
	done := 0
	for i, t := range todos {
		items[i] = toItem(t)
		if t.Done {
			done++
		}
	}
	return pages.TodosPageViewModel{
		MaxTitleLength: domain.MaxTitleLength,
		Counts:         components.TodoCounts{Total: len(todos), Done: done},
		Todos:          items,
	}
}

func serverError(w http.ResponseWriter, err error) {
	slog.Error("request failed", "err", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}
