# Proposal

## Why

People can already manage Databasus from a browser or call its HTTP API from a shell. A chat assistant that can connect to a remote Model Context Protocol (MCP) server may have neither a shell nor a way to make arbitrary HTTP requests. Today it cannot answer “Which databases missed a backup, and when did we last restore one?” using the user's own installation.

## What Changes

- Offer a second user interface at the instance's `/mcp` address over Streamable HTTP. A user connects a client that can reach the instance and send a personal Bearer token. The client receives the complete installed `/SKILL.MD` as MCP instructions.
- Expose four tools. `search_api` finds operations in the installed user API. `describe_operation` returns one OpenAPI operation with each required component included once. `api_read` runs GET operations and `api_write` runs POST, PUT and DELETE operations by operation ID. The user API validates request bodies and supplies field errors.
- Intentionally give the user all their current permissions through MCP. The API still checks access, confirmations and second factors and records the same audit events. A connected client can issue another non-expiring token. Revoking the original leaves that second token valid. Users should connect only clients they trust with that authority.
- Keep file operations discoverable. Return a download link or upload instructions for the existing HTTP endpoint. This lets users transfer even a large backup directly and keeps file contents out of chat.

## Capabilities

### New Capabilities

- `remote-mcp`: Connect a chat client to the installed user API, discover and invoke operations with the user's permissions, and transfer files over HTTP.

### Modified Capabilities

## Impact

Change baseline: 9d03ba2f5f38104d7b83b0954a15abd4455c533c

Owned paths:

- backend/go.mod
- backend/AGENTS.md
- .agents/skills/api-design/SKILL.md
- docs/architecture.md
- backend/api/SKILL.MD
- website/public/SKILL.MD
- backend/go.sum
- backend/internal/app/server.go
- backend/internal/app/mcp.go
- backend/internal/app/mcp_catalog.go
- backend/internal/app/errors.go
- backend/internal/app/mcp_dispatch.go
- backend/internal/lib/httpserver/request_id.go
- backend/internal/app/mcp_test.go
- backend/internal/app/apptest/mcp.go
- backend/internal/modules/backups/backup_list_paging_test.go
- backend/internal/modules/backups/download_test.go
- backend/internal/modules/backups/physicalapitests/catalog/start_linux_test.go
- backend/internal/modules/instancebackups/master_key_test.go
- backend/internal/modules/workspaces/workspace_test.go
- backend/internal/modules/users/module.go
- backend/internal/modules/users/internal/module/module.go
- backend/internal/modules/users/internal/httpapi/access.go

The backend adds the official MCP Go SDK and uses the existing HTTP router and user authentication. MCP loads its catalog once from the installed user contract, independently of the HTTP contract guard. `/mcp` sits outside `/api/`. Both API contracts, existing routes and personal token rules stay unchanged.

Update `docs/architecture.md` and the routing guidance to distinguish the MCP transport from the generated operations it calls. Explain connection and file transfer in `backend/api/SKILL.MD` and link to the installed instructions from `website/public/SKILL.MD`. Follow `backend/AGENTS.md` and `website/AGENTS.md`.

Estimate: 430 handwritten lines for the transport, catalog and dispatch, 320 for integration coverage and 50 for dependency declarations and guidance.

Size rationale: Reuse the SDK, existing API handlers and test application. A separate catalog release could describe operations without letting the user run them. Splitting execution from authentication or file handling would leave a path that could run an operation with the wrong identity or consume a single-use token before download. Keep these checks with the four tools in one release.

Out of scope: a separate permission system, OAuth, a hosted relay, new REST operations, verification-agent access, a new UI for connection settings, and file storage or streaming inside MCP.
