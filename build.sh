#!/bin/bash

# Build script for Document Scanner CLI (Raspberry Pi focused)

set -e

echo "🚀 Building Document Scanner CLI for Raspberry Pi..."

# Build for current platform (for testing)
echo "📦 Building for current platform..."
go build -o scanner cmd/scanner/main.go

# Cross-compile for ARM64 Linux (Raspberry Pi)
echo "📦 Building for Raspberry Pi (Linux ARM64)..."
GOOS=linux GOARCH=arm64 go build -o scanner_linux_arm64 cmd/scanner/main.go

echo "✅ Build complete!"
echo ""
echo "Available binaries:"
ls -lh scanner_*

echo ""
echo "To deploy to Raspberry Pi:"
echo "  ./deploy_pi.sh"
echo ""
echo "To test locally:"
echo "  ./scanner --help"
