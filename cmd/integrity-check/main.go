package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/omendi-atlan/integrity-check/internal/report"
	"github.com/omendi-atlan/integrity-check/internal/scan"
	"github.com/omendi-atlan/integrity-check/internal/store"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "init":
		runInit(args)
	case "check":
		runCheck(args)
	case "update":
		runUpdate(args)
	case "version", "--version", "-v":
		fmt.Printf("integrity-check %s\n", version)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `integrity-check — Cryptographic Log & File Integrity Monitoring CLI

Usage:
  integrity-check <command> [options] <path>

Commands:
  init   <path>   Create a new baseline for the given file or directory
  check  <path>   Compare current state against the stored baseline
  update <path>   Re-hash and update the baseline entry for the path
  version         Print version information

Options (common):
  -baseline <file>   Path to baseline store (default: .integrity-check-baseline.json)
  -exclude  <glob>   Exclude pattern (may be repeated)
  -json              Machine-parseable output (check only)

Examples:
  ./integrity-check init /var/log
  ./integrity-check check /var/log/syslog
  ./integrity-check update /var/log/syslog
  ./integrity-check check -json /var/log

Exit codes:
  0  Success / Unmodified
  1  Changes detected (Modified / Added / Deleted)
  2  Error (invalid args, I/O, baseline integrity failure)

Environment:
  INTEGRITY_CHECK_HMAC_KEY   Secret used to protect the baseline (recommended)
`)
}

func parseCommonFlags(args []string) (path string, baseline string, excludes []string, jsonOut bool, remaining []string) {
	fs := flag.NewFlagSet("integrity-check", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.StringVar(&baseline, "baseline", store.DefaultBaselineName, "path to baseline file")
	fs.BoolVar(&jsonOut, "json", false, "machine-parseable output")
	// Support multiple -exclude by collecting after parse
	var excludeFlags multiFlag
	fs.Var(&excludeFlags, "exclude", "glob pattern to exclude (repeatable)")

	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	remaining = fs.Args()
	if len(remaining) < 1 {
		fmt.Fprintln(os.Stderr, "error: path argument required")
		printUsage()
		os.Exit(2)
	}
	path = remaining[0]
	excludes = []string(excludeFlags)
	return
}

type multiFlag []string

func (m *multiFlag) String() string { return fmt.Sprint(*m) }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

func runInit(args []string) {
	path, baselinePath, excludes, _, _ := parseCommonFlags(args)

	abs, err := filepath.Abs(path)
	if err != nil {
		report.Die("resolve path", err)
	}

	s := store.New(baselinePath)
	if s.Exists() {
		fmt.Fprintf(os.Stderr, "warning: baseline already exists at %s — it will be overwritten\n", s.Path())
	}

	fmt.Printf("Scanning %s ...\n", abs)
	res, err := scan.Scan(abs, scan.Options{Exclude: excludes})
	if err != nil {
		report.Die("scan", err)
	}

	b := &store.Baseline{
		RootPath: abs,
		Entries:  res.Entries,
	}
	if err := s.Save(b); err != nil {
		report.Die("save baseline", err)
	}

	fmt.Printf("Baseline created: %s\n", s.Path())
	fmt.Printf("Root:   %s\n", abs)
	fmt.Printf("Files:  %d\n", len(res.Entries))
	fmt.Printf("HMAC protected (set %s for a custom key)\n", store.HMACKeyEnv)
}

func runCheck(args []string) {
	path, baselinePath, excludes, jsonOut, _ := parseCommonFlags(args)

	abs, err := filepath.Abs(path)
	if err != nil {
		report.Die("resolve path", err)
	}

	s := store.New(baselinePath)
	if !s.Exists() {
		report.Die("baseline not found", fmt.Errorf("%s (run 'init' first)", s.Path()))
	}

	b, err := s.Load()
	if err != nil {
		report.Die("load baseline", err)
	}

	res, err := scan.Scan(abs, scan.Options{Exclude: excludes})
	if err != nil {
		report.Die("scan", err)
	}

	current := res.Entries
	baselineEntries := b.Entries

	// When the user supplies a single file, narrow both maps to that file
	// so the report only concerns the requested path.
	info, err := os.Stat(abs)
	if err == nil && !info.IsDir() {
		// Prefer a relative path that already exists in the baseline.
		relCandidate := filepath.Base(abs)
		if b.RootPath != "" {
			if r, err := filepath.Rel(b.RootPath, abs); err == nil && !strings.HasPrefix(r, "..") {
				relCandidate = filepath.ToSlash(r)
			}
		}

		// Find the best matching key in the baseline
		matchKey := ""
		for k := range baselineEntries {
			if k == relCandidate || filepath.Base(k) == filepath.Base(abs) {
				matchKey = k
				break
			}
		}
		if matchKey == "" {
			matchKey = relCandidate
		}

		// Rebuild narrow maps using a consistent key
		narrowCurrent := make(map[string]store.Entry)
		for _, v := range current {
			v.Path = matchKey
			narrowCurrent[matchKey] = v
		}
		narrowBaseline := make(map[string]store.Entry)
		if e, ok := baselineEntries[matchKey]; ok {
			narrowBaseline[matchKey] = e
		} else {
			// try basename fallback
			for k, e := range baselineEntries {
				if filepath.Base(k) == filepath.Base(abs) {
					narrowBaseline[matchKey] = e
					break
				}
			}
		}
		current = narrowCurrent
		baselineEntries = narrowBaseline
	}

	d := report.Compare(baselineEntries, current)

	if jsonOut {
		report.PrintJSON(abs, d)
	} else {
		code := report.PrintHuman(abs, d)
		os.Exit(code)
	}
	if len(d.Modified) > 0 || len(d.Added) > 0 || len(d.Deleted) > 0 {
		os.Exit(1)
	}
}

func runUpdate(args []string) {
	path, baselinePath, excludes, _, _ := parseCommonFlags(args)

	abs, err := filepath.Abs(path)
	if err != nil {
		report.Die("resolve path", err)
	}

	s := store.New(baselinePath)
	if !s.Exists() {
		report.Die("baseline not found", fmt.Errorf("%s (run 'init' first)", s.Path()))
	}

	b, err := s.Load()
	if err != nil {
		report.Die("load baseline", err)
	}

	res, err := scan.Scan(abs, scan.Options{Exclude: excludes})
	if err != nil {
		report.Die("scan", err)
	}

	// Merge: update or add the scanned entries; leave others untouched
	now := time.Now().UTC()
	updated := 0
	for rel, entry := range res.Entries {
		entry.LastUpdated = now
		b.Entries[rel] = entry
		updated++
	}

	// If updating a directory that is the original root, also prune deleted files?
	// For MVP we only update/add; deletions stay until a full re-init.
	if err := s.Save(b); err != nil {
		report.Die("save baseline", err)
	}

	fmt.Printf("Baseline updated: %s\n", s.Path())
	fmt.Printf("Path:    %s\n", abs)
	fmt.Printf("Updated: %d entries\n", updated)
}
