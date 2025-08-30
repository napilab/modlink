APP_NAME := modlink
VERSION  := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT   := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE     := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# Build flags
LDFLAGS := -X 'gitlab.nnz-ipc.net/pub/modlink/version.version=$(VERSION)' \
           -X 'gitlab.nnz-ipc.net/pub/modlink/version.commit=$(COMMIT)' \
           -X 'gitlab.nnz-ipc.net/pub/modlink/version.date=$(DATE)' \
           -X 'gitlab.nnz-ipc.net/pub/modlink/version.buildMode=development'

# Go build settings
CGO_ENABLED ?= 0
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

# Cross-compilation settings
BIN_DIR := bin
GOFILES := .
EXT ?=
LDFLAGS_RELEASE := -X 'gitlab.nnz-ipc.net/pub/modlink/version.version=$(VERSION)' \
                   -X 'gitlab.nnz-ipc.net/pub/modlink/version.commit=$(COMMIT)' \
                   -X 'gitlab.nnz-ipc.net/pub/modlink/version.date=$(DATE)' \
                   -X 'gitlab.nnz-ipc.net/pub/modlink/version.buildMode=release' \
                   -s -w

.PHONY: dev test test-coverage release xgo archive clean help

# Default target
help:

help:
	@echo "RTU Modbus Bridge Build System"
	@echo ""
	@echo "Available targets:"
	@echo "  dev           - Build development binary"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  release       - Build release binary for all platforms"
	@echo "  archive       - Create archives for all platforms"
	@echo "  clean         - Clean build artifacts"
	@echo "  help          - Show this help"

# Development build
dev:
	@echo "Building development binary..."
	CGO_ENABLED=$(CGO_ENABLED) GOOS=$(GOOS) GOARCH=$(GOARCH) go build -ldflags="$(LDFLAGS)" -o $(APP_NAME) .
	@echo "Binary built: $(APP_NAME)"

# Testing
test:
	@echo "Running tests..."
	go test -v ./...


test-coverage:
	@echo "Running tests with coverage..."
	@mkdir -p coverage
	go test -v -coverprofile=coverage/coverage.txt -covermode=count ./... | tee coverage/test-coverage.out
	@if [ -f coverage/coverage.txt ]; then \
		echo "Coverage summary:"; \
		go tool cover -func=coverage/coverage.txt; \
		echo "Generating Cobertura coverage report..."; \
		GOBIN_PATH=$$(go env GOPATH)/bin; \
		if [ -x "$$GOBIN_PATH/gocover-cobertura" ]; then \
			$$GOBIN_PATH/gocover-cobertura < coverage/coverage.txt > coverage/coverage.xml; \
			echo "Cobertura coverage report generated: coverage/coverage.xml"; \
		else \
			echo "Installing gocover-cobertura..."; \
			go install github.com/boumenot/gocover-cobertura@latest; \
			$$GOBIN_PATH/gocover-cobertura < coverage/coverage.txt > coverage/coverage.xml; \
			echo "Cobertura coverage report generated: coverage/coverage.xml"; \
		fi; \
		echo "Generating HTML coverage report..."; \
		go tool cover -html=coverage/coverage.txt -o coverage/coverage.html; \
		echo "HTML coverage report generated: coverage/coverage.html"; \
		if ! which go-junit-report >/dev/null 2>&1; then \
			echo "Installing go-junit-report..."; \
			go install github.com/jstemmer/go-junit-report/v2@latest; \
		fi; \
		cat coverage/test-coverage.out | $$(go env GOPATH)/bin/go-junit-report > coverage/junit.xml; \
		echo "JUnit report generated: coverage/junit.xml"; \
	fi

# JUnit report generation


# Cross-compilation
release: clean
	@echo "Cross-compiling for all platforms..."
	@$(MAKE) xgo GOOS=linux GOARCH=amd64
	@$(MAKE) xgo GOOS=linux GOARCH=arm64
	@$(MAKE) xgo GOOS=windows GOARCH=amd64 EXT=.exe
	@$(MAKE) xgo GOOS=windows GOARCH=arm64 EXT=.exe
	@$(MAKE) xgo GOOS=darwin GOARCH=arm64
	@$(MAKE) xgo GOOS=darwin GOARCH=amd64
	@echo "Cross-compilation completed!"

xgo:
	@mkdir -p $(BIN_DIR)/$(GOOS)-$(GOARCH)
	@echo "Building for $(GOOS)/$(GOARCH)..."
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build \
		-ldflags="$(LDFLAGS_RELEASE)" \
		-o $(BIN_DIR)/$(GOOS)-$(GOARCH)/$(APP_NAME)$(EXT) $(GOFILES)
	@ls -lh $(BIN_DIR)/$(GOOS)-$(GOARCH)/$(APP_NAME)$(EXT)

# Create archives for release
archive: release
	@echo "Creating archives..."
	@for dir in $(BIN_DIR)/*; do \
		if [ -d "$$dir" ]; then \
			platform=$$(basename $$dir); \
			echo "Creating archive for $$platform..."; \
			if echo "$$platform" | grep -q windows; then \
				cd "$$dir" && zip -q "../$(APP_NAME)-$(VERSION)-$$platform.zip" * && cd ../..; \
			else \
				tar -czf "$(BIN_DIR)/$(APP_NAME)-$(VERSION)-$$platform.tar.gz" -C "$$dir" .; \
			fi; \
		fi; \
	done
	@echo "Archives created:"
	@ls -lh $(BIN_DIR)/*.{tar.gz,zip} 2>/dev/null || true


# Cleanup
clean:
	@echo "Cleaning build artifacts..."
	rm -f $(APP_NAME)
	rm -rf $(BIN_DIR)
	rm -rf coverage
	rm -f *.tar.gz *.zip
