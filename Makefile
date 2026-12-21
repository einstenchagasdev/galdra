SHELL := /usr/bin/env bash
export PATH := $(HOME)/.local/bin:$(HOME)/.local/share/mise/shims:$(PATH)

BUILD_DIR ?= /tmp/galdra-build
DIST_DIR ?= /tmp/galdra-dist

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
	CGO_ENABLED=0 go build -trimpath -o "$(BUILD_DIR)/galdra" ./cmd/galdra

dist:
	@mkdir -p "$(DIST_DIR)"
	CGO_ENABLED=0 go build -trimpath -o "$(DIST_DIR)/galdra" ./cmd/galdra
