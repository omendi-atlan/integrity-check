# Security Notes

## Baseline Protection

The baseline JSON is protected by an HMAC-SHA256. The HMAC is computed over the canonical JSON representation with the `hmac` field cleared, then stored inside the file. On every `Load` the HMAC is recomputed and compared in constant time (`hmac.Equal`).

If verification fails the tool aborts with exit code 2 and a clear error message. It never proceeds with a potentially forged baseline.

## Key Management

- Default key is intentionally weak and only suitable for demos / local testing.
- Production deployments **must** set:

  ```bash
  export INTEGRITY_CHECK_HMAC_KEY="<high-entropy-secret>"
  ```

- Prefer sourcing the key from a secrets manager or a root-owned file with mode 0400 rather than a long-lived environment variable in a process table.

## File Permissions

- Baseline is always written with mode `0600`.
- The tool does not change ownership; run it under the least-privileged account that still has read access to the monitored paths.

## Recommended Deployment Pattern

```bash
# One-time setup
sudo mkdir -p /var/lib/integrity-check
sudo chown monitoring:monitoring /var/lib/integrity-check
sudo chmod 700 /var/lib/integrity-check

export INTEGRITY_CHECK_HMAC_KEY="$(cat /etc/integrity-check/hmac.key)"

integrity-check init -baseline /var/lib/integrity-check/baseline.json /var/log
```

## Continuous Monitoring (future)

A systemd timer or cron job that runs `integrity-check check` and alerts on non-zero exit is sufficient for many environments. Phase 2 will add an optional inotify-based watcher.

## Reporting Issues

Security issues should be reported privately. Do not open public GitHub issues for vulnerabilities until coordinated disclosure is complete.
