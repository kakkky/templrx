.PHONY: gen run dev build

# templ generate, then templrx generate (instruments *_templ.go, writes assets/dist/templrx.gen.js).
gen:
	go tool templ generate
	go tool templrx generate -o assets/dist

run: gen
	go run ./cmd/server

# Regenerate and restart on every change to .templ / .go / .ts.
dev:
	go tool templrx dev -o assets/dist ./cmd/server

build:
	go tool templrx build -o assets/dist -- -o bin/server ./cmd/server
