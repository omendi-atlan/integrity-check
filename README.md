<div align="center">
  <a href="docs/assets/integrity-check-banner.jpg">
    <img src="docs/assets/integrity-check-banner.jpg" alt="Integrity Check — industrial-retro security banner" width="100%">
  </a>

# integrity-check

**Detect file changes. Verify the baseline.**

[![CI](https://github.com/omendi-atlan/integrity-check/actions/workflows/ci.yml/badge.svg)](https://github.com/omendi-atlan/integrity-check/actions/workflows/ci.yml)
[![Python 3.10+](https://img.shields.io/badge/Python-3.10%2B-00e5ff?logo=python&logoColor=white)](https://www.python.org/)
[![No runtime dependencies](https://img.shields.io/badge/Runtime%20dependencies-0-ff4fd8)](#what-it-does)
[![Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-9d6bff)](LICENSE)

[Repository](https://github.com/omendi-atlan/integrity-check) · [Project brief](https://roadmap.sh/projects/file-integrity-checker)

</div>

## What it does

A Python command-line tool that calculates **SHA-256** fingerprints for a single file or a directory. It stores an authenticated baseline and compares later scans to detect changes.

The baseline is authenticated with **HMAC-SHA256**. Checks report files as **modified, added, deleted or unmodified**.

## What it's good at

- **Change detection:** identifies content changes and files added to or removed from the monitored scope.
- **Baseline integrity:** detects unauthorized edits to the stored baseline through HMAC verification.
- **Safer storage:** writes the baseline atomically and applies owner-only file permissions (0600).
- **Careful scanning:** hashes files in bounded chunks and does not follow symbolic links.
- **Automation:** supports JSON check results and predictable exit codes.
- **Lightweight use:** Python 3.10+ with no third-party runtime dependencies.

## What it's for

Use it to check the integrity of:

- System and application log files.
- Configuration and security records.
- Deployment files and other important artifacts.
- Files after backup, restore or migration operations.

It detects changes; it does not prevent them. Keep INTEGRITY_CHECK_HMAC_KEY separate from the baseline. An attacker who controls both can replace the baseline and its authentication.

## Visual overview

<div align="center">
  <a href="docs/assets/integrity-check-vault.jpg">
    <img src="docs/assets/integrity-check-vault.jpg" alt="Concept artwork showing file hashes and a protected baseline" width="88%">
  </a>
</div>

*Project artwork is illustrative; the commands and implementation below describe the actual tool.*

## Quick start

~~~bash
git clone https://github.com/omendi-atlan/integrity-check.git
cd integrity-check

# Generate a key and keep it outside the monitored directory
export INTEGRITY_CHECK_HMAC_KEY="$(python -c 'import secrets; print(secrets.token_hex(32))')"

python integrity_check.py init ./logs
python integrity_check.py check ./logs
python integrity_check.py check ./logs/app.log
python integrity_check.py update ./logs
~~~

Use the same key for every command. It must contain at least 32 bytes.

## Commands

| Command | Purpose |
|---|---|
| init PATH | Create or re-initialize the baseline |
| check PATH | Compare a file or directory with the baseline |
| update PATH | Accept the current state for the selected scope |

Options: --baseline PATH selects the baseline file; --exclude GLOB excludes matching paths; --json prints machine-readable check results.

**Exit codes:** 0 clean/success · 1 differences found · 2 input, key, I/O or baseline error.

## Run tests

~~~bash
python -m compileall -q integrity_check.py tests
python -m unittest discover -s tests -v
~~~

[Architecture](docs/architecture.md) · [Security notes](docs/security.md) · [Threat model](docs/threat-model.md) · [roadmap.sh project](https://roadmap.sh/projects/file-integrity-checker)

<div align="center"><sub>Python standard library · Apache-2.0 · Industrial-retro / Y2K visual identity</sub></div>