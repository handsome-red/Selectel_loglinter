LINTER_NAME := selectel_linter

.PHONY: lint test build vet ci-lint ci-test ci-all

default: lint test vet

test:
	go test -v -cover ./pkg/analyzer/...

lint:
	./$(LINTER_NAME) ./...

build:
	go build ./cmd/$(LINTER_NAME)/

vet: build
	go vet -vettool=./$(LINTER_NAME) ./...

ci-lint:
	@echo "Running linter in CI mode..."
	./selectel_linter ./...

ci-test:
	@echo "Running tests with coverage..."
	go test -v -cover -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

ci-all: ci-test ci-lint
	@echo "CI checks passed!"

test-matrix:
	@echo "Testing on Go $(GO_VERSION)"
	go test -v ./...