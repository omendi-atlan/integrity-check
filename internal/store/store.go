package store

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	DefaultBaselineName = ".integrity-check-baseline.json"
	HMACKeyEnv          = "INTEGRITY_CHECK_HMAC_KEY"
	defaultHMACKey      = "integrity-check-default-key-change-me" // For demo; production should use env
)

// Entry represents a single file's baseline record.
type Entry struct {
	Path         string    `json:"path"`
	SHA256       string    `json:"sha256"`
	Size         int64     `json:"size"`
	ModTime      time.Time `json:"mod_time"`
	LastUpdated  time.Time `json:"last_updated"`
}

// Baseline is the full store contents.
type Baseline struct {
	Version   string            `json:"version"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	RootPath  string            `json:"root_path"`
	Entries   map[string]Entry  `json:"entries"` // keyed by relative path
	HMAC      string            `json:"hmac"`    // HMAC-SHA256 of the JSON without this field
}

// Store manages reading/writing the baseline file.
type Store struct {
	path    string
	hmacKey []byte
}

// New creates a Store. baselinePath is the file that holds the baseline.
// If empty, defaults to .integrity-check-baseline.json in the current directory.
func New(baselinePath string) *Store {
	if baselinePath == "" {
		baselinePath = DefaultBaselineName
	}
	key := []byte(defaultHMACKey)
	if env := os.Getenv(HMACKeyEnv); env != "" {
		key = []byte(env)
	}
	return &Store{path: baselinePath, hmacKey: key}
}

// Path returns the baseline file path.
func (s *Store) Path() string {
	return s.path
}

// computeHMAC produces the HMAC of the baseline excluding the HMAC field itself.
func (s *Store) computeHMAC(b *Baseline) (string, error) {
	// Temporarily clear HMAC for canonical serialization
	orig := b.HMAC
	b.HMAC = ""
	data, err := json.Marshal(b)
	b.HMAC = orig
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, s.hmacKey)
	mac.Write(data)
	return hex.EncodeToString(mac.Sum(nil)), nil
}

// Save writes the baseline with a fresh HMAC and restricted permissions.
func (s *Store) Save(b *Baseline) error {
	now := time.Now().UTC()
	if b.CreatedAt.IsZero() {
		b.CreatedAt = now
	}
	b.UpdatedAt = now
	b.Version = "1"

	sig, err := s.computeHMAC(b)
	if err != nil {
		return fmt.Errorf("compute hmac: %w", err)
	}
	b.HMAC = sig

	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal baseline: %w", err)
	}

	// Atomic write via temp file
	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, ".integrity-check-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp: %w", err)
	}
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return fmt.Errorf("chmod temp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp: %w", err)
	}

	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("rename to %s: %w", s.path, err)
	}
	// Ensure final permissions
	_ = os.Chmod(s.path, 0600)
	return nil
}

// Load reads and verifies the baseline.
func (s *Store) Load() (*Baseline, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, fmt.Errorf("read baseline %s: %w", s.path, err)
	}

	var b Baseline
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, fmt.Errorf("unmarshal baseline: %w", err)
	}

	// Verify HMAC
	expected, err := s.computeHMAC(&b)
	if err != nil {
		return nil, fmt.Errorf("compute hmac for verify: %w", err)
	}
	if !hmac.Equal([]byte(b.HMAC), []byte(expected)) {
		return nil, fmt.Errorf("baseline integrity check failed: HMAC mismatch (possible tampering)")
	}
	return &b, nil
}

// Exists reports whether the baseline file is present.
func (s *Store) Exists() bool {
	_, err := os.Stat(s.path)
	return err == nil
}
