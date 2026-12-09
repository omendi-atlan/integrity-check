# Threat Model — integrity-check

## Assets

- Monitored log files / directories (integrity of content)
- Baseline store (the source of truth for expected hashes)
- HMAC key (protects the baseline)

## Adversaries

1. **Local unprivileged attacker** who can read/write some files but not the baseline or the HMAC key.
2. **Compromised process** running as the same user as the monitoring tool.
3. **Root / privileged attacker** (out of scope for pure detection; the tool can still raise the bar).

## Threats & Mitigations

| Threat | Impact | Mitigation |
|--------|--------|------------|
| Silent modification of a monitored log | Undetected tampering | SHA-256 baseline + check |
| Tampering with the baseline itself | False "clean" reports | HMAC-SHA256 over baseline; load fails on mismatch |
| Weak / default HMAC key | Baseline forgery | Strong key via `INTEGRITY_CHECK_HMAC_KEY`; document requirement |
| Baseline world-readable | Key material or hashes leaked | File mode 0600 on write |
| TOCTOU during check | Race with attacker | Streaming hash; atomic baseline updates |
| Replacement of the binary | Tool itself compromised | Signed releases (roadmap); reproducible builds |

## Out of Scope (MVP)

- Remote attackers / network-based attacks
- Kernel-level rootkits that intercept read() or hide files
- Protection of the HMAC key at rest beyond environment / file permissions
- Real-time blocking (this is a detection tool)

## Residual Risks

An attacker who obtains both the baseline file **and** the HMAC key can forge a new valid baseline. Protect the key accordingly (secrets manager, restricted environment, etc.).
