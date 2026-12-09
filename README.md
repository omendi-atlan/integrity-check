# integrity-check

**Project URL:** https://github.com/omendi-atlan/integrity-check
**roadmap.sh Project Page:** https://roadmap.sh/projects/file-integrity-checker

**Cryptographic log & file integrity monitoring CLI. SHA-256 baselines with HMAC-protected store.**

<p align="center">
  <img src="docs/assets/banner.jpg" alt="integrity-check banner" width="100%">
</p>

Single static binary. No dependencies. No network calls. Built for logs, configs, and release artifacts.

## What it does

Establishes a trusted SHA-256 baseline of files or directories and detects unauthorized changes.

- `init <path>` — create and store baseline
- `check <path>` — recompute and report Unmodified / Modified / Added / Deleted
- `update <path>` — re-hash and replace entries after intentional change

Baseline store is HMAC-SHA256 protected and written with `0600` permissions.

## What it's good at

- Streaming SHA-256 for large log files
- Recursive directory monitoring with exclude globs
- Detecting content changes, added files, deleted files
- Tamper-evident baseline (HMAC validation on load)
- Script-friendly exit codes: `0` clean, `1` changes, `2` error
- Machine-parseable JSON output for CI/CD and SIEM

## What it is for

A lightweight, auditable alternative to AIDE / OSSEC / Wazuh for teams that want file integrity without a heavy agent.

Use it for `/var/log`, `/etc`, build artifacts, container image layers, and GitOps deploy manifests.

<p align="center">
  <img src="docs/assets/baseline-vault.jpg" alt="HMAC-protected baseline store" width="100%">
</p>

## Quick Start

```bash
go install github.com/omendi-atlan/integrity-check/cmd/integrity-check@latest

export INTEGRITY_CHECK_HMAC_KEY="$(openssl rand -hex 32)"

integrity-check init /var/log
integrity-check check /var/log

integrity-check check -json /var/log
```

From source:

```bash
git clone https://github.com/omendi-atlan/integrity-check.git
cd integrity-check
make build
```

## CLI Reference

```
integrity-check <command> [options] <path>

Commands:
  init     Create a new baseline
  check    Compare against baseline
  update   Update baseline entries
  version  Print version

Options:
  -baseline <file>  Baseline path (default: .integrity-check-baseline.json)
  -exclude <glob>   Exclude pattern (repeatable)
  -json             Machine-parseable output
```

Exit codes: `0` unmodified, `1` changes detected, `2` error (I/O, bad args, HMAC failure).

## Security

- Baseline protected by HMAC-SHA256. Any modification invalidates the store.
- Set a strong key: `export INTEGRITY_CHECK_HMAC_KEY="$(openssl rand -hex 32)"`
- Store baseline in a protected path: `/var/lib/integrity-check/baseline.json`
- No elevated privileges required beyond read access to monitored files.

See [docs/threat-model.md](docs/threat-model.md) and [docs/security.md](docs/security.md) for details.

## Building

```bash
make build
make test
```

License: Apache-2.0
