package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Scanner   ScannerConfig   `yaml:"scanner"`
	OCR       OCRConfig       `yaml:"ocr"`
	Mistral   MistralConfig   `yaml:"mistral"`
	Paperless PaperlessConfig `yaml:"paperless"`
	Storage   StorageConfig   `yaml:"storage"`
	Naming    NamingConfig    `yaml:"naming"`
}

type ScannerConfig struct {
	Device     string `yaml:"device"`
	Source     string `yaml:"source"`
	Resolution int    `yaml:"resolution"`
}

type OCRConfig struct {
	Command string   `yaml:"command"`
	Args    []string `yaml:"args"`
}

type MistralConfig struct {
	APIKey   string `yaml:"api_key"`
	Model    string `yaml:"model"`
	Endpoint string `yaml:"endpoint"`
}

type PaperlessConfig struct {
	URL      string `yaml:"url"`
	APIToken string `yaml:"api_token"`
}

type StorageConfig struct {
	RawScansDir string `yaml:"raw_scans_dir"`
	Dropbox     struct {
		Remote string `yaml:"remote"`
		Inbox  string `yaml:"inbox"`
	} `yaml:"dropbox"`
}

type NamingConfig struct {
	Format            string `yaml:"format"`
	DescriptionMaxLen int    `yaml:"description_max_length"`
}

func LoadConfig(path string) (*Config, error) {
	if path == "" {
		// Check XDG config directory first
		home, err := os.UserHomeDir()
		if err == nil {
			xdgPath := filepath.Join(home, ".config", "scanner", "config.yaml")
			if _, err := os.Stat(xdgPath); err == nil {
				path = xdgPath
			}
		}
		// Fall back to current directory
		if path == "" {
			path = "config.yaml"
		}
	}

	// Expand home directory if needed
	if len(path) > 1 && path[0] == '~' {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}
		path = filepath.Join(home, path[2:])
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Expand home directory in paths
	config.Storage.RawScansDir = expandHomeDir(config.Storage.RawScansDir)

	return &config, nil
}

func expandHomeDir(path string) string {
	if len(path) > 1 && path[0] == '~' {
		home, err := os.UserHomeDir()
		if err != nil {
			return path // Fallback to original if home dir can't be determined
		}
		return filepath.Join(home, path[2:])
	}
	return path
}
