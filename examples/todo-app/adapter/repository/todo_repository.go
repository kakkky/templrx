// Package repository implements domain repositories. This example keeps
// everything in memory.
package repository

import (
	"context"
	"slices"
	"sync"

	"github.com/kakkky/templrx/examples/todo-app/domain"
)

type TodoRepository struct {
	mu     sync.Mutex
	todos  []domain.Todo
	nextID int
}

var _ domain.TodoRepository = (*TodoRepository)(nil)

func NewTodoRepository(seed ...string) *TodoRepository {
	r := &TodoRepository{nextID: 1}
	for _, title := range seed {
		r.todos = append(r.todos, domain.Todo{ID: r.nextID, Title: title})
		r.nextID++
	}
	return r
}

func (r *TodoRepository) List(ctx context.Context) ([]domain.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.todos), nil
}

func (r *TodoRepository) Add(ctx context.Context, todo domain.Todo) (domain.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	todo.ID = r.nextID
	r.nextID++
	r.todos = append(r.todos, todo)
	return todo, nil
}

func (r *TodoRepository) Get(ctx context.Context, id int) (domain.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := r.index(id)
	if i < 0 {
		return domain.Todo{}, domain.ErrTodoNotFound
	}
	return r.todos[i], nil
}

func (r *TodoRepository) Save(ctx context.Context, todo domain.Todo) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := r.index(todo.ID)
	if i < 0 {
		return domain.ErrTodoNotFound
	}
	r.todos[i] = todo
	return nil
}

func (r *TodoRepository) Delete(ctx context.Context, id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := r.index(id)
	if i < 0 {
		return domain.ErrTodoNotFound
	}
	r.todos = slices.Delete(r.todos, i, i+1)
	return nil
}

func (r *TodoRepository) Reorder(ctx context.Context, ids []int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	rank := make(map[int]int, len(ids))
	for i, id := range ids {
		rank[id] = i
	}
	slices.SortStableFunc(r.todos, func(a, b domain.Todo) int {
		ra, okA := rank[a.ID]
		rb, okB := rank[b.ID]
		switch {
		case okA && okB:
			return ra - rb
		case okA:
			return -1
		case okB:
			return 1
		}
		return 0
	})
	return nil
}

func (r *TodoRepository) index(id int) int {
	return slices.IndexFunc(r.todos, func(t domain.Todo) bool { return t.ID == id })
}
