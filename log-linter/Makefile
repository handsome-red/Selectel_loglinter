LINTER_NAME := my_linter
LINTER_PATH := cmd/loglinter/main.go
TESTS		:= pkg/loglinter/testdata/src/simple/simple.go

all: clean build tests

build:
	go build -o $(LINTER_NAME) $(LINTER_PATH)

tests:
	-./$(LINTER_NAME) $(TESTS)

clean:
	rm -rf $(LINTER_NAME)

.PHONY: all clean build
