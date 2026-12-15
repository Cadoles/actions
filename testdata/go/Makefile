.DEFAULT_GOAL := help

.PHONY: help fmt lint test build

help: ## List the available targets
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-6s %s\n", $$1, $$2}'

fmt: ## Format the code
	gofmt -w .

lint: ## Lint the code
	golangci-lint run

test: ## Run the tests
	go test -race ./...

build: ## Build the binary
	go build -o bin/hello .
