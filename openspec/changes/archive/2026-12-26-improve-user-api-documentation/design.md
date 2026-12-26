# Design

## Context

See `proposal.md` for the caller's goal. `backend/api/api.go:7-11` embeds the user and verification-agent documents separately. `mise.toml:35-37` generates Go and TypeScript from the contracts. `backend/api/openapi.yaml:17-21` puts user operations under `/api/v1`. The guarded route groups in `backend/internal/app/routes.go:53-59,95-96` use that same base.

The root `AGENTS.md`, `backend/AGENTS.md:21-29,55-61,153` and `docs/architecture.md:138-147` govern generation, module ownership, routing and access. `frontend/AGENTS.md` applies to the generated types. The interface supplies vocabulary only.

## Goals / Non-Goals

**Goals:** Give both a remote caller and a local Docker operator the document used to build the running server. Make it practical to construct a JSON body and interpret the response directly from that document.

**Non-Goals:** No new client generator, filesystem service or change to versioned operations. Keep the existing contract checks and the separate agent protocol.

## Decisions

### Write for the next request

Review the whole contract by tag. Leave clear descriptions alone. Add field guidance only when it changes how a caller builds a request or reads a result. Fields such as `id`, `name` and `createdAt` need no gloss when their meaning is obvious. Reserve synthetic examples for unclear value formats.

Compare hints and warnings with the JSON the frontend sends and the server accepts. Read existing API test cases as examples of requests and outcomes. Focus on the decisions a caller faces:

- Translate UI actions to HTTP semantics. “Leave blank to keep” (`frontend/src/shared/i18n/locales/en.ts:2971-2972`) can mean omitting a JSON field. For S3, say when a caller must resupply both keys (`backend/api/openapi.yaml:6646-6665`, `backend/internal/modules/storages/resource_address_test.go:402-429`). Preserve provider-specific exceptions.
- Explain the risk before saving. `backend/api/openapi.yaml:2950-2969,8547-8554` misses the empty-list case. Clearing retains copies; the next nonempty assignment can remove them. Explain how to check which backups removal would affect before saving and how to tell whether copying has finished. Cover logical and physical history (`backend/internal/modules/backups/internal/configsave/logical_save_service.go:74-105`, `physical_save_service.go:20-31` in the same directory).
- Fix `startVerification` at `backend/api/openapi.yaml:3894-3915` against its input at `:5167-5179` and the validation at `backend/internal/modules/verification/internal/verifications/service.go:85-127`. Explain queued work, the follow-up read and terminal results. Distinguish a completed backup from a successful verification. For WAL metrics use the distinction between unarchived changes and replication slot lag in `frontend/src/shared/i18n/locales/en.ts:2376-2381`.
- Explain common `Problem` fields once. Describe actionable operation-specific codes where callers encounter them. Check the status mapping in `backend/internal/lib/apierror/code.go:75-201` and actual callers before attributing a code to an operation. Avoid a second list of the enum and preserve the existing token access and confirmation guidance.

Regenerate with `mise run generate-api`. Compare parsed documents before and after the edit, ignoring only documentation annotations (`summary`, `description` and illustrative `example` values). This catches changes to validation, security or response definitions that regenerating clients alone would accept.

### Render the user contract locally

Register three GET resources with the application middleware. `/api/docs` serves the Scalar page. `/api/docs/scalar.js` serves the embedded standalone bundle. `/api/docs/openapi.yaml` returns the embedded user bytes with `application/yaml`. No URL input chooses a file. The contract retains its `/api/v1` server URL. Adding `/docs` to its paths would generate the wrong address, `/api/v1/docs`.

The page provides search, schemas, curl examples and a request form. Load resources and send requests only to this instance. Disable hosted fonts, telemetry, agent and MCP integration and credential persistence. The Go asset dependency keeps the page available even when the frontend runs on a separate development port.

Document these resources beside the HTTP operation rule in `backend/AGENTS.md` and under Contract first, Paths and methods, Errors and Access in `.agents/skills/api-design/SKILL.md`. Link to `docs/architecture.md` under HTTP API. Only these resources have no contract entry, generated handler, default response declaration or `x-access` mark. All three are public and return a standard `Problem` for mixed credentials.

Keep all other API routes in their existing guarded groups. Leave the missing-operation guard, contract lint and unknown-path fallback (`backend/internal/lib/httpserver/unknown_path.go:15-25`) intact.

Share the mixed credential check through the users module's public boundary. Keep parsing and error construction in users. A single credential on these resources never causes session renewal or a user lookup. Preserve the order of checks on versioned operations and their default signed-in mark.

### Package the same source

The backend stage already holds the source (`Dockerfile:25-35`). Copy just its `api/openapi.yaml` to `/app/openapi.yaml` beside the executable in the runtime stage (`Dockerfile:169-178`). Use ordinary read permissions. HTTP always serves the embedded bytes, so it also works outside Docker and cannot publish a substituted file.

## Risks / Trade-offs

- **Public disclosure:** Anyone can inspect operation names and examples. Serve only the build's user document, review illustrative values for secrets, and compare the entire response and image file with the embedded user contract.
- **Prose can drift:** Review the edited text separately from generated comments. Passing a behavior test cannot establish that the text explains the behavior accurately.
