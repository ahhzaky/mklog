# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get

# Binary name
BINARY_NAME=mklog

# Directories
CMD_DIR=
BUILD_DIR=./build

# Go version
GO_VERSION=$(shell go version | awk '{print $$3}')

# windows or linux
ifeq ($(OS),Windows_NT)
	CMD_CLEAN=del
	EXT=.exe
else
	CMD_CLEAN=rm -f
	EXT=
endif

all: test deps build

build:
	@echo "Building binary for current platform..."
	@echo "Running on Windows..."
	@echo "Binary created at $(BUILD_DIR)/$(BINARY_NAME).exe"
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME).exe $(CMD_DIR)


cross-build:
	@echo "Cross-compiling for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(CMD_DIR)
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(CMD_DIR)
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(CMD_DIR)

test:
	@echo "Running tests..."
	$(GOTEST) ./...

clean:
	@echo "Cleaning build artifacts..."
	$(GOCLEAN)
	$(CMD_CLEAN) build\$(BINARY_NAME)$(EXT)

deps:
	@echo "Downloading dependencies..."
	$(GOGET) -v ./...

run:
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)
	./$(BUILD_DIR)/$(BINARY_NAME)

help:
	@echo "Makefile commands:"
	@echo "  all          - Clean, test, and build the project"
	@echo "  build        - Build the binary for the current platform"
	@echo "  cross-build  - Cross-compile for multiple platforms"
	@echo "  test         - Run tests"
	@echo "  clean        - Clean build artifacts"
	@echo "  deps         - Download dependencies"
	@echo "  run          - Build and run the binary"
	@echo "  help         - Show this help message"

.PHONY: all build cross-build test clean deps run help
