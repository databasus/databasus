# Tasks

## 1. Package Desktop

- [x] 1.1 Build the versioned targets with `VITE_APP_VERSION=0.0.2 mise run desktop:build`. Check them with `python scripts/desktop_package_check.py` and package x64 with `mise run desktop:deb`. Verify rejection of a missing entry with `mise run test-group scripts`.
- [x] 1.2 Verify apt installation on both clean systems with PostgreSQL and MinIO using `mise run test-group desktop-e2e-debian-12` with parts 02 and 03.
