# Design

## Context

See [the proposal](proposal.md#why) and [the remote MCP requirements](specs/remote-mcp/spec.md). The server and tests share `App.NewHandler` (`backend/internal/app/server.go:130-164`). The user route group checks the contract, origin and access before calling generated handlers. Verification agents use a different group (`backend/internal/app/routes.go:53-62,95-96`). The release already embeds both contracts and the instance skill (`backend/api/api.go:7-14`).

`docs/architecture.md:41-58,89-94,138-151` assigns application wiring, authorization and HTTP handling to different owners. `backend/AGENTS.md:26-29,37-41,133-141,153` governs placement, dependencies, logging and generated routes. The existing routing rule mentions only fixed documentation outside the generated routes. The MCP protocol needs its own transport path.

## Goals / Non-Goals

**Goals:** Keep the user contract authoritative for every operation and the installed skill authoritative for instructions. Keep request identity, cancellation and credential-bound confirmations intact across the protocol boundary.

**Non-goals:** No second implementation of application operations, no background worker, no persisted MCP sessions and no network call back to the installation.

## Decisions

### One additional transport, one set of application rules

Record this principle in the HTTP API section of `docs/architecture.md`:

> MCP is a second user interface for Databasus. It intentionally inherits all current permissions of the user who owns the personal token. The user API enforces access, validation, confirmations, second factors and audit attribution for both interfaces. MCP adds no permission model or list of prohibited operations. A connected client can exercise sensitive account and administrative actions, including issuing other tokens, whenever the user API permits them.

Clarify the routing rule there and reference it from `backend/AGENTS.md` and `.agents/skills/api-design/SKILL.md`. Distinguish protocol transports from user and verification-agent operations. No REST controller may bypass generated routing. `/mcp` speaks MCP framing and protocol errors, which neither REST contract describes.

```text
Client --> /mcp --> origin and personal token checks --> MCP SDK
                                                         |
                    +------------------------------------+
                    |
                    +--> discovery and descriptions --> embedded skill and user contract
                    +--> file operation --> direct HTTP instructions or relative link
                    +--> other operation --> in-process /api/v1 request
                                                 |
                                                 v
                                    contract guard and access checks
                                                 |
                                                 v
                                      generated handler and service
```

In `internal/app`, mount the exact transport path on the existing listener before the frontend fallback. Pass the application handler and embedded resources to a transport adapter under `internal/app`. Keep authentication in `users` behind its module API. The adapter owns no business rules or mutable per-user state.

Use the [official Go SDK](https://github.com/modelcontextprotocol/go-sdk/releases/tag/v1.9.0) with stateless Streamable HTTP and JSON replies. The SDK handles discovery, version negotiation, tool schemas and protocol errors. Revision `2026-07-28` requires stateless HTTP in this SDK. Set server instructions from the entire embedded skill, including front matter. The SDK can serve clients using the older initialization handshake without a separate implementation.

### Authenticate the transport and preserve the API's checks

Validate a supplied `Origin` against the instance before credentials on every transport method. Reject malformed, ambiguous or foreign origins and cross-site changes. Allow clients omitting browser headers. The existing change guard alone skips reads and can prioritize fetch metadata over `Origin` (`backend/internal/lib/httpserver/cross_origin.go:11-29`). Retain the SDK's host protections.

Reuse credential parsing, mixed-credential rejection and active-token authentication in `users` (`backend/internal/modules/users/internal/httpapi/access.go:28-39,47-76,80-96,104-149`). Check a Bearer credential even for discovery. Do not select the cookie branch, create a device, or attach a user identity to the outer request that could leak into a public operation.

For execution, pass the original Bearer header from the authenticated request to the local user route only. Keep the inner access check, even though this costs a second token lookup on protected calls. It resolves the operation's access mark, sets the credential digest for confirmations and leaves public operations anonymous. The existing audit path records the actor once. A cookie-only action such as signing out the current device still fails for a token (`backend/api/openapi.yaml:685-691`).

### Derive the tools from the installed user contract

At MCP initialization, use `kin-openapi` to parse the embedded user contract once and index operations by `operationId`. The HTTP guard returns a router (`backend/internal/lib/httpserver/contract_guard.go:44-58`). Loading the same bytes independently keeps that interface unchanged and avoids parsing on each tool call. Keep the catalog read-only and exclude the verification-agent document, application handlers and credentials.

| Tool                 | Input                                                | Result                                                                                                         |
| -------------------- | ---------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| `search_api`         | `query` or `tag`                                     | Compact matches by ID, summary, path or tag with method and path.                                              |
| `describe_operation` | `operationId`                                        | One operation, including inherited parameters, access, descriptions, request and response schemas, and errors. |
| `api_read`           | `operationId`, applicable `path` and `query` objects | GET result or download link.                                                                                   |
| `api_write`          | Same arguments plus applicable JSON `body`           | POST, PUT or DELETE result or upload instructions.                                                             |

Return the selected method under its path with inherited parameters and effective access requirements. Preserve local `$ref` links. Copy each required component under its original category and name before following its references. Skip definitions already included, so repeated references and cycles need no special handling. Follow discriminator mappings and include referenced security schemes. Keep write-only field descriptions. Never fetch external references. For example, five responses of `createStorage` point to the same `Problem` response (`backend/api/openapi.yaml:1858-1867`).

Set the tool hints specified in the [catalog requirement](specs/remote-mcp/spec.md#requirement-discover-the-complete-installed-user-api-through-four-tools). Hints help clients request consent; the API still decides access.

### Dispatch a single local request

Derive the method and template from the index. Accept only declared path and query parameters, encode each path value as one segment and reject separators and dot segments. Verify the constructed request resolves to that same operation before dispatch. Encode repeated query values separately, as required for `storageId` (`backend/api/openapi.yaml:2802-2826`). The caller cannot supply a destination, raw request or header overrides.

The SDK checks the tool arguments. Pass the JSON `body` through without validating its fields against the operation schema or applying defaults. Preserve numbers, explicit nulls and omissions. The generated handler and service own decoding and validation. A second validator could reject input before the API can return its usual field errors.

Call the existing router's `ServeHTTP` with a fresh request and response writer, never a reused Gin context. Carry the request cancellation, deadline and client metadata through dispatch. Preserve the actual client address for rate limits (`backend/internal/lib/httpserver/client.go:18-34`). Use identity encoding internally. Forward no cookies or response headers from the nested request. Return the status and JSON body when present, preserving `Problem` codes and field errors with MCP `isError`. Keep empty 202 and 204 results empty. Do not retry writes.

The local call belongs to the outer HTTP request. `AssignRequestID` runs on both passes through the router (`backend/internal/app/server.go:157`). Generating another ID would append a second `request_id` to each nested log record (`backend/internal/lib/httpserver/request_id.go:16-24`, `backend/internal/lib/logging/context.go:11-21`). Keep the server-assigned ID in a private request context value. On local dispatch reuse that ID without adding another log attribute. Every external request still ignores inbound `X-Request-Id` and receives a fresh ID that identifies its access, audit and error records.

### Hand files to the HTTP client before execution

Inspect the selected operation's success schema and media types **before** dispatch. Waiting for the response header could spend the only download token. Even a failed physical transfer can spend one (`backend/api/openapi.yaml:2996-3017`). Include attachments such as the text recovery script (`backend/api/openapi.yaml:3032-3046`). Keep token creation as a normal JSON call.

Construct a relative download link from the API path and encoded parameters, including the download credential where required. Resolve it only against the client's configured instance. Never copy a personal Bearer credential into a link or derive an external host from caller headers. For multipart requests return method, path, authentication and field instructions from the operation without requiring the payload. For example, `createInstanceRecovery` needs the encrypted archive and original key (`backend/api/openapi.yaml:4400-4425`). The user supplies both directly over HTTP.

## Risks / Trade-offs

- **A client can exercise the user's full authority.** Explain trusted-client selection, HTTPS for remote connections and the independent lifetime of issued tokens in the guides. Keep existing consent instructions and API checks.
- **Tool inputs and outputs can carry secrets.** Preserve no-store responses and the existing logging boundary (`backend/internal/lib/httpserver/cache_control.go:5-14`, `access_log.go:16-40`). Keep SDK diagnostics free of headers, arguments, URLs with queries, response contents and raw validation errors that echo input. Check logs with disposable credentials.
- **An assistant may confuse a successful backup with a restore.** Keep the full release instructions and check actual monitoring and recovery questions with a connected client. Record that observation separately from deterministic integration results.

## Migration Plan

Deploy the backend and its embedded resources together. A client needs a route to the instance's `/mcp` and support for the Bearer header. Existing API clients need no changes. Rolling back removes the transport without changing stored tokens or undoing actions a user already performed.
