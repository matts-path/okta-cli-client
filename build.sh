#!/bin/bash

# Build script that injects git-based version information
set -e

# Function to get version from git
get_version() {
    # Try to get the latest git tag
    if git_tag=$(git describe --tags --exact-match 2>/dev/null); then
        # We're on a tagged commit
        echo "$git_tag"
    elif git_tag=$(git describe --tags --abbrev=0 2>/dev/null); then
        # Get latest tag and create local build version with datetime stamp
        datetime=$(date +%y%m%d%H%M 2>/dev/null || echo "0000000000")
        
        # Always add -rc + datetime for local builds (not on exact tag)
        echo "${git_tag}-rc${datetime}"
    else
        # No tags found, use datetime stamp
        datetime=$(date +%y%m%d%H%M 2>/dev/null || echo "0000000000")
        echo "v0.0.0-rc${datetime}"
    fi
}

# Handle --version-only flag
if [[ "$1" == "--version-only" ]]; then
    get_version
    exit 0
fi

# Get version, build date, and build time
VERSION=$(get_version)
BUILD_DATE=$(date +"%Y-%m-%d")
BUILD_TIME=$(date +"%H:%M:%S")

echo "Building with version: $VERSION"
echo "Build date: $BUILD_DATE"
echo "Build time: $BUILD_TIME"

# Build with injected version info
go build -ldflags "-X main.version=$VERSION -X main.buildDate=$BUILD_DATE -X main.buildTime=$BUILD_TIME" "$@"

echo "✅ Build completed successfully!"
echo ""
echo "Version info:"
./okta-cli-client version