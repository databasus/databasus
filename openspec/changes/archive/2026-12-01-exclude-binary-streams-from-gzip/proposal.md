# Proposal

## Why

Restore verification fails on large logical backups with `flate: corrupt input before offset N`, even though the same backup downloads and restores fine from the interface (GitHub issue #941). Since 3.73.0 the server runs `gin-contrib/gzip` v1.2.10. Starting with v1.2.5, that library writes any chunk that begins with the gzip signature `0x1f 0x8b` past the compressor, straight into the middle of the deflate stream. It does so because it sees the `Content-Encoding: gzip` header that it set itself. The backup stream the verification agent reads is not excluded from HTTP gzip. One chunk in 65,536 starts with those two bytes, so the larger the backup, the more likely the stream is corrupted. For a given file the failure always happens at the same offset.

The Databasus backup download and the master key download are binary too and are not excluded either. A Databasus backup is large, so its download can break in a browser the same way.

## What Changes

- The server stops applying HTTP gzip to every API operation whose successful response the contract describes as binary, that is, as neither JSON nor text. Today this covers six operations: the verification backup stream, the logical backup file, the physical restore set, the verification-agent binary, the Databasus backup download and the master key download.
- The server takes the list of excluded paths from both API contracts at startup instead of a hand-written list. A future binary operation is excluded without anyone remembering to add it. The hand-written list in the application router is deleted.
- JSON and text responses keep their compression negotiation unchanged.
- The descriptions of the three newly excluded operations in the contracts state that they stream without HTTP gzip, like the three already excluded ones.
- A regression test reproduces the issue: a stored backup file that starts with `0x1f 0x8b`, read through the verification backup stream with gzip accepted, arrives byte for byte.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `api-http-server`: the requirement "Binary downloads bypass HTTP gzip" covers every binary contract operation instead of three named downloads, and "Other responses retain compression negotiation" drops its reference to three excluded operations and states that text responses of contract operations, such as the physical recovery script, stay compressed.

## Impact

- Backend: the application router wiring in `backend/internal/app`, the compression middleware in `backend/internal/lib/httpserver`, and the descriptions in `backend/api/agent.yaml` and `backend/api/openapi.yaml` with the regenerated server, client and frontend types.
- Tests: the verification backup stream, the Databasus backup and master key downloads, and the compression middleware.
- Installed verification agents need no update. Go's HTTP client accepts a response without gzip just as it accepts a gzipped one.
- The change answers to the root `AGENTS.md` and to `backend/AGENTS.md`.

## Out of scope

- The `500` some runs in the issue got from the backup stream. It comes from opening the stored file before streaming starts and is a separate defect.
- Extensions missing from a restore when a backup filters schemas with `includeSchemas`, also reported in the issue.
- Upgrading, downgrading, forking or replacing `gin-contrib/gzip`, and reporting the defect upstream.
- Changing the verification agent's HTTP client, for example sending `Accept-Encoding: identity`.
- Compression applied by a reverse proxy in front of Databasus.
- Changing how JSON, text responses or static assets are compressed.
