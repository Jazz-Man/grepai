.PHONY: build install test test-ast clean lint run docs docs-generate docs-build docs-dev fmt pre-commit

BINARY_NAME=grepai
VERSION?=0.1.0
BUILD_DIR=bin
LDFLAGS=-ldflags "-s -w -X main.version=$(VERSION)"

# Route go through rtk locally: token-optimized output for go test, go vet
# and the builds, with the exit code of the tool passing through. Plain go
# under CI, where CI=true is set by the runner and rtk is not installed, on a
# machine without rtk, and with NO_RTK=1 for whoever wants the raw output:
#
#     NO_RTK=1 make test
#
# golangci-lint stays plain: rtk 1.2.1 answers 0 for a run with findings and
# prints one line of them.
ifneq ($(CI)$(NO_RTK),)
GO_BIN := go
else ifeq ($(shell command -v rtk 2>/dev/null),)
GO_BIN := go
else
GO_BIN := rtk go
endif

build:
	@CGO_ENABLED=1 $(GO_BIN) build -tags treesitter $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/grepai

install:
	@CGO_ENABLED=1 $(GO_BIN) install -tags treesitter $(LDFLAGS) ./cmd/grepai

test:
	@$(GO_BIN) test -v -race ./...

# Treesitter-tagged tests (AST chunking, tree-sitter extractors, grammars).
# Excluded from `make test` by the build tag; the first run compiles the
# vendored grammars via cgo (minutes), subsequent runs hit the build cache.
test-ast:
	@CGO_ENABLED=1 $(GO_BIN) test -v -race -tags treesitter ./...

test-cover:
	@$(GO_BIN) test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html

clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Two runs: without build tags the linter does not see the files behind
# `//go:build treesitter`, and with the tag it does not see the files behind
# `//go:build !treesitter`.
lint:
	@golangci-lint run ./...
	@CGO_ENABLED=1 golangci-lint run --build-tags treesitter ./...

run: build
	./$(BUILD_DIR)/$(BINARY_NAME)

# Cross-compilation
build-all: build-linux build-darwin build-windows

build-linux:
	@GOOS=linux GOARCH=amd64 $(GO_BIN) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/grepai
	@GOOS=linux GOARCH=arm64 $(GO_BIN) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 ./cmd/grepai

build-darwin:
	@GOOS=darwin GOARCH=amd64 $(GO_BIN) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/grepai
	@GOOS=darwin GOARCH=arm64 $(GO_BIN) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/grepai

build-windows:
	@GOOS=windows GOARCH=amd64 $(GO_BIN) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/grepai

# Documentation
docs: docs-build

docs-generate:
	@go run cmd/gendocs/main.go

docs-build: docs-generate
	@cd docs && npm ci && npm run build

docs-dev: docs-generate
	@cd docs && npm install && npm run dev

# Code formatting: the formatters of .golangci.yml (goimports)
fmt:
	@golangci-lint fmt

# Pre-commit checks: format, vet, lint, and test
pre-commit: fmt lint
	@$(GO_BIN) vet ./...
	@$(GO_BIN) test -race ./...
	@echo "✓ All checks passed! Ready to commit."
