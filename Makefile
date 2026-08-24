GO ?= go
BINARY ?= bin/pipe-pulse
PACKAGES ?= ./...
IMAGE ?= pipe-pulse:local

.DEFAULT_GOAL := help

.PHONY: help run run-demo build fmt fmt-check vet test check clean docker-build

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*## "; printf "Usage: make <target>\n\nTargets:\n"} /^[a-zA-Z_-]+:.*## / {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the server with the explicitly selected profile
	$(GO) run ./cmd/pipe-pulse

run-demo: ## Run a credential-free offline demo with personal settings removed
	env -u GITHUB_TOKEN \
		-u GITHUB_TOKEN_FILE \
		-u PIPE_PULSE_REPOSITORIES \
		-u PIPE_PULSE_GITHUB_API_URL \
		-u PIPE_PULSE_GITHUB_API_VERSION \
		-u PIPE_PULSE_GITHUB_WEB_URL \
		-u PIPE_PULSE_DB_PATH \
		-u PIPE_PULSE_REFRESH_INTERVAL \
		-u PIPE_PULSE_REFRESH_JITTER \
		-u PIPE_PULSE_STALE_AFTER \
		-u PIPE_PULSE_RETENTION_DAYS \
		-u PIPE_PULSE_CONTAINER \
		-u PIPE_PULSE_ADDR \
		PIPE_PULSE_PROFILE=demo $(GO) run ./cmd/pipe-pulse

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
