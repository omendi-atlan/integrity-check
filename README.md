# integrity-check

![Integrity Check Banner](docs/assets/integrity-check-banner.jpg)

> **Python CLI for detecting log and file tampering with SHA-256 baselines and HMAC-authenticated JSON storage.**

[![CI](https://github.com/omendi-atlan/integrity-check/actions/workflows/ci.yml/badge.svg)](https://github.com/omendi-atlan/integrity-check/actions/workflows/ci.yml)

- **Repository:** https://github.com/omendi-atlan/integrity-check
- **roadmap.sh:** https://roadmap.sh/projects/file-integrity-checker
- **Python:** 3.10+ · Standard library only

## Illustrative Visuals

> **Warning:** The images below are **illustrative only** and do **not** prove that the tool implements append-only logging, chain-of-custody proofs, remote sync, or any of the specific sample counts or file-status indicators printed in them. Treat them as conceptual demonstrations.

### Illustrative Project Visual / Demo

![Integrity Check Demo](docs/assets/integrity-check-demo.jpg)

### Project Demo / Archival Vault

The archival vault image above is **artwork only**. It is illustrative and does not demonstrate that the tool implements append-only logging, chain-of-custody, remote sync, or the specific sample counts and status values printed in the image.

## Features

- Scan one file or a directory tree recursively.
- Stream SHA-256 hashing with bounded memory.
- Detect modified, added, deleted and unchanged files.
- Authenticate baseline JSON with HMAC-SHA256.
- Fail closed when the secret is missing or the baseline is invalid.
- Atomic baseline writes and owner-only `0600` permissions.
- Detect common file changes during hashing; do not follow symlinks.
- Glob exclusions, JSON output and predictable exit codes.

## Quick start

```bash
git clone https://github.com/omendi-atlan/integrity-check.git
cd integrity-check
export INTEGRITY_CHECK_HMAC_KEY="$(python -c 'import secrets; print(secrets.token_hex(32))')"
python integrity_check.py init ./logs
python integrity_check.py check ./logs
python integrity_check.py check ./logs/app.log
python integrity_check.py update ./logs
```

Keep the same secret between commands and persist it securely outside the monitored directory.

## Commands

- `init PATH`: create or re-initialize a baseline.
- `check PATH`: compare a file or directory with the baseline.
- `update PATH`: accept current files in the requested scope.
- `--baseline PATH`: baseline location (default `.integrity-check-baseline.json`).
- `--exclude GLOB`: repeatable glob exclusion.
- `--json`: JSON output for `check`.

Exit codes: `0` clean/success, `1` differences found, `2` invalid arguments, missing key, I/O or baseline error.

## Security

HMAC only protects the baseline while the secret remains independently protected. An attacker controlling both can forge a baseline. See [Security Notes](https://github.com/omendi-atlan/integrity-check/blob/main/docs/security.md) and [Threat Model](https://github.com/omendi-atlan/integrity-check/blob/main/docs/threat-model.md).

## Tests

```bash
python -m unittest discover -s tests -v
```

## License

Apache-2.0. See [LICENSE](https://github.com/omendi-atlan/integrity-check/blob/main/LICENSE).
