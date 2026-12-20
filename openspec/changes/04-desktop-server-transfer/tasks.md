# Tasks

## 1. Restore the original S3 backup on a server

- [ ] 1.1 Extend `TestDesktopToServer` to create the encrypted logical copy and subsequent installation archive in MinIO. Stop Desktop, make its profile unavailable and recover on a clean server. Restore the same backup into empty PostgreSQL and compare schema and ordered row checksums. Retain the workspace and installation type assertions. Run `go -C backend test -count=1 -timeout 60m ./cmd/databasus -run '^TestDesktopToServer$'` and `mise run backend:lint`.
