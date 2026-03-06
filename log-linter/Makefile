LINTER_NAME := my_linter
LINTER_PATH := cmd/loglinter/main.go
TESTS		:= pkg/loglinter/testdata/src/simple/simple.go

all: clean build test

build:
	go build -o $(LINTER_NAME) $(LINTER_PATH)

test:
	go test -v ./pkg/loglinter/...

clean:
	go clean -testcache
	rm -rf $(LINTER_NAME)

.PHONY: all clean build
