// Package dedup provides file-based deduplication using BadgerDB
package dedup

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/dgraph-io/badger/v4"
)

// Step constants for tracking different pipeline stages
const (
	StepDropbox   = "dropbox"
	StepPaperless = "paperless"
)

// Record stores metadata about an uploaded file
type Record struct {
	Filename    string     `json:"filename"`
	DropboxAt   *time.Time `json:"dropbox_at,omitempty"`
	PaperlessAt *time.Time `json:"paperless_at,omitempty"`
}

// Service provides deduplication functionality
type Service struct {
	db *badger.DB
}

// NewService creates a new deduplication service
func NewService(dbPath string) (*Service, error) {
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create dedup directory: %w", err)
	}

	opts := badger.DefaultOptions(dbPath)
	opts.Logger = nil // Disable badger's verbose logging

	db, err := badger.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to open dedup database: %w", err)
	}

	return &Service{db: db}, nil
}

// Close closes the dedup database
func (s *Service) Close() error {
	return s.db.Close()
}

// IsStepCompleted checks if a specific step has been completed for a file
func (s *Service) IsStepCompleted(hash string, step string) (bool, error) {
	var completed bool
	err := s.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte(hash))
		if err == badger.ErrKeyNotFound {
			completed = false
			return nil
		}
		if err != nil {
			return err
		}

		return item.Value(func(val []byte) error {
			var record Record
			if err := json.Unmarshal(val, &record); err != nil {
				return err
			}
			switch step {
			case StepDropbox:
				completed = record.DropboxAt != nil
			case StepPaperless:
				completed = record.PaperlessAt != nil
			}
			return nil
		})
	})
	if err != nil {
		return false, fmt.Errorf("failed to check step completion: %w", err)
	}
	return completed, nil
}

// RecordStep marks a specific step as completed for a file
func (s *Service) RecordStep(hash string, filename string, step string) error {
	now := time.Now()

	return s.db.Update(func(txn *badger.Txn) error {
		// Get existing record or create new one
		var record Record
		item, err := txn.Get([]byte(hash))
		if err == nil {
			// Record exists, unmarshal it
			err = item.Value(func(val []byte) error {
				return json.Unmarshal(val, &record)
			})
			if err != nil {
				return err
			}
		}
		// If key not found, we create a new record

		// Update record fields
		record.Filename = filename
		switch step {
		case StepDropbox:
			record.DropboxAt = &now
		case StepPaperless:
			record.PaperlessAt = &now
		}

		data, err := json.Marshal(record)
		if err != nil {
			return fmt.Errorf("failed to marshal record: %w", err)
		}

		return txn.Set([]byte(hash), data)
	})
}

// CalculateHash computes SHA256 hash of a file
func CalculateHash(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("failed to hash file: %w", err)
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

// DefaultDBPath returns the default database path for deduplication
func DefaultDBPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".local", "share", "scanner", "dedup.db")
	}
	return filepath.Join(home, ".local", "share", "scanner", "dedup.db")
}
