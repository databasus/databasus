# Proposal

## Why

A script or AI agent setting up Databasus needs the exact JSON accepted by the installed version. The server already embeds the OpenAPI document that defines those requests, but an operator cannot fetch it over HTTP or read it as a file in the Docker image. Looking up another release risks sending the wrong request.

Some descriptions also leave out information a user sees in the interface. For example, clearing the storage list preserves backups. Assigning a different storage afterwards can delete the only copy. A caller needs to know that before saving.

## What Changes

- Render the installed contract at public `GET /api/docs` with locally bundled Scalar. Visitors can search operations, inspect models, copy curl examples and send requests. Publish the YAML at `/api/docs/openapi.yaml` and as `/app/openapi.yaml` in Docker. Anyone who can reach the server can see the available operations. The document contains no instance data or credentials. Existing operations keep their access checks and `/api/v1` paths.
- Review every operation, schema and `Problem` code. Edit only missing, unclear or outdated guidance. Use the interface's hints and warnings to explain what to send, how to read the response and what a change can delete. Add examples only for values whose format is unclear from the schema.
- Keep the old Swagger UI and its generated JSON unavailable.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `api-contract`: Describe how callers can construct and interpret requests from the user contract and obtain the same document inside Docker.
- `api-http-server`: Publish the reference and YAML without credentials while keeping the legacy Swagger paths closed.

## Impact

Change baseline: 18b209cf90e25b55b897f7615c6f0849652c7892

Owned paths:
- backend/go.mod
- backend/go.sum
- backend/internal/app/api_docs.go
- e2e/browser/scenarios/test_url_navigation.py
- Dockerfile
- backend/e2e/upgrade/installation_linux_test.go
- .agents/skills/api-design/SKILL.md
- backend/AGENTS.md
- backend/internal/app/server.go
- backend/internal/app/server_test.go
- backend/internal/modules/users/module.go
- backend/internal/modules/users/internal/httpapi/access.go
- docs/architecture.md
- backend/api/openapi.yaml
- backend/internal/app/systemhttpapi/api.gen.go
- backend/internal/lib/apiclient/client.gen.go
- backend/internal/modules/backups/internal/httpapi/api.gen.go
- backend/internal/modules/databases/internal/httpapi/api.gen.go
- backend/internal/modules/healthcheck/internal/httpapi/api.gen.go
- backend/internal/modules/instancebackups/internal/httpapi/api.gen.go
- backend/internal/modules/notifiers/internal/httpapi/api.gen.go
- backend/internal/modules/storages/internal/httpapi/api.gen.go
- backend/internal/modules/users/internal/httpapi/api.gen.go
- backend/internal/modules/verification/internal/httpapi/api.gen.go
- backend/internal/modules/workspaces/internal/httpapi/api.gen.go
- frontend/src/shared/api/schema.gen.ts

Both capabilities deliver the same versioned document. The YAML response and the image file must match the contract used to build the server. The server embeds the standalone Scalar script through the assets package of `github.com/natalie-o-perret/go-libs/api-docs` v0.2.0. No versioned operation or permission changes.

The root `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md` apply. Work covers `backend/api/openapi.yaml`, regenerated Go and TypeScript files, server routing, `Dockerfile`, and router, browser and image checks. Document the three fixed resources in `docs/architecture.md`, `backend/AGENTS.md` and `.agents/skills/api-design/SKILL.md`. Estimated handwritten additions: 160 lines (75 routing and credential checks, 65 tests, 2 packaging, 18 guidance), excluding the user contract, generated output and OpenSpec artifacts.

Out of scope: changing how the contract is generated, the verification-agent contract, the planned user-facing `SKILL.md` for AI agents, website publication, MCP, review-gate changes and new backup or monitoring behavior.
