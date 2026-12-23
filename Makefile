SHELL := /bin/bash
.DEFAULT_GOAL := help

GO          ?= go
GOFMT       ?= gofmt
PKG         ?= ./...
TEST_FLAGS  ?= -v
TEST_PATTERN ?=
COVERAGE_FILE ?= coverage.out
EXAMPLE_DIR ?= examples/temel_kullanim
STATICCHECK ?= honnef.co/go/tools/cmd/staticcheck@v0.8.2
GOVULNCHECK ?= golang.org/x/vuln/cmd/govulncheck@v1.11.0

.PHONY: help ci lint fmt fmt-check vet test test-short test-live test-race cover cover-html build-example run-example site site-test tidy clean

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

ci: fmt-check vet test-race build-example lint ## Run the full CI pipeline locally

fmt: ## Format Go sources with gofmt
	$(GOFMT) -w .

fmt-check: ## Fail if any Go source is not gofmt-formatted
	@files=$$($(GOFMT) -l .); \
	if [ -n "$$files" ]; then \
		echo "Format error: the following files are not formatted:"; \
		echo "$$files"; \
		exit 1; \
	fi

vet: ## Run go vet across all packages
	$(GO) vet $(PKG)

test: ## Run all tests, including live API tests (requires network)
	$(GO) test $(TEST_FLAGS) $(PKG)

test-short: ## Run unit tests only (skips live API tests)
	$(GO) test $(TEST_FLAGS) -short $(PKG)

test-live: ## Run live API tests only (requires network)
	$(GO) test $(TEST_FLAGS) -run TestLiveEndpoints ./tests

lint: ## Run staticcheck and govulncheck (versions match CI)
	$(GO) run $(STATICCHECK) $(PKG)
	$(GO) run $(GOVULNCHECK) $(PKG)

test-race: ## Run unit tests with the race detector
	$(GO) test $(TEST_FLAGS) -short -race $(PKG)

test-one: ## Run tests matching TEST_PATTERN (e.g. make test-one TEST_PATTERN=TestBisim)
	$(GO) test $(TEST_FLAGS) -short -run $(TEST_PATTERN) $(PKG)

cover: ## Run unit tests with coverage report
	$(GO) test -short -coverprofile=$(COVERAGE_FILE) $(PKG)
	$(GO) tool cover -func=$(COVERAGE_FILE)

cover-html: cover ## Generate and open an HTML coverage report
	$(GO) tool cover -html=$(COVERAGE_FILE)

site: ## Build the GitHub Pages site into site/dist
	cd site && $(GO) run . -out dist

site-test: ## Check the site: links, navigation and method coverage
	cd site && $(GO) vet ./... && $(GO) test ./...

tidy: ## Tidy go.mod (stdlib-only project; verify no drift)
	$(GO) mod tidy

build-example: ## Build the example program without leaving artifacts (mirrors CI)
	cd $(EXAMPLE_DIR) && $(GO) build -v -o /dev/null .

run-example: ## Run the example program against live APIs
	cd $(EXAMPLE_DIR) && $(GO) run .

clean: ## Remove coverage artifacts
	rm -f $(COVERAGE_FILE)
