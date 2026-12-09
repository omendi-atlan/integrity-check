package report

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/omendi-atlan/integrity-check/internal/store"
)

// Diff describes differences between baseline and current state.
type Diff struct {
	Unmodified []string
	Modified   []string // hash mismatch
	Added      []string
	Deleted    []string
}

// Compare builds a Diff from baseline entries and current scan entries.
func Compare(baseline map[string]store.Entry, current map[string]store.Entry) Diff {
	d := Diff{}
	seen := make(map[string]bool)

	for path, bEntry := range baseline {
		seen[path] = true
		cEntry, ok := current[path]
		if !ok {
			d.Deleted = append(d.Deleted, path)
			continue
		}
		if bEntry.SHA256 != cEntry.SHA256 {
			d.Modified = append(d.Modified, path)
		} else {
			d.Unmodified = append(d.Unmodified, path)
		}
	}

	for path := range current {
		if !seen[path] {
			d.Added = append(d.Added, path)
		}
	}

	sort.Strings(d.Unmodified)
	sort.Strings(d.Modified)
	sort.Strings(d.Added)
	sort.Strings(d.Deleted)
	return d
}

// PrintHuman prints a human-readable status report.
// Returns the exit code that should be used (0 = clean, 1 = changes detected, 2 = error already handled).
func PrintHuman(root string, d Diff) int {
	totalChecked := len(d.Unmodified) + len(d.Modified) + len(d.Deleted)
	hasChanges := len(d.Modified) > 0 || len(d.Added) > 0 || len(d.Deleted) > 0

	if !hasChanges {
		fmt.Printf("Status: Unmodified\n")
		fmt.Printf("Path:   %s\n", root)
		fmt.Printf("Files:  %d checked, all match baseline\n", totalChecked)
		return 0
	}

	fmt.Printf("Status: Modified (Hash mismatch)\n")
	fmt.Printf("Path:   %s\n", root)
	fmt.Println()

	if len(d.Modified) > 0 {
		fmt.Printf("Modified (%d):\n", len(d.Modified))
		for _, p := range d.Modified {
			fmt.Printf("  - %s\n", p)
		}
		fmt.Println()
	}
	if len(d.Added) > 0 {
		fmt.Printf("Added (%d):\n", len(d.Added))
		for _, p := range d.Added {
			fmt.Printf("  - %s\n", p)
		}
		fmt.Println()
	}
	if len(d.Deleted) > 0 {
		fmt.Printf("Deleted (%d):\n", len(d.Deleted))
		for _, p := range d.Deleted {
			fmt.Printf("  - %s\n", p)
		}
		fmt.Println()
	}

	fmt.Printf("Summary: %d unmodified, %d modified, %d added, %d deleted\n",
		len(d.Unmodified), len(d.Modified), len(d.Added), len(d.Deleted))
	return 1
}

// PrintJSON emits a machine-parseable summary (simple key=value for MVP).
func PrintJSON(root string, d Diff) {
	// Minimal structured output for scripting
	status := "Unmodified"
	if len(d.Modified) > 0 || len(d.Added) > 0 || len(d.Deleted) > 0 {
		status = "Modified"
	}
	fmt.Printf("status=%s\n", status)
	fmt.Printf("root=%s\n", root)
	fmt.Printf("unmodified=%d\n", len(d.Unmodified))
	fmt.Printf("modified=%d\n", len(d.Modified))
	fmt.Printf("added=%d\n", len(d.Added))
	fmt.Printf("deleted=%d\n", len(d.Deleted))
	if len(d.Modified) > 0 {
		fmt.Printf("modified_files=%s\n", strings.Join(d.Modified, ","))
	}
	if len(d.Added) > 0 {
		fmt.Printf("added_files=%s\n", strings.Join(d.Added, ","))
	}
	if len(d.Deleted) > 0 {
		fmt.Printf("deleted_files=%s\n", strings.Join(d.Deleted, ","))
	}
}

// Die prints an error to stderr and exits with code 2.
func Die(msg string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s: %v\n", msg, err)
	} else {
		fmt.Fprintf(os.Stderr, "error: %s\n", msg)
	}
	os.Exit(2)
}
