# Architecture

The application is a Python CLI with no runtime third-party dependencies.

| Component | Responsibility |
|---|---|
| `integrity_check.py` | CLI, scanning, SHA-256 hashing, HMAC store, comparison and reports |
| `tests/test_python.py` | Hashing, diff, HMAC, permissions and CLI integration tests |

- **init:** validate secret → scan → create versioned baseline → HMAC → atomic write.
- **check:** authenticate baseline → scan requested scope → compare exact relative paths → report.
- **update:** authenticate baseline → rescan scope → replace entries and prune deleted scoped files → sign and atomically write.

SHA-256 is streamed in bounded chunks. File identity and metadata are checked before and after reading. Symbolic links are not followed. Baseline writes use a synced temporary file and atomic replacement.
