# EscribIA Makefile

# Se o projeto incluir um toolchain Go local em .tools/, usa ele; senão, usa o Go do PATH.
ifneq ($(wildcard .tools/go/bin/go),)
export PATH := $(CURDIR)/.tools/go/bin:$(PATH)
endif

BINARY_NAME=escribia
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS=-ldflags "-X main.version=$(VERSION)"

.PHONY: build run test test-coverage clean tidy install setup-go

setup-go:
	@echo "Go local disponivel em .tools/go/bin/"
	@go version

build:
	go build $(LDFLAGS) -o bin/$(BINARY_NAME) ./cmd/escribia

run: build
	./bin/$(BINARY_NAME)

dev:
	go run $(LDFLAGS) ./cmd/escribia

test:
	go test ./...

test-coverage:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -1
	go tool cover -html=coverage.out -o coverage.html
	@echo "Relatório: coverage.html"

tidy:
	go mod tidy

clean:
	rm -rf bin/

install: build
	cp bin/$(BINARY_NAME) $(GOPATH)/bin/$(BINARY_NAME)

# Cross-compilation
build-all: build-linux build-darwin build-windows

build-linux:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-amd64 ./cmd/escribia

build-darwin:
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-arm64 ./cmd/escribia

build-windows:
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-windows-amd64.exe ./cmd/escribia
