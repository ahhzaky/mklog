# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get

# Binary name
BINARY_NAME=mklog

# Directories
CMD_DIR=cmd/mklog/main.go
BUILD_DIR=./build

# windows or linux
ifeq ($(OS),Windows_NT)
	CMD_CLEAN=del
	EXT=.exe
else
	CMD_CLEAN=rm -f
	EXT=
endif

all: clean test deps build-windows

build-windows:
	@echo "Building binary for current platform..."
	@echo "Running on Windows..."
	@echo "Binary created at $(BUILD_DIR)/$(BINARY_NAME).exe"
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME).exe $(CMD_DIR)

build-linux:
	@echo "Building binary for current platform..."
	@echo "Running on Linux..."
	@echo "Binary created at $(BUILD_DIR)/$(BINARY_NAME)"
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)

build-darwin:
	@echo "Building binary for current platform..."
	@echo "Running on Darwin..."
	@echo "Binary created at $(BUILD_DIR)/$(BINARY_NAME)"
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)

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
	@echo "Building and running the binary test..."
	@echo "Running on $(OS)..."
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME)$(EXT) $(CMD_DIR)
	@echo "Binary created at $(BUILD_DIR)/$(BINARY_NAME)$(EXT)"
	@echo "Running the binary..."
	$(BUILD_DIR)/$(BINARY_NAME) help

help:
	@echo "Makefile commands:"
	@echo "  all           - Clean, test, and build the project"
	@echo "  build-windows - Build the binary for Windows"
	@echo "  build-linux   - Build the binary for Linux"
	@echo "  build-darwin  - Build the binary for Darwin (macOS)"
	@echo "  test          - Run tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Download dependencies"
	@echo "  run           - Build and run the binary test"
	@echo "  help          - Show this help message"

.PHONY: all build-windows build-linux build-darwin test clean deps run help
