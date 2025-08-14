#!/bin/bash

# Package script for LiveKit WebSocket Bridge
# Creates distribution packages for all platforms

set -e

VERSION=${1:-"1.0.0"}
PACKAGE_DIR="packages"

echo "Packaging LiveKit WebSocket Bridge v${VERSION}..."

# Clean and create package directory
rm -rf ${PACKAGE_DIR}
mkdir -p ${PACKAGE_DIR}

# Build all platforms first
./scripts/build-cross-platform.sh

# Package each platform
platforms=("linux-amd64" "linux-arm64" "windows-amd64" "darwin-amd64" "darwin-arm64")

for platform in "${platforms[@]}"; do
    echo "Packaging ${platform}..."
    
    # Create platform directory
    platform_dir="${PACKAGE_DIR}/livekit-websocket-bridge-${VERSION}-${platform}"
    mkdir -p "${platform_dir}"
    
    # Copy binary
    if [[ $platform == *"windows"* ]]; then
        cp "build/livekit-websocket-bridge-${platform}.exe" "${platform_dir}/"
    else
        cp "build/livekit-websocket-bridge-${platform}" "${platform_dir}/"
    fi
    
    # Copy documentation and web client
    cp README.md "${platform_dir}/"
    cp CHANGELOG.md "${platform_dir}/"
    cp index.html "${platform_dir}/"
    cp -r docs "${platform_dir}/"
    
    # Copy example configuration files
    cp config.example.json "${platform_dir}/"
    cp config.example.yaml "${platform_dir}/"
    cp config.production.json "${platform_dir}/"
    
    # Create archive
    cd ${PACKAGE_DIR}
    if [[ $platform == *"windows"* ]]; then
        zip -r "livekit-websocket-bridge-${VERSION}-${platform}.zip" "livekit-websocket-bridge-${VERSION}-${platform}/"
    else
        tar -czf "livekit-websocket-bridge-${VERSION}-${platform}.tar.gz" "livekit-websocket-bridge-${VERSION}-${platform}/"
    fi
    cd ..
    
    # Clean up directory
    rm -rf "${platform_dir}"
done

echo "Packaging completed!"
echo "Packages created in ${PACKAGE_DIR}/ directory:"
ls -la ${PACKAGE_DIR}/

