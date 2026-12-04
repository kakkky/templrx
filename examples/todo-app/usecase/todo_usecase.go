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

func (u *TodoUsecase) Add(ctx context.Context, title string) error {
	todo, err := domain.NewTodo(title)
	if err != nil {
		return err
	}
	_, err = u.repo.Add(ctx, todo)
	return err
}

func (u *TodoUsecase) Toggle(ctx context.Context, id int) error {
	todo, err := u.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	todo.Done = !todo.Done
	return u.repo.Save(ctx, todo)
}

func (u *TodoUsecase) Delete(ctx context.Context, id int) error {
	return u.repo.Delete(ctx, id)
}

func (u *TodoUsecase) Reorder(ctx context.Context, ids []int) error {
	return u.repo.Reorder(ctx, ids)
}
