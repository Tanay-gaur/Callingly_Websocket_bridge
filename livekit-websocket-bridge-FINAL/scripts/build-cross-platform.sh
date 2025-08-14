#!/bin/bash

# Cross-platform build script for LiveKit WebSocket Bridge
# This script builds the application for multiple platforms

set -e

echo "Building LiveKit WebSocket Bridge for multiple platforms..."

# Set Go path
export PATH=/usr/local/go/bin:$PATH

# Create build directory
mkdir -p build

# Build for Linux (amd64)
echo "Building for Linux (amd64)..."
GOOS=linux GOARCH=amd64 go build -o build/livekit-websocket-bridge-linux-amd64 ./cmd/

# Build for Linux (arm64)
echo "Building for Linux (arm64)..."
GOOS=linux GOARCH=arm64 go build -o build/livekit-websocket-bridge-linux-arm64 ./cmd/

# Build for Windows (amd64)
echo "Building for Windows (amd64)..."
GOOS=windows GOARCH=amd64 go build -o build/livekit-websocket-bridge-windows-amd64.exe ./cmd/

# Build for macOS (amd64)
echo "Building for macOS (amd64)..."
GOOS=darwin GOARCH=amd64 go build -o build/livekit-websocket-bridge-darwin-amd64 ./cmd/

# Build for macOS (arm64)
echo "Building for macOS (arm64)..."
GOOS=darwin GOARCH=arm64 go build -o build/livekit-websocket-bridge-darwin-arm64 ./cmd/

echo "Cross-platform build completed successfully!"
echo "Binaries created in build/ directory:"
ls -la build/

