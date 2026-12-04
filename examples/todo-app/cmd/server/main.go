package main

import (
	"cmp"
	"log/slog"
	"net/http"
	"os"

	"github.com/kakkky/templrx"

	"github.com/kakkky/templrx/examples/todo-app/adapter/repository"
	"github.com/kakkky/templrx/examples/todo-app/driver/httpserver"
	"github.com/kakkky/templrx/examples/todo-app/presentation/handler"
	"github.com/kakkky/templrx/examples/todo-app/usecase"
)

func main() {
	repo := repository.NewTodoRepository("Read the templrx brainstorm notes", "Write a component in Go", "Ship the PoC")
	hub := templrx.NewHub()
	todo := handler.NewTodoHandler(usecase.NewTodoUsecase(repo), hub)

	addr := ":" + cmp.Or(os.Getenv("PORT"), "8080")
	slog.Info("listening", "addr", addr)
	if err := http.ListenAndServe(addr, httpserver.NewHandler(todo, hub)); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
