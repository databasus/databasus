# Design

## Context

See `proposal.md` for the failure and its scope. The current state:

- `backend/internal/app/server.go:136` applies `httpserver.Compress` to every route and passes three hand-written path regexes: the logical backup file, the physical restore set and the verification-agent binary. The archived change `2026-11-03-exclude-downloads-from-gzip` introduced the list.
- `backend/internal/lib/httpserver/compress.go:8` wraps `gin-contrib/gzip` with `WithExcludedPathsRegexs`. The library keeps its own checks of `Accept-Encoding` and connection upgrades.
- `backend/go.mod:13` pins `gin-contrib/gzip` v1.2.10. Its handler sets `Content-Encoding: gzip` before the handler runs (`handler.go:81`). Its writer then passes through, uncompressed, any chunk that starts with `0x1f 0x8b` while that header reads `gzip` (`gzip.go:68-70`). The header is always the library's own, so every such chunk lands raw inside the deflate stream. v1.2.4 and earlier have no such check. The upgrade arrived in commit `3dbeb758`, first released in 3.73.0.
- The generated agent server writes the backup stream with `io.Copy` (`backend/internal/modules/verification/internal/agentapi/api.gen.go:502`). Each write is a separate chunk that the check above inspects.
- The verification agent reads the stream through a plain `http.Client` (`backend/internal/agent/api/api.go:70`). Go's transport adds `Accept-Encoding: gzip` and decodes the response transparently. That decoder reports `flate: corrupt input` from the issue.
- Both contracts are embedded in the binary as `contract.OpenAPI` and `contract.Agent`. `backend/internal/app/routes.go:15` already parses each once per process for the contract guard, and `backend/internal/lib/httpserver/contract_guard.go:70` loads and validates a contract.
- Both contracts declare the server URL `/api/v1` (`backend/api/openapi.yaml:8`, `backend/api/agent.yaml:6`).
- Six operations answer with a binary media type: `application/octet-stream` on five of them and `application/x-tar` on the physical restore set. `GET /physical-recovery-scripts` answers `text/x-shellscript`, and every other operation answers JSON.

The approach follows `backend/AGENTS.md`: wiring stays in `internal/app`, and code with no domain knowledge goes into `internal/lib`. Reading media types from a contract needs no domain knowledge. The "HTTP API" section of `docs/architecture.md` makes the contract the single description of every operation, and this design takes the compression policy from that same description. Bounded streaming memory from "Backup data flow" stays intact, because nothing is buffered.

## Goals / Non-Goals

**Goals:**

- No binary contract operation passes through the gzip writer, so its bytes cannot be corrupted by the library's pass-through check.
- A binary operation added later is excluded without a manual step.

**Non-Goals:**

- Fixing the library's check. The middleware still corrupts a compressed response whose chunk starts with `0x1f 0x8b`, but JSON and text never start with `0x1f`.
- Deciding compression per response at run time.

## Decisions

### Derive the exclusions from the contracts

A new function `GetBinaryOperationPathRegexs(contract []byte) ([]string, error)` in `internal/lib/httpserver` reads a contract and returns an anchored path regex for every operation that has a binary success response. `internal/app` calls it for both contracts, merges the results and passes them to `httpserver.Compress`. The hand-written list in `server.go` is deleted.

The hand-written list has already missed an operation once. When commit `639aa9a8` created it, the contract already held the verification backup stream, and the list left it out. That omission is this defect. A test per operation catches a missing entry only when someone remembers to write a gzip check for that operation, and the same omission prevents that. Deriving the list from the contract removes the step that people forget.

Rejected alternatives:

- **Extend the hand-written list without a comparison test.** It is the smallest fix for today's six operations, and the regression tests pin all six. It leaves the next binary operation exposed to the same omission described above.
- **Extend the hand-written list and add a test that compares it with the contracts.** It fixes the same bug, but it keeps two sources of truth and needs a test that parses the contracts anyway. Deriving the list puts that parsing in one place and removes the list.
- **Pin `gin-contrib/gzip` to v1.2.4.** It also drops the fixes of v1.2.5 through v1.2.10, and the next dependency upgrade would bring the defect back unless the pin is defended. It also leaves binary responses compressed for no benefit.
- **A custom compression predicate that looks up the contract operation per request.** `WithCustomShouldCompressFn` replaces the library's `Accept-Encoding` and upgrade checks, which the archived design already rejected. A per-request route lookup also costs more than a regex list built once.
- **Compress by response content type, for example with `gzhttp` from `klauspost/compress`.** It closes the class of bugs for any response, contract or not. It also replaces a middleware whose behavior the existing tests pin, and it widens the change beyond the defect. The contract already states the media type, so a decision at startup is enough.
- **Send `Accept-Encoding: identity` from the agent only.** Installed agents would keep failing until they update, and browser downloads of a Databasus backup would stay affected.

### Treat every media type other than JSON and text as binary

An operation is binary when any of its `2xx` responses has a media type that is neither JSON nor text. JSON is `application/json` or a type with a `+json` suffix. Text is any `text/*` type. An operation whose success responses carry no content, such as `204`, is not binary.

Rejected alternatives:

- **List the binary types (`application/octet-stream`, `application/x-tar`).** A new binary type, such as `application/zip`, would silently fall back to compression.
- **Exclude only `application/octet-stream`.** That misses the physical restore set, which is `application/x-tar` and excluded today.

### Build anchored regexes from the server URL and the path template

The base path comes from the contract's single server URL. A contract without exactly one server URL fails at startup. Each `{parameter}` in the path template becomes `[^/]+`. Every literal part is quoted with `regexp.QuoteMeta`, and the whole expression is anchored with `^` and `$`. The library matches `URL.Path`, so a query string does not affect the match. For example, `/agent/verifications/{agentId}/{verificationId}/backup-stream` becomes `^/api/v1/agent/verifications/[^/]+/[^/]+/backup-stream$`.

The decision is made per path template, not per method. A JSON method that someday sits beside a binary one on the same path would lose compression too. It would still get correct bytes, and a per-method decision would need the per-request lookup rejected above.

Rejected alternatives:

- **Hardcode `/api/v1` in the wiring.** The contract already states the base path, and the contract router uses it too.
- **Prefix matching.** It would exclude neighboring JSON operations. The existing compression tests pin that neighbors stay compressed.

### Load the exclusions once per process

`internal/app` computes the merged list in a package-level `loadCompressionExcludedPathRegexs` built with `sync.OnceValues`, the same way `routes.go` loads the contract routers, and `newRouter` returns the error. `NewHandler` already returns an error, so a broken contract fails at startup and in every test application. A package-level variable needs a lint suppression with the same reason as the contract routers: the value is immutable, is parsed once per process and holds no application state.

Rejected alternative: parsing per `NewHandler` call. Test applications build many handlers, and the contracts never change at run time.

### Observe the bug through the real operations

- **Verification backup stream:** a new scenario writes a stored backup file that starts with `0x1f 0x8b` and is larger than one copy buffer. It uses the existing `DamageLocalBackup` helper on an unencrypted backup, so the stored bytes equal the streamed bytes. The agent client sends `Accept-Encoding: gzip` explicitly. Go then leaves the body as it arrives instead of decoding it, as the archived design explains. On the unfixed code, the first chunk passes raw and the later chunks are compressed, so the body differs from the file. With the fix, the body matches byte for byte and has no `Content-Encoding`. The scenario puts the signature at the start of the file rather than at a later chunk boundary, because the first chunk triggers the same branch of the library without depending on how the pipeline sizes its reads.
- **Databasus backup and master key downloads:** the existing success scenarios also send `Accept-Encoding: gzip` and assert that `Content-Encoding` is absent and the bytes are unchanged. On the unfixed code both responses arrive gzipped.
- **Derivation:** `TestGetBinaryOperationPathRegexs` reads a small inline contract. A binary operation with path parameters is listed, and JSON, `+json`, text and `204` operations are not. A binary error response does not make an operation binary. A contract with no server URL or with two is rejected. The binary operation uses `application/zip`, a type no real operation uses, so the case pins the rule for an operation added later. `TestCompress` already pins that an excluded path bypasses gzip whatever the query string, and that its neighbors stay compressed.
- **Text contract operation:** a new `TestGetRecoveryScript` scenario in `internal/modules/backups/physicalapitests/restoring` requests the public physical recovery script with `Accept-Encoding: gzip`. It asserts `Content-Encoding: gzip`, `Vary: Accept-Encoding` and a body that decompresses to the script. It pins the boundary between text and binary on a real operation.

Rejected alternative: a test that fails only on a random backup larger than a gigabyte. It is slow, and it fails only probabilistically.

### State the guarantee in the contract descriptions

The descriptions of `streamVerificationBackup`, `downloadInstanceBackup` and `downloadMasterKey` say that the operation streams without HTTP gzip even when the client accepts gzip, as the three already excluded descriptions do. Then `mise run generate-api` regenerates the server, the clients and the frontend types.

Rejected alternative: a custom `x-` extension that marks an operation as uncompressed. The media type already carries that information, and a second marker could disagree with it.

## Risks / Trade-offs

- [A binary operation that would benefit from gzip, such as the agent binary, is sent uncompressed] → Accepted, as in the archived change. Backups are already compressed, and a Databasus backup and the master key are encrypted.
- [A future text or JSON operation whose payload starts with `0x1f 0x8b` would still be corrupted by the library] → JSON and text cannot start with `0x1f`. An operation that returns such bytes would declare a binary type and be excluded.
- [A route outside both contracts that returns binary data, such as a static file, still goes through the middleware] → Static files keep the existing extension exclusions. The contract guard keeps API routes inside the contracts.
- [The derived list hides which paths are excluded] → The middleware tests pin the derivation rule, and the operation tests pin the six real operations through the scenarios in the spec.

## Migration Plan

Deploy with the normal release. No migration, agent update or frontend change is required. Verifications that failed with `flate: corrupt input` pass on their next run. Operators who added a proxy that strips `Accept-Encoding` can remove it. Rolling back restores the earlier behavior.
