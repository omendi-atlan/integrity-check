# Architecture

## Overview

```
┌─────────────┐     ┌──────────────┐     ┌─────────────┐
│ CLI (main)  │────▶│ Scanner      │────▶│ Hash Engine │
└─────────────┘     └──────────────┘     └─────────────┘
       │                    │
       ▼                    ▼
┌─────────────┐     ┌──────────────┐
│ Reporter    │     │ Store        │
└─────────────┘     └──────────────┘
```

## Packages

| Package | Responsibility |
|---------|----------------|
| `cmd/integrity-check` | CLI parsing, command dispatch, exit codes |
| `internal/hash` | Streaming SHA-256 computation |
| `internal/scan` | Directory walk, filtering, entry production |
| `internal/store` | Baseline persistence + HMAC protection |
| `internal/report` | Diff calculation and human/machine output |
| `internal/config` | (Phase 1) configuration file support |

## Data Flow

### init
1. Resolve absolute path
2. Scan → map[relPath]Entry
3. Build Baseline struct
4. Compute HMAC, atomic write with 0600

### check
1. Load + verify baseline
2. Scan current path
3. Diff (unmodified / modified / added / deleted)
4. Print report, set exit code

### update
1. Load + verify baseline
2. Scan path
3. Merge new/updated entries
4. Re-HMAC and atomic write

## Design Decisions

- **JSON baseline**: human-auditable, no extra dependencies, easy to inspect or backup.
- **HMAC rather than full asymmetric signatures** for MVP: simpler key management, still detects tampering.
- **Streaming hash**: constant memory regardless of file size.
- **Relative paths inside baseline**: portable across machines if the tree layout is identical.
- **Atomic rename**: prevents partial writes from leaving a corrupt baseline.
