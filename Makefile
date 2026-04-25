.PHONY: all build install clean test

# Variables
BIN_DIR := $(HOME)/.local/bin
TOOLS := acopy adiff aprompt

# Default target when you just type 'make'
all: install

# Builds the binaries into a local ./bin folder (good for testing without overwriting globals)
build:
	@echo "🛠️  Building tools locally..."
	@mkdir -p bin
	go build -o bin/acopy ./cmd/acopy
	go build -o bin/adiff ./cmd/adiff
	go build -o bin/aprompt ./cmd/aprompt
	go build -o bin/amethod ./cmd/amethod
	go build -o bin/atree ./cmd/atree
	@echo "✅ Local build complete."

# Compiles and installs directly to your PATH
install:
	@echo "📦 Installing tools to $(BIN_DIR)..."
	go build -o $(BIN_DIR)/acopy ./cmd/acopy
	go build -o $(BIN_DIR)/adiff ./cmd/adiff
	go build -o $(BIN_DIR)/aprompt ./cmd/aprompt
	go build -o $(BIN_DIR)/amethod ./cmd/amethod
	go build -o $(BIN_DIR)/atree ./cmd/atree
	@echo "✅ All tools installed successfully!"

# Runs all tests
test:
	@echo "🧪 Running tests..."
	@go test ./... -v
	@echo "✅ All tests passed!"

# Cleans up the local bin folder
clean:
	@echo "🧹 Cleaning up..."
	@rm -rf bin/
	@echo "✅ Cleaned."
