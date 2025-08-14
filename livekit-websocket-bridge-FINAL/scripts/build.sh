#!/bin/bash

# Build script for LiveKit WebSocket Bridge
# This script builds the application for the current platform

set -e

echo "Building LiveKit WebSocket Bridge..."

# Set Go path
export PATH=/usr/local/go/bin:$PATH

# Build the application
go build -o livekit-websocket-bridge ./cmd/

echo "Build completed successfully!"
echo "Binary created: livekit-websocket-bridge"
echo "Size: $(du -h livekit-websocket-bridge | cut -f1)"

