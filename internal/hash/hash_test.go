package hash

import (
	"os"
	"path/filepath"
	"testing"
)

func TestComputeSHA256(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.log")
	content := []byte("hello integrity-check\n")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	got, err := ComputeSHA256(path)
	if err != nil {
		t.Fatal(err)
	}
	// Pre-computed SHA-256 of "hello integrity-check\n"
	want := "52c95ec625280e1e051230d687c8e7aec843c951ada882331d590bf9011ee079"
	if got != want {
		t.Fatalf("hash mismatch:\n got  %s\n want %s", got, want)
	}
	if len(got) != 64 {
		t.Fatalf("expected 64 hex chars, got %d: %s", len(got), got)
	}

	// Second call must be identical
	got2, err := ComputeSHA256(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != got2 {
		t.Fatalf("non-deterministic hash: %s vs %s", got, got2)
	}
}

func TestComputeSHA256Missing(t *testing.T) {
	_, err := ComputeSHA256("/nonexistent/path/that/does/not/exist")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}
