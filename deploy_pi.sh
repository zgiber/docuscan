#!/bin/bash

# Deployment script for Raspberry Pi (no sudo required)
# Focused deployment for document scanning workflow

set -e

echo "🚀 Deploying Document Scanner to Raspberry Pi..."

# Get Raspberry Pi IP or hostname
PI_HOST="zoltan@192.168.4.130"  # Change this to your Pi's IP or hostname

# Check if binary exists
echo "🔍 Checking build artifacts..."
if [ ! -f "scanner_linux_arm64" ]; then
    echo "❌ Error: scanner_linux_arm64 binary not found"
    echo "Please run ./build.sh first"
    exit 1
fi

if [ ! -f "config.yaml" ]; then
    echo "❌ Error: config.yaml not found"
    echo "Please ensure config.yaml exists in the current directory"
    exit 1
fi

echo "✅ All required files found"

echo "📁 Creating directories on Pi..."
ssh "${PI_HOST}" "mkdir -p \$HOME/.local/bin \$HOME/.config/scanner"

# Get the actual home directory path
PI_HOME=$(ssh "${PI_HOST}" "echo \$HOME")

# Copy binary to user directory (no sudo needed)
echo "📤 Copying binary..."
scp scanner_linux_arm64 "${PI_HOST}:${PI_HOME}/.local/bin/scanner"

# Copy config to XDG-compliant location
echo "📤 Copying config..."
scp config.yaml "${PI_HOST}:${PI_HOME}/.config/scanner/config.yaml"

# Set permissions
echo "🔧 Setting permissions..."
ssh "${PI_HOST}" "chmod +x ${PI_HOME}/.local/bin/scanner"

# Add ~/.local/bin to PATH if not already present
echo "🔄 Updating PATH on Pi..."
if ! ssh "${PI_HOST}" "grep -q '${PI_HOME}/.local/bin' ~/.bashrc"; then
    ssh "${PI_HOST}" "echo 'export PATH=\$PATH:${PI_HOME}/.local/bin' >> ~/.bashrc"
    ssh "${PI_HOST}" "echo '✅ Added ${PI_HOME}/.local/bin to PATH in ~/.bashrc'"
    ssh "${PI_HOST}" "echo 'Note: Run source ~/.bashrc or restart your session'"
fi

# Test deployment
echo "🧪 Testing deployment on Pi..."
ssh "${PI_HOST}" "bash -c '\$HOME/.local/bin/scanner --help'"

echo "✅ Deployment complete!"
echo ""
echo "📋 Summary:"
echo "  Binary: \$HOME/.local/bin/scanner"
echo "  Config: \$HOME/.config/scanner/config.yaml"
echo "  Storage: \$HOME/scans/raw/"
echo ""
echo "🚀 To process a document:"
echo "  ssh ${PI_HOST}"
echo "  source ~/.bashrc  # If you haven't already"
echo "  scanner process /path/to/document.pdf"
echo ""
echo "💡 Tips:"
echo "  - Ensure pdftotext, ocrmypdf, and rclone are installed on the Pi"
echo "  - Set MISTRAL_API_KEY and PAPERLESS_TOKEN in your environment"
echo "  - Check config.yaml for proper Dropbox and Paperless settings"
