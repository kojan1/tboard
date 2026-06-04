# tboard — build and dev tasks. Requires Go 1.26 (uses the go1.26.0 SDK wrapper
# when the default `go` is older).

GO ?= $(shell command -v go1.26.0 2>/dev/null || echo go)
BIN := tboard
PKG := ./...
DIR ?= ./examples

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: run
run: ## Run the TUI against $(DIR) (default ./examples)
	$(GO) run ./cmd/tboard --dir $(DIR)

.PHONY: build
build: ## Build the tboard binary
	$(GO) build -o $(BIN) ./cmd/tboard

.PHONY: install
install: ## Install tboard to GOBIN
	$(GO) install ./cmd/tboard

.PHONY: test
test: ## Run all tests
	$(GO) test $(PKG)

.PHONY: cover
cover: ## Run tests with a coverage summary
	$(GO) test -cover $(PKG)

.PHONY: vet
vet: ## Run go vet
	$(GO) vet $(PKG)

.PHONY: fmt
fmt: ## Format all Go files
	$(GO) fmt $(PKG)

.PHONY: tidy
tidy: ## Tidy go.mod / go.sum
	$(GO) mod tidy

.PHONY: check
check: fmt vet test ## Format, vet, and test

.PHONY: clean
clean: ## Remove build artifacts
	rm -f $(BIN)
