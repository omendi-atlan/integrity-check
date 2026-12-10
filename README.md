<div align="center">
  <a href="docs/assets/integrity-check-banner.jpg">
    <img src="docs/assets/integrity-check-banner.jpg" alt="Integrity Check — Y2K industrial security banner" width="100%">
  </a>

# integrity-check

**Know when a file changes. Verify the baseline.**

[![CI](https://github.com/omendi-atlan/integrity-check/actions/workflows/ci.yml/badge.svg)](https://github.com/omendi-atlan/integrity-check/actions/workflows/ci.yml)
[![Python 3.10+](https://img.shields.io/badge/Python-3.10%2B-00e5ff?logo=python&logoColor=white)](https://www.python.org/)
[![Zero dependencies](https://img.shields.io/badge/Dependencies-0-ff4fd8)](#what-it's-good-at)
[![Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-9d6bff)](LICENSE)

[Repository](https://github.com/omendi-atlan/integrity-check) · [Project brief](https://roadmap.sh/projects/file-integrity-checker)

</div>

## What it does

A Python CLI that fingerprints files with **SHA-256**, protects the stored baseline with **HMAC-SHA256**, and checks later scans for changes.

It reports files that are **modified, added, deleted or unchanged**. It accepts a single file or a directory tree.

## How it works

```text
INIT  → Scan files → SHA-256 hashes → HMAC-authenticated baseline
CHECK → Verify baseline → Re-scan → Report file differences
UPDATE → Re-scan selected scope → Replace its baseline entries
```

## What it's good at

- **Tamper detection:** identifies content changes, additions and deletions.
- **Baseline protection:** detects unauthenticated edits to the stored JSON baseline.
- **Lightweight scanning:** streams file content in 1 MiB chunks; no third-party dependencies.
- **Safer file handling:** atomic baseline writes, owner-only `0600` permissions and no symlink following.
- **Automation:** JSON output and consistent exit codes for scripts and scheduled checks.

## What it's for

Use it as a lightweight integrity check for:

- Log files and security records.
- Configuration files and deployment artifacts.
- Files after backups, restores or migrations.
- Scheduled checks in scripts or CI workflows.

> **Security note:** This tool detects changes; it does not prevent them. Keep the HMAC key separate from the baseline. Anyone with both can create a valid replacement baseline.

## Visual overview

<div align="center">
  <a href="docs/assets/integrity-check-vault.jpg">
    <img src="docs/assets/integrity-check-vault.jpg" alt="Integrity-check baseline and hash verification visual" width="88%">
  </a>
</div>

The visuals are conceptual project artwork. The commands and implementation below describe the actual tool.

## Quick start

```bash
git clone https://github.com/omendi-atlan/integrity-check.git
cd integrity-check

# Generate a key; keep it outside the monitored directory
export INTEGRITY_CHECK_HMAC_KEY="$(python -c 'import secrets; print(secrets.token_hex(32))')"

python integrity_check.py init ./logs
python integrity_check.py check ./logs
python integrity_check.py check ./logs/app.log
python integrity_check.py update ./logs
```

Use the same key for every command. The key must contain at least 32 bytes.

## Commands

| Command | Purpose |
|---|---|
| `init PATH` | Create or re-initialize a baseline |
| `check PATH` | Compare a file or directory with its baseline |
| `update PATH` | Accept the current state for the selected scope |

Options: `--baseline PATH` selects the baseline file, `--exclude GLOB` excludes matching paths, and `--json` emits machine-readable check results.

**Exit codes:** `0` clean/success · `1` differences found · `2` input, key, I/O or baseline error.

## Verify locally

```bash
python -m compileall -q integrity_check.py tests
python -m unittest discover -s tests -v
```

[Architecture](docs/architecture.md) · [Security notes](docs/security.md) · [Threat model](docs/threat-model.md) · [roadmap.sh project](https://roadmap.sh/projects/file-integrity-checker)

<div align="center"><sub>Python standard library · Apache-2.0 · Y2K / industrial-retro visual identity</sub></div>
