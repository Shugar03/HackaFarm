.PHONY: build web test

web:
	pnpm --dir web install
	pnpm --dir web build

build: web
	go build -o bin/hackafarm.exe ./cmd/hackafarm

test:
	go test ./...
