# Data

Inputs of webapigen, copied from the W3C webref project (MIT License,
https://github.com/w3c/webref):

- `idl/*.idl`: `@webref/idl` 3.88.1, the Web IDL of the web platform specs.
- `events.json`: `@webref/events` 1.30.0, which event fires at which target with which interface.

To update, replace the files with a newer release of both packages and run `go generate ./webapi`.
