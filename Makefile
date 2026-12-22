SHELL := /usr/bin/env bash
export PATH := $(HOME)/.local/bin:$(HOME)/.local/share/mise/shims:$(PATH)

BUILD_DIR ?= /tmp/galdra-build
DIST_DIR ?= /tmp/galdra-dist

VERSION ?= $(patsubst v%,%,$(or $(shell git describe --tags --abbrev=0 2>/dev/null),0.0.0))
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.buildDate=$(BUILD_DATE)

.PHONY: fmt vet test build dist

fmt:
	@unformatted="$$(gofmt -l .)"; \
	if [[ -n "$$unformatted" ]]; then \
		echo "Unformatted Go files:"; \
		printf "%s\n" "$$unformatted"; \
		exit 1; \
	fi

vet:
	go vet ./...

test:
	go test -race -count=1 ./...

build:
	@mkdir -p "$(BUILD_DIR)"
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o "$(BUILD_DIR)/galdra" ./cmd/galdra

dist:
	@mkdir -p "$(DIST_DIR)"
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o "$(DIST_DIR)/galdra" ./cmd/galdra
