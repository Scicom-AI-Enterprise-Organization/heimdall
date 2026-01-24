BINARY ?= heimdall
GOFILES := $(shell find . -name '*.go' -not -path './vendor/*')

.PHONY: build test lint tidy

build:
	go build -o bin/$(BINARY) ./cmd/heimdall

test:
	go test ./...

lint:
	go vet ./...

tidy:
	go mod tidy
