#!/bin/bash
set -e

cd "$(dirname "$0")"

echo "Building mermaid-renderer-ffi..."

# Detect current platform
ARCH=$(uname -m)
OS=$(uname -s)

# Build for current platform first
echo "Building for current platform ($OS/$ARCH)..."
cargo build --release

# Copy to appropriate lib directory
if [ "$OS" = "Darwin" ]; then
    if [ "$ARCH" = "arm64" ]; then
        mkdir -p ../lib/darwin_arm64
        cp target/release/libmermaid_renderer.a ../lib/darwin_arm64/
        echo "Copied to lib/darwin_arm64/"
    else
        mkdir -p ../lib/darwin_amd64
        cp target/release/libmermaid_renderer.a ../lib/darwin_amd64/
        echo "Copied to lib/darwin_amd64/"
    fi
elif [ "$OS" = "Linux" ]; then
    mkdir -p ../lib/linux_amd64
    cp target/release/libmermaid_renderer.a ../lib/linux_amd64/
    echo "Copied to lib/linux_amd64/"
fi

echo "Build complete!"
echo ""
echo "To cross-compile for other platforms, you'll need:"
echo "  - For Linux from macOS: cargo install cross"
echo "  - For macOS x86_64 from arm64: rustup target add x86_64-apple-darwin"
echo ""
echo "Cross-compile commands:"
echo "  rustup target add x86_64-apple-darwin"
echo "  cargo build --release --target x86_64-apple-darwin"
echo "  cp target/x86_64-apple-darwin/release/libmermaid_renderer.a ../lib/darwin_amd64/"
