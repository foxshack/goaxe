.PHONY: build test format lint-actions check

ifeq ($(OS),Windows_NT)
BINARY ?= axe-scanner.exe
else
BINARY ?= axe-scanner
endif

build:
	go build -o "$(BINARY)" ./cmd/scanner

test:
	go test ./...

format:
	go fmt ./...

lint-actions:
	actionlint

check: lint-actions test build
