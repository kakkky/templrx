# templrx todo-app

An example app for [templrx](../../README.md). The layout follows a layered structure:

```
cmd/server/              entry point
domain/                  Todo entity and repository contract
usecase/                 application operations
adapter/repository/      in-memory repository
presentation/handler/    HTTP handlers (plain templ rendering; they know nothing about templrx)
presentation/view/
  layout/                base layout, loads the bundle with @templrx.Head
  pages/                 one templ per page
  components/            UI parts
driver/httpserver/       routes
assets/                  stylesheet and the generated bundle (assets/dist)
```

## Run

```sh
make run        # templ generate + templrx generate + go run
# open http://localhost:8080
```

`make dev` watches files and restarts the server; `make build` produces `bin/server`.

## What to look at

| Component | File | Shows |
| --- | --- | --- |
| `NewTodoForm` | `presentation/view/components/new_todo_form.templ` | `templrx.State`, `OnInput` with a typed event, `OnSubmit` clearing state after the form is sent |
| `TodoBoard` | `presentation/view/components/todo_board.templ` | `templrx.Persist` (the filter survives navigating to About and back), local reorder state derived from server props, plain Go helpers compiled to JS |
| `DeleteButton` | `presentation/view/components/delete_button.templ` | a stateful component nested inside another one |
| `TodoRow` | `presentation/view/components/todo_row.templ` | a plain templ component: rendered on the server, and compiled to JS only because `TodoBoard` uses it |
| `TodosPage` | `presentation/view/pages/todos_page.templ` | `templrx.Subscribe` for live updates, `templrx.Lazy` loading `/stats` |
| `AboutPage` | `presentation/view/pages/about_page.templ` | `templrx.Frame`: "Next tip" reloads only the tip box |
| `Sortable` | `presentation/view/components/sortable.templ` + `sortable.ts` | an External: drag and drop in TypeScript reports moves to a Go closure; the TS props type comes from the Go signature |

Toggling, deleting, adding, and saving the order are ordinary HTML forms handled by
`presentation/handler`. After the redirect, the page is morphed and every component on
it keeps its state (try: pick the "Active" filter, then add a todo).

After each change, the handler also calls `hub.Push`, so other tabs showing the list update right
away and keep their own filter. Open two tabs to see it.
