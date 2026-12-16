BINARY := bin/todo

.PHONY: build test lint fmt clean

build:
	go build -o $(BINARY) ./cmd/todo

test:
	go vet ./...
	go test ./...

lint:
	golangci-lint run

fmt:
	gofmt -w .

clean:
	rm -rf bin/