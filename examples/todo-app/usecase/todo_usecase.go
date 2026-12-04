// Package usecase implements the application operations on todos.
package usecase

import (
	"context"

	"github.com/kakkky/templrx/examples/todo-app/domain"
)

type TodoUsecase struct {
	repo domain.TodoRepository
}

func NewTodoUsecase(repo domain.TodoRepository) *TodoUsecase {
	return &TodoUsecase{repo: repo}
}

func (u *TodoUsecase) List(ctx context.Context) ([]domain.Todo, error) {
	return u.repo.List(ctx)
}

// Counts returns the number of all todos and of done ones.
func (u *TodoUsecase) Counts(ctx context.Context) (total, done int, err error) {
	todos, err := u.repo.List(ctx)
	if err != nil {
		return 0, 0, err
	}
	for _, t := range todos {
		if t.Done {
			done++
		}
	}
	return len(todos), done, nil
}

func (u *TodoUsecase) Add(ctx context.Context, title string) (domain.Todo, error) {
	todo, err := domain.NewTodo(title)
	if err != nil {
		return domain.Todo{}, err
	}
	return u.repo.Add(ctx, todo)
}

func (u *TodoUsecase) Toggle(ctx context.Context, id int) (domain.Todo, error) {
	todo, err := u.repo.Get(ctx, id)
	if err != nil {
		return domain.Todo{}, err
	}
	todo.Done = !todo.Done
	return todo, u.repo.Save(ctx, todo)
}

func (u *TodoUsecase) Delete(ctx context.Context, id int) error {
	return u.repo.Delete(ctx, id)
}
