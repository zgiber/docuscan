# Document Scanner CLI

A Go CLI tool for automated document scanning, OCR, LLM classification, and upload to Paperless-ngx.

## Current Status

✅ **Phase 2 Complete**: Full process workflow implementation
- ✅ CLI commands: `scan`, `process`, `watch`
- ✅ Configuration loading from YAML
- ✅ OCR processing with ocrmypdf
- ✅ Text extraction with pdftotext
- ✅ Mistral API classifier
- ✅ Paperless-ngx client
- ✅ Storage and Dropbox backup
- ✅ Complete process pipeline integration
- ✅ Logging with slog
- ✅ Error handling

## Installation & Deployment

### Build for Raspberry Pi

```bash
# Build the ARM64 binary for Raspberry Pi
./build.sh

# This creates scanner_linux_arm64 ready for deployment
```

### Deploy to Raspberry Pi

```bash
# Edit the deployment script with your Pi's details
nano deploy_pi.sh

# Run deployment (no sudo required!)
./deploy_pi.sh
```

**Notes**:
- The deployment script automatically handles path expansion using actual home directory paths
- All operations are performed exclusively on the Raspberry Pi (no host modifications)
- Uses SSH for all remote operations

### Usage on Raspberry Pi

```bash
# After deployment, on the Pi:
ssh pi@raspberrypi
source ~/.bashrc  # Load the updated PATH

# Show help
scanner --help

# Process existing PDF (main workflow)
scanner process document.pdf

# Use custom config path
scanner --config ~/.config/scanner/config.yaml process document.pdf
```

## Usage

```bash
# Show help
scanner --help

# Scan from scanner (not yet implemented - waiting for hardware)
scanner scan

# Process existing PDF through full pipeline
scanner process document.pdf

# Watch Dropbox inbox for new PDFs
scanner watch

# Use custom config
scanner --config /path/to/config.yaml process document.pdf
```

## Configuration

Create a `config.yaml` file:

```yaml
scanner:
  device: "canon_dr"
  source: "ADF Duplex"
  resolution: 300

ocr:
  command: "ocrmypdf"
  args: ["--skip-text", "--deskew", "--clean"]

mistral:
  api_key: "${MISTRAL_API_KEY}"  # Set in environment
  model: "mistral-small-latest"
  endpoint: "https://api.mistral.ai/v1/chat/completions"

paperless:
  url: "http://192.168.4.126:8000"
  api_token: "${PAPERLESS_TOKEN}"  # Set in environment

storage:
  raw_scans_dir: "~/scans/raw"
  dropbox:
    remote: "dropbox:scans/raw"
    inbox: "dropbox:inbox"

naming:
  format: "YYYY-MM-DD_description"
  description_max_length: 40
```

## Process Workflow

The `process` command implements the full document processing pipeline:

1. **OCR Processing**: Checks if PDF needs OCR, runs ocrmypdf if needed
2. **Text Extraction**: Extracts text using pdftotext
3. **Classification**: Sends text to Mistral API for metadata extraction
4. **Filename Generation**: Creates filename from date + description
5. **Storage**: Saves raw file locally
6. **Backup**: Uploads to Dropbox using rclone
7. **Paperless Upload**: Uploads document with metadata to Paperless-ngx

## Requirements

### External Dependencies

The following tools must be installed and in PATH:
- `pdftotext` (poppler-utils) - for text extraction
- `ocrmypdf` - for OCR processing
- `rclone` - for Dropbox operations

### Environment Variables

```bash
export MISTRAL_API_KEY="your-mistral-api-key"
export PAPERLESS_TOKEN="your-paperless-token"
```

## Development

```bash
# Run all tests
go test ./...

# Build for current platform
go build -o scanner cmd/scanner/main.go

# Cross-compile for ARM64 Linux (Raspberry Pi)
GOOS=linux GOARCH=arm64 go build -o scanner_linux_arm64 cmd/scanner/main.go

# Cross-compile for macOS ARM64 (Beelink)
GOOS=darwin GOARCH=arm64 go build -o scanner_macos_arm64 cmd/scanner/main.go

# Use build script for all platforms
./build.sh
```

## Next Steps

1. ✅ CLI structure and configuration
2. ✅ OCR processing component
3. ✅ Mistral classifier component
4. ✅ Paperless client implementation
5. ✅ Storage and backup functionality
6. ✅ Complete process pipeline integration
7. ⏳ Scanner component implementation (waiting for hardware)
8. ⏳ Watch command implementation
9. ⏳ Error handling and retry logic
10. ⏳ Testing with real documents

## Deployment

### Cross-compilation

The project includes a build script for easy cross-compilation:

```bash
# Build all platforms
./build.sh

# This creates:
# - scanner (current platform)
# - scanner_linux_arm64 (Raspberry Pi, ARM64 Linux)
# - scanner_macos_arm64 (Beelink, Apple Silicon)
# - scanner_windows_arm64.exe (Windows ARM64)
```

### No-Sudo Deployment (Recommended)

All deployment scripts use user-writable directories (`~/.local/bin/` and `~/.config/scanner/`) and **do not require sudo**.

#### Raspberry Pi Deployment (ARM64)

```bash
# Edit deploy_pi.sh with your Pi's hostname/IP
nano deploy_pi.sh

# Run deployment
./deploy_pi.sh

# After deployment, on the Pi:
ssh pi@raspberrypi
source ~/.bashrc  # Load the updated PATH
scanner --config ~/.config/scanner/config.yaml process test.pdf
```

#### Beelink Deployment (x64 Linux)

```bash
# Edit deploy_beelink.sh with your Beelink's hostname/IP
nano deploy_beelink.sh

# Run deployment
./deploy_beelink.sh

# After deployment, on the Beelink:
ssh user@beelink
source ~/.bashrc  # Load the updated PATH
scanner --config ~/.config/scanner/config.yaml process test.pdf
```

#### MacBook M1 Deployment (ARM64)

```bash
# Run the macOS deployment script
./deploy_macos.sh

# After deployment:
source ~/.zshrc  # or ~/.bashrc if you use bash
scanner --config ~/.config/scanner/config.yaml process test.pdf

# Alternative: Run directly without installation
./scanner_macos_arm64 --config config.yaml process test.pdf
```

### Manual Deployment (Alternative)

If you prefer manual deployment:

```bash
# On target device (Pi, Beelink, or Mac):
mkdir -p ~/.local/bin ~/.config/scanner

# Copy files (from your development machine):
scp scanner_* user@device:~/.local/bin/scanner
scp config.yaml user@device:~/.config/scanner/config.yaml

# Make executable:
chmod +x ~/.local/bin/scanner

# Add to PATH (add to ~/.bashrc or ~/.zshrc):
export PATH=$PATH:~/.local/bin
```

### Beelink Deployment (macOS)

```bash
# Copy to Beelink
scp scanner_macos_arm64 user@beelink:/usr/local/bin/scanner
scp config.yaml user@beelink:~/scanner_config.yaml

# Set permissions
ssh user@beelink "chmod +x /usr/local/bin/scanner"

# Test
ssh user@beelink "scanner --help"
```

## Dependencies

- Go 1.25+
- Cobra CLI framework
- YAML v3 for configuration
- Standard library for logging and utilities

## Testing

The system includes comprehensive unit tests for all components:

```bash
# Run all tests
go test ./...

# Run specific component tests
go test ./internal/ocr/
go test ./internal/classifier/
go test ./internal/paperless/
go test ./internal/storage/
```

## Error Handling

The system handles errors gracefully:
- External command failures (OCR, text extraction)
- API failures (Mistral, Paperless)
- File system errors
- Context cancellation for graceful shutdown
