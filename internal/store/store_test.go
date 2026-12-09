package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "baseline.json")
	s := New(path)

	b := &Baseline{
		RootPath: "/var/log",
		Entries: map[string]Entry{
			"syslog": {
				Path:        "syslog",
				SHA256:      "abc123",
				Size:        1024,
				ModTime:     time.Now().UTC(),
				LastUpdated: time.Now().UTC(),
			},
		},
	}

	if err := s.Save(b); err != nil {
		t.Fatal(err)
	}

	// Permissions should be restricted
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0077 != 0 {
		t.Errorf("baseline file should not be group/other readable, mode=%v", info.Mode().Perm())
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.RootPath != b.RootPath {
		t.Errorf("root mismatch: %s vs %s", loaded.RootPath, b.RootPath)
	}
	if len(loaded.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(loaded.Entries))
	}
	if loaded.Entries["syslog"].SHA256 != "abc123" {
		t.Errorf("hash mismatch")
	}
	if loaded.HMAC == "" {
		t.Error("HMAC should be set")
	}
}

func TestHMACTamperDetection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "baseline.json")
	s := New(path)

	b := &Baseline{
		RootPath: "/tmp",
		Entries: map[string]Entry{
			"a.log": {Path: "a.log", SHA256: "deadbeef", Size: 1},
		},
	}
	if err := s.Save(b); err != nil {
		t.Fatal(err)
	}

	// Tamper with the file
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Flip a byte in the middle
	data[len(data)/2] ^= 0xff
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	_, err = s.Load()
	if err == nil {
		t.Fatal("expected HMAC mismatch error after tampering")
	}
	if err != nil && !strings.Contains(err.Error(), "HMAC mismatch") {
		t.Fatalf("unexpected error: %v", err)
	}
}
