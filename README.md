# integrity-check

**Cryptographic Log & File Integrity Monitoring CLI**

A focused, auditable, production-grade open-source CLI tool that establishes trusted SHA-256 baselines of log files or directories and detects unauthorized modifications. Designed as a lightweight, scriptable alternative or complement to heavier FIM platforms (AIDE, OSSEC/Wazuh).

## Features (MVP)

- `init <path>` — create and store a SHA-256 baseline
- `check <path>` — recompute hashes and report Unmodified / Modified
- `update <path>` — re-hash and replace stored entries
- Streaming SHA-256 (safe for large log files)
- Recursive directory support with exclude globs
- Detection of content changes, added files, and deleted files
- HMAC-protected baseline store (tamper-evident)
- Restricted file permissions on the baseline
- Exit codes suitable for scripting and monitoring
- Single static binary (Go)

## Installation

```bash
# From source
git clone https://github.com/omendi-atlan/integrity-check.git
cd integrity-check
make build
sudo make install   # optional

# Or simply
go install github.com/omendi-atlan/integrity-check/cmd/integrity-check@latest
```

## Quick Start

```bash
# Create baseline for a directory
./integrity-check init /var/log

# Check a single file
./integrity-check check /var/log/syslog

# Check whole tree
./integrity-check check /var/log

# After intentional change, update the baseline
./integrity-check update /var/log/syslog

# Machine-parseable output
./integrity-check check -json /var/log
```

### Example Output

Clean state:
```
Status: Unmodified
Path:   /var/log
Files:  42 checked, all match baseline
```

Tampering detected:
```
Status: Modified (Hash mismatch)
Path:   /var/log

Modified (1):
  - syslog

Summary: 41 unmodified, 1 modified, 0 added, 0 deleted
```

## CLI Reference

```
integrity-check <command> [options] <path>

Commands:
  init   <path>   Create a new baseline
  check  <path>   Compare against baseline
  update <path>   Update baseline entries for path
  version         Print version

Options:
  -baseline <file>   Baseline store path (default: .integrity-check-baseline.json)
  -exclude  <glob>   Exclude pattern (repeatable)
  -json              Machine-parseable output (check only)
```

### Exit Codes

| Code | Meaning                          |
|------|----------------------------------|
| 0    | Success / Unmodified             |
| 1    | Changes detected                 |
| 2    | Error (I/O, bad args, HMAC fail) |

## Security

- Baseline file is protected by HMAC-SHA256. Any modification to the baseline content invalidates the HMAC and is reported on load.
- Baseline file is written with mode `0600`.
- Set a strong secret via environment variable:

  ```bash
  export INTEGRITY_CHECK_HMAC_KEY="$(openssl rand -hex 32)"
  ```

- The tool never requires elevated privileges beyond the ability to read the monitored files and write the baseline.
- No network features in the core binary.

See [docs/threat-model.md](docs/threat-model.md) and [docs/security.md](docs/security.md) for the full threat model and hardening notes.

## Baseline Location

By default the baseline is stored as `.integrity-check-baseline.json` in the current working directory. Use `-baseline /path/to/store.json` to place it elsewhere (recommended: a protected directory such as `/var/lib/integrity-check/`).

## Building & Testing

```bash
make build
make test
```

## License

Apache-2.0 (see LICENSE)

## Roadmap

- Phase 1: richer exclude/include, parallel hashing, config file
- Phase 2: continuous watcher (inotify/polling) + basic alerting
- Phase 3: signed releases, JSON reports, systemd units
- Phase 4: optional SIEM/Wazuh integrations
