# Design

## Context

See [proposal.md](proposal.md) for the four questions. The report already has a daily schedule and a single opt-out setting (`backend/internal/modules/telemetry/internal/report/schedule_service.go:17`). The identity file holds only the installation ID and date (`backend/internal/modules/telemetry/internal/report/identity.go:16-19`). Requests and console commands can run between reports, and a user can delete a token before the first report.

## Goals / Non-Goals

**Goals:** Persist each observation once, distinguish direct requests from MCP, and keep reporting optional and independent of the operation being observed.

**Non-Goals:** Changing authentication, exposing a telemetry API, introducing another job or recording an event history. See the proposal for exclusions.

## Decisions

### Store one row per instance

Use the `telemetry` module's own repository and a single fixed primary key in the instance database. Map the four non-null booleans, all defaulting to false, explicitly:

| Column | Daily JSON field |
| --- | --- |
| `was_installed_by_ai` | `hasBeenInstalledByAi` |
| `was_api_token_issued` | `hasIssuedApiToken` |
| `was_api_token_used_by_ai` | `hasApiTokenBeenUsedByAi` |
| `was_api_token_used_by_mcp` | `hasApiTokenBeenUsedByMcp` |

Keep the requested `was_*` names only in SQL. Map them explicitly to the `has` fields in the report and use the same prefix in Go.

Record each flag locally when the event occurs, even during warmup or backoff. Use a conditional write that sets just the observed column if still false. Concurrent callers must preserve each other's flags. Avoid rewriting the row on repeat requests. Only the scheduled job assembles and sends a report. It reads the row when due so it sees CLI writes. Include false values in the existing payload (`backend/internal/modules/telemetry/internal/report/service.go:64-109`). A read failure follows the existing collection error path. A recording failure leaves the main operation intact.

Follow `backend/AGENTS.md` and `docs/architecture.md:81-118`: use the public module boundaries, wire subscriptions in `internal/app`, and keep SQL in the owning module. No dependency from `users` back to `telemetry`.

### Separate first installation from upgrade

The SQL migration only creates the table. Server and CLI startup already receive `appliedMigrations` from `database.Migrate` (`backend/internal/app/app.go:82`, `backend/internal/lib/database/migrate.go:53-73`). When reporting is enabled, initialize the row before handling requests or commands. Use only the migrations applied during this startup:

- `20250605090323_init.sql` means a fresh database. Set the installation flag only for a server with `DATABASUS_INSTALLATION_SOURCE=ai` from `lib/config`.
- The new telemetry migration without the initial migration means an upgrade. Ask `users` once whether a personal token exists and initialize the issuance flag from that answer. Keep the query in the token repository (`backend/internal/modules/users/internal/accounts/api_token_repository.go:27-32`).
- Otherwise use the column defaults for a missing row. No migration history query or tracking of changes to the reporting setting is needed.

The server and CLI can initialize the row concurrently after migrations finish. If this startup observed a marked installation or an existing token, use `ON CONFLICT DO UPDATE` to set only the observed flag to true, preserving every other flag. For an insert with only defaults, use `ON CONFLICT DO NOTHING`.

Startup recovery treats populated public tables as user data unless they are known automatic state (`backend/internal/modules/instancebackups/internal/recovery/target_inspector.go:88-115`). Include only `public.telemetry` among the automatic tables. Preserve all checks for accounts, changed settings, files and other tables.

### Record issuance after commit and attribute each request once

- Both issuance paths converge in `backend/internal/modules/users/internal/accounts/api_token_service.go:64-97`. Notify the subscriber after the token and audit event commit. Run telemetry writes outside the issuing transaction so errors cannot abort it. The CLI starts no reporting job.
- Observe successful personal-token sign-in in the user API middleware before the role check (`backend/internal/modules/users/internal/httpapi/access.go:47-94`). Require `X-Databasus-Client: ai` on that request. The shared sign-in helper also authenticates `/mcp`, so recording there would misclassify MCP traffic.
- The MCP adapter constructs a new request with selected headers (`backend/internal/app/mcp_dispatch.go:108-122`). Keep the marker out of that request. Record MCP use on a successful `api_read` or `api_write` tool result, checking the tool error flag as well as execution errors. A successful file handoff counts as a tool call and says nothing about transfer completion. Discovery and catalog tools never reach this observation point.

When reporting is disabled, skip initialization, subscriptions, MCP recording and report reads. For Desktop commands that open the database, reuse `getDesktopTelemetryOptOut` and suppress the console warning (`backend/internal/lib/config/desktop.go:119-121,143-165`). This honors the process and profile setting without importing other variables.

### Supply voluntary markers in both agent guides

Update the Compose and direct HTTP examples in `website/public/SKILL.MD:36-50,102-118` and `backend/api/SKILL.MD:40-54,100-121,179,310`. Follow `website/AGENTS.md` for the standalone English skill. Limit the header instruction to direct Databasus REST calls. Only the boolean comparison results reach telemetry.

## Risks / Trade-offs

- Missing or copied markers can skew adoption estimates → interpret the flags as observed signals. Never use them for access decisions.
- Recording is best effort. If startup stops after the telemetry migration commits, including when a later migration fails, the next run will not list it or repeat the token lookup. Accept the missed observation. Recording errors must leave the main operation intact.

## Migration Plan

Use the normal forward migration (`docs/architecture.md:118`). The report receiver needs to accept the four extra fields.
