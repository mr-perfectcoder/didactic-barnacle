.PHONY: all build run ui test clean format vet

all: build test

build:
	@mkdir -p bin
	go build -o bin/poc-hire ./cmd/poc-hire

ui: build
	./start.sh

test:
	go test -v ./...

format:
	gofmt -s -w .

vet:
	go vet ./...

clean:
	rm -rf bin/
