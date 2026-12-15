PYTHON ?= python3
MARKDOWNLINT ?= npx --yes markdownlint-cli2@0.24.2
ACTIONLINT ?= go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
ZIZMOR ?= zizmor

.DEFAULT_GOAL := help

.PHONY: help fmt lint test build

help: ## List the available targets
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-6s %s\n", $$1, $$2}'

fmt: ## Nothing to format
	@echo "Nothing to format."

lint: ## Lint workflows, YAML and Markdown
	$(ACTIONLINT)
	$(ZIZMOR) --offline .github/workflows
	$(PYTHON) -m yamllint .
	$(MARKDOWNLINT) "**/*.md"

test: ## Tested by the ci workflow, against testdata/
	@echo "The ci workflow runs the shared workflows against testdata/."

build: ## Nothing to build
	@echo "Nothing to build."
