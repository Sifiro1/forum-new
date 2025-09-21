#!/bin/bash

# Forum Startup Script
echo "Starting Forum Web Application..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed. Please install Go 1.22 or higher."
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.22"

if ! printf '%s\n%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V -C; then
    echo "Error: Go version $GO_VERSION is too old. Please upgrade to Go $REQUIRED_VERSION or higher."
    exit 1
fi

# Install dependencies
echo "Installing dependencies..."
go mod tidy

if [ $? -ne 0 ]; then
    echo "Error: Failed to install dependencies"
    exit 1
fi

# Create data directory
mkdir -p data

# Build the application
echo "Building application..."
go build -o forum ./cmd/forum

if [ $? -ne 0 ]; then
    echo "Error: Build failed"
    exit 1
fi

# Start the server
echo "Starting server on http://localhost:9000"
echo "Press Ctrl+C to stop the server"
./forum
