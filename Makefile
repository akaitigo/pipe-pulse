GO ?= go
BINARY ?= bin/pipe-pulse
PACKAGES ?= ./...
IMAGE ?= pipe-pulse:local

.DEFAULT_GOAL := help

.PHONY: help run build fmt fmt-check vet test check clean docker-build

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*## "; printf "Usage: make <target>\n\nTargets:\n"} /^[a-zA-Z_-]+:.*## / {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the server (fixture mode when GITHUB_TOKEN is empty)
	$(GO) run ./cmd/pipe-pulse

build: ## Build the server binary
	@mkdir -p $(dir $(BINARY))
	$(GO) build -trimpath -o $(BINARY) ./cmd/pipe-pulse

fmt: ## Format Go source files
	$(GO) fmt $(PACKAGES)

fmt-check: ## Fail if a Go source file is not gofmt-formatted
	@files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then \
		printf 'The following files need gofmt:\n%s\n' "$$files"; \
		exit 1; \
	fi

vet: ## Run static analysis
	$(GO) vet $(PACKAGES)

test: ## Run unit and integration tests
	$(GO) test $(PACKAGES)

check: fmt-check vet test build ## Run all checks used by CI

clean: ## Remove local build and coverage output
	rm -rf -- bin coverage dist

docker-build: ## Build the local container image
	docker build --tag $(IMAGE) .
