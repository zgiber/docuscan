# Document Scanner CLI

A Go CLI tool for automated document scanning, OCR, LLM classification,
and upload to Paperless-ngx.

## Features

- **OCR Processing** - Automatic text recognition with ocrmypdf
- **AI Classification** - Mistral API extracts metadata (date, tags, correspondent)
- **Cloud Backup** - Automatic Dropbox sync via rclone
- **Document Management** - Upload to Paperless-ngx with metadata
- **Deduplication** - Prevents re-processing the same file

## Installation

### Build

```bash
./build.sh
```

Creates:

- `scanner_linux_arm64` - Raspberry Pi binary
- `scanner` - Local development binary

### Deploy to Raspberry Pi

```bash
# Edit deploy_pi.sh with your Pi's IP/hostname, then:
./deploy_pi.sh
```

### Configure

Create `~/.config/scanner/config.yaml`:

```yaml
mistral:
  api_key: "${MISTRAL_API_KEY}"
  model: "mistral-small-latest"
  endpoint: "https://api.mistral.ai/v1/chat/completions"

paperless:
  url: "http://192.168.4.126:8000"
  api_token: "${PAPERLESS_TOKEN}"

storage:
  raw_scans_dir: "~/scans/raw"
  dropbox:
    remote: "Dropbox:scans/raw"
    inbox: "Dropbox:inbox"

naming:
  format: "YYYY-MM-DD_description"
  description_max_length: 40
```

Set environment variables:

```bash
export MISTRAL_API_KEY="your-api-key"
export PAPERLESS_TOKEN="your-paperless-token"
```

## Usage

```bash
# Process a PDF through the full pipeline
scanner process document.pdf

# Use custom config
scanner --config ~/.config/scanner/config.yaml process document.pdf

# Show help
scanner --help
```

## Workflow

1. **OCR** - Checks if PDF needs OCR, runs ocrmypdf if needed
2. **Extract Text** - Extracts text using pdftotext
3. **Classify** - Sends to Mistral API for metadata extraction
4. **Save Local** - Stores in `~/scans/raw/`
5. **Backup Dropbox** - Copies to Dropbox via rclone
6. **Upload Paperless** - Uploads with metadata to Paperless-ngx

Each step is tracked separately - if Dropbox fails, re-running will skip
completed steps and retry Dropbox.

## Requirements

External tools (install via apt on Debian/Ubuntu):

```bash
sudo apt install -y pdftotext ocrmypdf rclone
```

Configure rclone for Dropbox:

```bash
rclone config
```

## Development

```bash
# Run tests
go test ./...

# Build locally
go build -o scanner cmd/scanner/main.go
```

## File Locations

```text
~/.local/bin/scanner          # Binary
~/.config/scanner/config.yaml # Configuration
~/.local/share/scanner/       # Dedup database
~/scans/raw/                  # Raw scans
```

## License

MIT
