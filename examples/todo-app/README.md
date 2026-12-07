# templrx todo-app

An example app for [templrx](../../README.md). The layout follows a layered structure:

```
cmd/server/              entry point
domain/                  Todo entity and repository contract
usecase/                 application operations
adapter/repository/      in-memory repository
presentation/handler/    HTTP handlers (render pages; answer forms with templrx.Respond)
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

- `presentation/view/components/todo_board.templ`: `TodoBoard` is a templrx component: it renders
  the filter buttons, the counts, and the progress ring on the client side
  (`templrx.PersistedState`, `OnClick`). The todos live in the `TodoList` Slot (`@TodoList { ... }`),
  which the server owns.
- `presentation/view/components/todo_row.templ`: `TodoRow` is plain templ with
  `TodoList.Key(t.ID)`, so a handler can replace or remove one row.
- `presentation/view/components/delete_button.templ`: `DeleteButton` has its own state and sits in
  every row. Rows added later hydrate on their own (a templrx component in a Slot is a root).
- `presentation/view/components/new_todo_form.templ`: `NewTodoForm` uses `State`, `OnInput`
  reading the value through `e.Target().(webapi.HTMLInputElement)`, `OnFocus` / `OnBlur` (events
  that do not bubble), and `OnSubmit` to clear the input after the form is sent.
- `presentation/view/components/progress_ring.templ` + `progress_ring.ts`: an external component
  (`{{ templrx.Impl("./progress_ring.ts") }}`). TypeScript makes its contents, the canvas; the TS props type comes from the Go signature, and
  `onUpdate` redraws when Go sends new counts.
- `presentation/handler/todo_handler.go`: every form is answered with `templrx.Respond`. Adding
  appends one row, toggling replaces one row, deleting removes one row, and each also sends new
  counts with `Rerender`. The list is never re-read for a form.
- `presentation/view/pages/todos_page.templ`: the page passes the rows into `TodoBoard`.
- `presentation/view/pages/about_page.templ`: `turbo.Frame` from hotwire-go (templrx does
  not provide Frames); "Next tip" reloads only the tip box.

Try: pick the "Active" filter, add a todo, toggle one, delete one. The filter stays, and only the
changed row travels over the wire. Then open About and come back, or reload: the filter is still
there (`PersistedState` keeps it in `localStorage` under the key `todo-filter`).
