package scan

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/omendi-atlan/integrity-check/internal/hash"
	"github.com/omendi-atlan/integrity-check/internal/store"
)

// Options controls scanning behaviour.
type Options struct {
	// Exclude contains glob patterns (matched against relative path).
	Exclude []string
}

// Result holds the scan outcome for one path.
type Result struct {
	Root    string
	Entries map[string]store.Entry // relative path -> entry
}

// Scan walks path (file or directory) and produces SHA-256 entries.
func Scan(root string, opts Options) (*Result, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", root, err)
	}

	res := &Result{
		Root:    root,
		Entries: make(map[string]store.Entry),
	}

	if !info.IsDir() {
		// Single file
		rel := filepath.Base(root)
		if shouldExclude(rel, opts.Exclude) {
			return res, nil
		}
		entry, err := hashFile(root, rel)
		if err != nil {
			return nil, err
		}
		res.Entries[rel] = *entry
		return res, nil
	}

	// Directory walk
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		// Skip non-regular files (sockets, devices, etc.)
		fi, err := d.Info()
		if err != nil {
			return err
		}
		if !fi.Mode().IsRegular() {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		// Normalize to forward slashes for consistency
		rel = filepath.ToSlash(rel)

		if shouldExclude(rel, opts.Exclude) {
			return nil
		}

		entry, err := hashFile(path, rel)
		if err != nil {
			return err
		}
		res.Entries[rel] = *entry
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", root, err)
	}
	return res, nil
}

func hashFile(absPath, relPath string) (*store.Entry, error) {
	digest, err := hash.ComputeSHA256(absPath)
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(absPath)
	if err != nil {
		return nil, err
	}
	return &store.Entry{
		Path:        relPath,
		SHA256:      digest,
		Size:        fi.Size(),
		ModTime:     fi.ModTime().UTC(),
		LastUpdated: fi.ModTime().UTC(),
	}, nil
}

func shouldExclude(rel string, patterns []string) bool {
	for _, p := range patterns {
		// Simple suffix / prefix / exact / contains matching for MVP
		// Prefer filepath.Match for globs
		matched, err := filepath.Match(p, rel)
		if err == nil && matched {
			return true
		}
		// Also support ** style by checking if pattern is contained
		if strings.Contains(rel, strings.Trim(p, "*")) && strings.Contains(p, "*") {
			// crude fallback
			return true
		}
	}
	return false
}
