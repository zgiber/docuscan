# Document Scanner CLI - Raspberry Pi Setup Guide

## Quick Start

### 1. Build for Raspberry Pi

```bash
./build.sh
```

This creates:

- `scanner_linux_arm64` - Raspberry Pi (ARM64) - **Main binary for deployment**
- `scanner` - Local test binary for your development machine

### 2. Configure

Edit `config.yaml` with your settings:

```yaml
mistral:
  api_key: "${MISTRAL_API_KEY}"  # Set in environment or replace
  model: "mistral-small-latest"
  endpoint: "https://api.mistral.ai/v1/chat/completions"

paperless:
  url: "http://192.168.4.126:8000"
  api_token: "${PAPERLESS_TOKEN}"  # Set in environment or replace

storage:
  raw_scans_dir: "~/scans/raw"
  dropbox:
    remote: "dropbox:scans/raw"
    inbox: "dropbox:inbox"
```

### 3. Deploy to Raspberry Pi

```bash
# Edit hostname/IP in deploy_pi.sh (already set to your Pi's IP)
nano deploy_pi.sh

# Deploy (no sudo required!)
./deploy_pi.sh
```

## Configuration

### Environment Variables

Set these on each device or in `config.yaml`:

```bash
# Mistral API key
export MISTRAL_API_KEY="your-api-key"

# Paperless token
export PAPERLESS_TOKEN="your-paperless-token"
```

### Configuration File

The config file uses these locations:

- **Binary**: `~/.local/bin/scanner`
- **Config**: `~/.config/scanner/config.yaml`
- **Raw scans**: `~/scans/raw/`

## Requirements

### External Tools

Install these on your Raspberry Pi:

```bash
# On Raspberry Pi (Debian/Ubuntu)
sudo apt update
sudo apt install -y pdftotext ocrmypdf rclone
```

### Dropbox Setup

Configure rclone for Dropbox:

```bash
rclone config
# Follow prompts to set up Dropbox remote
```

## Testing

### Test Process Command

```bash
# On Raspberry Pi after deployment:
scanner process test.pdf

# With custom config path:
scanner --config ~/.config/scanner/config.yaml process test.pdf
```

### Expected Output

```text
✅ Process completed: 2024-02-09_invoice.pdf
```

## Troubleshooting

### PATH Issues

If you get `command not found`:

```bash
# Check if ~/.local/bin is in your PATH
echo $PATH

# If not, add it:
echo 'export PATH=$PATH:~/.local/bin' >> ~/.bashrc
source ~/.bashrc
```

### Permission Issues

```bash
# Ensure binary is executable
chmod +x ~/.local/bin/scanner

# Ensure config directory exists
mkdir -p ~/.config/scanner
```

### Missing Dependencies

```bash
# Check for required tools
which pdftotext ocrmypdf rclone

# Install missing tools (see Requirements section)
```

## Deployment Scripts

### deploy_pi.sh

Deploys to Raspberry Pi using:

- Binary: `~/.local/bin/scanner`
- Config: `~/.config/scanner/config.yaml`
- No sudo required

### deploy_beelink.sh

Deploys to Beelink using:

- Binary: `~/.local/bin/scanner`
- Config: `~/.config/scanner/config.yaml`
- No sudo required

### deploy_macos.sh

Sets up on MacBook M1 using:

- Binary: `~/.local/bin/scanner`
- Config: `~/.config/scanner/config.yaml`
- No sudo required

## File Locations

```text
~/.local/bin/scanner          # Main binary
~/.config/scanner/config.yaml # Configuration
~/scans/raw/                  # Raw scan storage (created automatically)
```

## Updating

To update to a new version:

```bash
# Rebuild
git pull
./build.sh

# Redeploy
./deploy_pi.sh
./deploy_beelink.sh
./deploy_macos.sh
```

## Uninstalling

```bash
# Remove binary
rm ~/.local/bin/scanner

# Remove config
rm -rf ~/.config/scanner

# Remove scan storage (optional)
rm -rf ~/scans
```

## Support

For issues, check:

- External tool installation (`pdftotext`, `ocrmypdf`, `rclone`)
- Configuration file paths
- Environment variables
- PATH configuration
