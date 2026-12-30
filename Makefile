SHELL := /bin/sh
GO ?= go
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BIN_DIR := bin
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build build-linux-amd64 build-linux-arm64 test vet fmt check clean

build:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/wanmeter ./cmd/wanmeter

build-linux-amd64:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/wanmeter-linux-amd64 ./cmd/wanmeter

build-linux-arm64:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/wanmeter-linux-arm64 ./cmd/wanmeter

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w .

check: test vet build-linux-amd64 build-linux-arm64

clean:
	rm -rf $(BIN_DIR)
