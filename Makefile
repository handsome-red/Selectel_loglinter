LINTER_NAME := selectel_linter

.PHONY: lint test build vet

default: lint test vet

test:
	go test -v -cover ./pkg/analyzer/...

lint:
	./$(LINTER_NAME) run

build:
	go build ./cmd/$(LINTER_NAME)/

vet: build
	go vet -vettool=./$(LINTER_NAME) ./...