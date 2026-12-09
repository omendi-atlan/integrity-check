# Security Notes

The baseline is JSON authenticated with HMAC-SHA256. The signature covers a canonical serialization without the signature field and is checked with constant-time comparison. Invalid JSON, format or signatures fail with exit code 2.

## Secret management

Set `INTEGRITY_CHECK_HMAC_KEY` to at least 32 bytes. No default key exists.

```bash
python -c 'import secrets; print(secrets.token_hex(32))'
```

Persist the secret in a secrets manager or a file readable only by the service account. Do not commit it, store it beside the baseline, or regenerate it between commands.

## Storage and scanning

- Baselines are written through a temporary file and atomic replacement.
- Files use owner-only `0600` permissions where supported.
- Data is flushed and synced; parent-directory sync is attempted where available.
- SHA-256 is streamed in bounded chunks.
- File identity and metadata are checked before and after hashing.
- Symlinks and non-regular files are not followed.

HMAC cannot protect against an attacker who controls both baseline and secret. For higher assurance, keep the secret externally controlled and export baseline copies to an independently administered location.
