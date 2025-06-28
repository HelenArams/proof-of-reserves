.PHONY: build test lint bench

build:
	go build -o bin/por ./cmd/por

test:
	go test -race ./...

lint:
	go vet ./...
	gofmt -l . | (! grep .)

bench:
	go test -run=^$$ -bench=. -benchmem ./sumtree
