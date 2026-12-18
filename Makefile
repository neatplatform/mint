## Common development tasks for this library.
## Run `make` or `make help` to list all available targets.
##

.DEFAULT_GOAL := help
SHELL         := /bin/bash

COVERAGE_PROFILE := coverage.out
COVERAGE_REPORT  := coverage.html


#### Go

.PHONY: fmt
fmt: ## Format all Go source files
	go fmt ./...

.PHONY: vet
vet: ## Run go vet on all packages
	go vet ./...

.PHONY: tidy
tidy: ## Tidy the go.mod and go.sum files
	go mod tidy

.PHONY: build
build: ## Build all packages
	go build ./...

.PHONY: test
test: ## Run all tests
	go test ./...

.PHONY: test-race
test-race: ## Run all tests with the race detector
	go test -race ./...

.PHONY: coverage
coverage: ## Run all tests and generate a coverage report
	go test -covermode=atomic -coverprofile=$(COVERAGE_PROFILE) ./...
	go tool cover -func=$(COVERAGE_PROFILE)
	go tool cover -html=$(COVERAGE_PROFILE) -o $(COVERAGE_REPORT)

.PHONY: clean
clean: ## Remove generated files
	rm -f $(COVERAGE_PROFILE) $(COVERAGE_REPORT)


#### Help

.PHONY: help
help: ## Show this help
	@awk 'BEGIN { FS = ":.*## " } \
		/^####/ { printf "\n\033[1m%s\033[0m\n\n", substr($$0, 6) } \
		/^[a-zA-Z0-9._-]+:.*## / { printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@echo
