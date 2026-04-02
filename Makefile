BINARY     := pobb-gear
MODULE     := github.com/sathyabhat/pobb-gear
CMD        := ./cmd/pobb-gear
BUILD_DIR  := ./bin

# Embed version from git tag, fall back to "dev"
VERSION    := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT     := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.buildDate=$(BUILD_DATE)"

.PHONY: all build test lint vet fmt clean install help

## all: build the binary (default target)
all: build

## build: compile the binary into ./bin/
build:
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY) $(CMD)
	@echo "Built $(BUILD_DIR)/$(BINARY)"

## install: install the binary to GOPATH/bin
install:
	go install $(LDFLAGS) $(CMD)

## test: run all tests
test:
	go test ./... -count=1

## test-verbose: run all tests with verbose output
test-verbose:
	go test ./... -count=1 -v

## test-cover: run tests and open an HTML coverage report
test-cover:
	go test ./... -count=1 -coverprofile=coverage.out
	go tool cover -html=coverage.out

## vet: run go vet
vet:
	go vet ./...

## fmt: format all Go source files
fmt:
	gofmt -w .

## lint: run golangci-lint (must be installed separately)
lint:
	golangci-lint run ./...

## clean: remove build artefacts
clean:
	rm -rf $(BUILD_DIR) coverage.out

## help: print this help message
help:
	@echo "Usage: make <target>"
	@echo ""
	@sed -n 's/^## //p' $(MAKEFILE_LIST) | column -t -s ':'
