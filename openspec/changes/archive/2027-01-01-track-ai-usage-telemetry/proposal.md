# Proposal

## Why

Databasus offers agents two ways to manage backups: direct REST requests and tools served over the Model Context Protocol (MCP). Both use personal API tokens. The daily anonymous report shows how Databasus runs, but it cannot tell the product team how many installations followed the AI setup guide, issued a token or used either channel.

## What Changes

Add four yes/no answers to each reporting instance's daily report. Each answer stays true once observed:

- Did the first server installation carry the AI marker from the Docker Compose example?
- Was a personal API token issued? The upgrade that adds these flags also checks for existing tokens once, if reporting is enabled.
- Did a direct REST request identify itself as AI and authenticate with a personal token?
- Did an MCP client successfully call `api_read` or `api_write`?

Both agent guides will supply the installation marker and tell agents how to mark direct requests. Anyone can copy or omit the markers, so the results measure observed signals. For example, a script can use a token without setting either usage flag. Earlier AI and MCP activity cannot be inferred on upgrade.

Enabled installations record flags locally as events happen, including during the first minute. The existing reporting schedule stays in place. Disabled telemetry collects and sends nothing. Recording a flag must never change the outcome of an operation.

## Capabilities

### New Capabilities

### Modified Capabilities

- `anonymous-telemetry`: Define the four flags, their sources in the agent guides and application, upgrade behavior and privacy limits.
- `host-console-commands`: Honor the Desktop profile's telemetry opt-out for local flag recording while keeping other profile environment settings isolated from commands.

## Impact

Change baseline: 5f525eb4066bbaf901e0919a4112a5ddf1cfc5eb

Owned paths:
- backend/api/SKILL.MD
- backend/internal/app/app.go
- backend/internal/app/app_test.go
- backend/internal/app/apptest/telemetry_test.go
- backend/internal/app/console_test.go
- backend/internal/app/mcp.go
- backend/internal/app/mcp_dispatch.go
- backend/internal/app/server_test.go
- backend/internal/lib/config/config.go
- backend/internal/lib/config/desktop.go
- backend/internal/lib/config/desktop_test.go
- backend/internal/modules/instancebackups/internal/recovery/startup_test.go
- backend/internal/modules/instancebackups/internal/recovery/target_inspector.go
- backend/internal/modules/telemetry/internal/report/errors.go
- backend/internal/modules/telemetry/internal/report/payload.go
- backend/internal/modules/telemetry/internal/report/service.go
- backend/internal/modules/telemetry/internal/report/usage_repository.go
- backend/internal/modules/telemetry/module.go
- backend/internal/modules/users/internal/accounts/api_token_repository.go
- backend/internal/modules/users/internal/accounts/api_token_service.go
- backend/internal/modules/users/internal/accounts/service.go
- backend/internal/modules/users/internal/httpapi/access.go
- backend/internal/modules/users/internal/module/module.go
- backend/internal/modules/users/module.go
- backend/migrations/20270101114022_telemetry.sql
- website/public/SKILL.MD

One migration and the backend startup, personal token, MCP and reporting paths must agree on the same four facts. The website and installed agent guides supply the two voluntary markers. Existing API clients need no changes. The telemetry receiver must accept four additional booleans. No new dependencies.

Estimated handwritten additions: 230 lines (145 backend and migration, 70 integration checks, 15 guide updates). Follow `backend/AGENTS.md` and `website/AGENTS.md`.

Size rationale: The implementation reuses the migration fixture, reporting clock and receiver. One token scenario covers rejected and successful MCP calls, REST and deletion. The startup cases reuse the same assertions after reopening each database. Removing those checks would leave false positives on failed calls and loss of flags on restart undetected. The repository distinguishes a missing row from a query error so the service can retry collection without sending false values.

Out of scope: Privacy Policy and public telemetry descriptions, Desktop installation attribution, the install script, client identification, a separate general token-use flag, counters, timestamps, dashboards and historical reconstruction beyond existing personal tokens.
