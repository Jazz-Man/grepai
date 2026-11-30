.PHONY: build install test test-ast clean lint run docs docs-generate docs-build docs-dev fmt pre-commit

BINARY_NAME=grepai
VERSION?=0.1.0
BUILD_DIR=bin
LDFLAGS=-ldflags "-s -w -X main.version=$(VERSION)"

build:
	CGO_ENABLED=1 go build -tags treesitter $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/grepai

install:
	CGO_ENABLED=1 go install -tags treesitter $(LDFLAGS) ./cmd/grepai

test:
	go test -v -race ./...

# Treesitter-tagged tests (AST chunking, tree-sitter extractors, grammars).
# Excluded from `make test` by the build tag; the first run compiles the
# vendored grammars via cgo (minutes), subsequent runs hit the build cache.
test-ast:
	CGO_ENABLED=1 go test -v -race -tags treesitter ./...

test-cover:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Two runs: without build tags the linter does not see the files behind
# `//go:build treesitter`, and with the tag it does not see the files behind
# `//go:build !treesitter`.
lint:
	golangci-lint run ./...
	CGO_ENABLED=1 golangci-lint run --build-tags treesitter ./...

run: build
	./$(BUILD_DIR)/$(BINARY_NAME)

# Cross-compilation
build-all: build-linux build-darwin build-windows

build-linux:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/grepai
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 ./cmd/grepai

build-darwin:
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/grepai
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/grepai

build-windows:
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/grepai

# Documentation
docs: docs-build

docs-generate:
	go run cmd/gendocs/main.go

docs-build: docs-generate
	cd docs && npm ci && npm run build

docs-dev: docs-generate
	cd docs && npm install && npm run dev

# Code formatting: the formatters of .golangci.yml (goimports)
fmt:
	golangci-lint fmt

# Pre-commit checks: format, vet, lint, and test
pre-commit: fmt lint
	go vet ./...
	go test -race ./...
	@echo "✓ All checks passed! Ready to commit."
