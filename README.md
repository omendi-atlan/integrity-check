<div align="center">
  <a href="docs/assets/integrity-check-banner.jpg">
    <img src="docs/assets/integrity-check-banner.jpg" alt="integrity-check — SHA-256 baselines with an HMAC-signed store" width="100%">
  </a>
</div>

<div align="center">

# integrity-check

**Know when a file changes. Prove the baseline wasn't touched.**

[![CI](https://github.com/omendi-atlan/integrity-check/actions/workflows/ci.yml/badge.svg?style=for-the-badge)](https://github.com/omendi-atlan/integrity-check/actions/workflows/ci.yml)
[![Python 3.10+](https://img.shields.io/badge/python-3.10%2B-00e5ff?style=for-the-badge&logo=python&logoColor=0b0220)](https://www.python.org/)
[![Zero dependencies](https://img.shields.io/badge/deps-0-ff4fd8?style=for-the-badge)](#what-its-good-at)
[![Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-9d6bff?style=for-the-badge)](LICENSE)

**Repository:** https://github.com/omendi-atlan/integrity-check  
**Project brief:** https://roadmap.sh/projects/file-integrity-checker

</div>

## ✦ What it does

`integrity-check` records SHA-256 hashes for a file or directory tree, signs that
record with HMAC-SHA256, and compares the filesystem against it later. One command
reports what was **modified**, **added**, or **deleted**.

```text
init   ──▶  SHA-256 scan  ──▶  HMAC-sign  ──▶  baseline (0600)
check  ──▶  verify HMAC   ──▶  rescan     ──▶  modified / added / deleted
```

## ✦ The baseline vault

<div align="center">
  <a href="docs/assets/integrity-check-vault.jpg">
    <img src="docs/assets/integrity-check-vault.jpg" alt="Baseline vault: SHA-256 file hashes signed with HMAC-SHA256 and stored with mode 0600" width="100%">
  </a>
</div>

`init` records each file as a SHA-256 entry, signs the JSON payload with
HMAC-SHA256, and writes it atomically with owner-only `0600` permissions. `check`
authenticates the signature before comparing any file.

## ✦ What it's good at

- **Content-accurate detection** — compares hashes, so timestamp-only changes don't count.
- **Tamper-evident baselines** — an edited or forged baseline fails closed with exit code `2`.
- **Big trees, small footprint** — streams 1 MiB chunks, ships as one Python file, needs no packages.
- **Safe I/O** — atomic baseline writes, owner-only `0600` permissions, no symlink following, and files that change mid-hash are rejected.
- **Script-friendly** — `--json` output and predictable exit codes for cron, CI, and shell pipelines.

## ✦ What it's for

- Catching silent edits to logs, configs, or deployment artifacts.
- Confirming a restore, migration, or deploy left files exactly as expected.
- Adding a lightweight tripwire to scheduled jobs and existing scripts.

> It detects tampering; it does not prevent it. Access control and a separately stored key are still on you.

## ✦ Quick start

```bash
git clone https://github.com/omendi-atlan/integrity-check.git
cd integrity-check

# Generate a key and keep it outside the monitored tree
export INTEGRITY_CHECK_HMAC_KEY="$(python -c 'import secrets; print(secrets.token_hex(32))')"

python integrity_check.py init ./logs
python integrity_check.py check ./logs
python integrity_check.py check ./logs/app.log
python integrity_check.py update ./logs
```

Use the same key for every command and store it in a secrets manager — not next to
the baseline.

## ✦ Commands

| Command | Action |
|---|---|
| `init PATH` | Create or replace the baseline for a file or directory |
| `check PATH` | Compare a path against the baseline |
| `update PATH` | Accept the current state of a path |

`--baseline PATH` sets the store location (default `.integrity-check-baseline.json`),
`--exclude GLOB` skips paths (repeatable), and `--json` gives `check` machine-readable
output.

**Exit codes:** `0` clean or success · `1` differences found · `2` bad arguments, key, I/O, or baseline.

## ✦ Security

The HMAC key is the trust anchor. It must be at least 32 bytes and kept separate from
the baseline; anyone holding both the key and the baseline can forge a valid one.
Read the [security notes](docs/security.md) and [threat model](docs/threat-model.md).

## ✦ Docs & tests

[Architecture](docs/architecture.md) · [Security notes](docs/security.md) · [Threat model](docs/threat-model.md) · [roadmap.sh project](https://roadmap.sh/projects/file-integrity-checker)

```bash
python -m unittest discover -s tests -v   # or: make test
```

<div align="center"><sub>Apache-2.0 · Python standard library only · public repository · ✦ ·</sub></div>
