# Scanner CLI Setup Guide

## Quick Start

### 1. Build

```bash
./build.sh
```

Creates:

- `scanner_linux_arm64` - Raspberry Pi binary
- `scanner` - Local test binary

### 2. Configure

Create `~/.config/scanner/config.yaml`:

```yaml
mistral:
  api_key: "${MISTRAL_API_KEY}"
  model: "mistral-small-latest"

paperless:
  url: "http://192.168.4.126:8000"
  api_token: "${PAPERLESS_TOKEN}"

storage:
  raw_scans_dir: "~/scans/raw"
  dropbox:
    remote: "Dropbox:scans/raw"
```

Set environment variables:

```bash
export MISTRAL_API_KEY="your-api-key"
export PAPERLESS_TOKEN="your-paperless-token"
```

### 3. Deploy to Raspberry Pi

```bash
# Edit IP in deploy_pi.sh, then:
./deploy_pi.sh
```

## Requirements

Install on Raspberry Pi:

```bash
sudo apt install -y pdftotext ocrmypdf rclone
```

Configure Dropbox:

```bash
rclone config
```

## Usage

```bash
# Process PDF
scanner process document.pdf

# With custom config
scanner --config ~/.config/scanner/config.yaml process document.pdf
```

## Troubleshooting

### PATH not found

```bash
echo 'export PATH=$PATH:~/.local/bin' >> ~/.bashrc
source ~/.bashrc
```

### Permission denied

```bash
chmod +x ~/.local/bin/scanner
```

## File Locations

- Binary: `~/.local/bin/scanner`
- Config: `~/.config/scanner/config.yaml`
- Data: `~/.local/share/scanner/`
- Scans: `~/scans/raw/`

## Uninstall

```bash
rm ~/.local/bin/scanner
rm -rf ~/.config/scanner
rm -rf ~/scans
```
