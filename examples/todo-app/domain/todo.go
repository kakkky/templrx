// Package domain holds the todo entity and the repository contract.
package domain

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

const MaxTitleLength = 80

var (
	ErrTodoNotFound = errors.New("todo not found")
	ErrInvalidTitle = errors.New("title must be 1 to 80 characters")
)

type Todo struct {
	ID    int
	Title string
	Done  bool
}

func NewTodo(title string) (Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > MaxTitleLength {
		return Todo{}, ErrInvalidTitle
	}
	return Todo{Title: title}, nil
}

// TodoRepository stores todos in display order.
type TodoRepository interface {
	List(ctx context.Context) ([]Todo, error)
	Add(ctx context.Context, todo Todo) (Todo, error)
	Get(ctx context.Context, id int) (Todo, error)
	Save(ctx context.Context, todo Todo) error
	Delete(ctx context.Context, id int) error
	// Reorder sorts todos by ids. Todos missing from ids keep their relative
	// order after the listed ones.
	Reorder(ctx context.Context, ids []int) error
}
