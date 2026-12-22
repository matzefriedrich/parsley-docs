.PHONY: help init update-docs build start docker-build docker-run clean

BIN_DIR := $(shell pwd)/bin
GOMARKDOC := $(BIN_DIR)/gomarkdoc

# Default target
all: build

help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

init: ## Install gomarkdoc into ./bin
	@echo "Setting up local bin directory..."
	mkdir -p $(BIN_DIR)
	@echo "Installing gomarkdoc..."
	GOBIN=$(BIN_DIR) go install github.com/princjef/gomarkdoc/cmd/gomarkdoc@latest
	@echo "Tool 'gomarkdoc' installed to $(BIN_DIR)"
	@echo ""
	@echo "Note: 'retype' should be installed globally if not already present:"
	@echo "  dotnet tool install retypeapp --global"

update-docs: ## Regenerate package docs from ../parsley
	@if [ ! -d "../parsley" ]; then \
		echo "Warning: ../parsley directory not found. update-package-docs.sh may fail."; \
	fi
	PATH=$(BIN_DIR):$$PATH ./update-package-docs.sh

build: ## Build the documentation site
	retype build

start: ## Preview the site locally
	retype start

docker-build: ## Build the Docker image
	docker build --rm -t parsley-docs -f Dockerfile .

docker-run: ## Serve the Docker image on port 27821
	@echo "Documentation will be available at http://localhost:27821"
	docker run --rm -p 27821:80 parsley-docs

clean: ## Remove bin/ and .retype/
	@echo "Cleaning up..."
	rm -rf $(BIN_DIR)
	rm -rf .retype
