---
name: templrx
description: Use when working in a Go project that uses github.com/kakkky/templrx (templ components that run in the browser) - writing components, answering forms with Respond, Externals in TypeScript, or fixing templrx generate errors.
---

# templrx

templrx ships its documentation inside the CLI, matching the installed version. Read it from the
CLI instead of guessing APIs.

1. List the topics (JSON with name and description):

   ```sh
   go tool templrx docs list
   ```

   If templrx is not a tool dependency of the project, use `templrx docs list`.

2. Read the topics that match the task:

   ```sh
   go tool templrx docs show <name>
   ```

   Start with `overview` if you have not read it in this session.

3. After changing `.templ` files, run `go tool templ generate` and then
   `go tool templrx generate` with the project's usual flags (see its Makefile or
   `//go:generate` lines). On errors, read `troubleshooting`.

Do not run `templrx dev` in the foreground: it watches files and never exits.
