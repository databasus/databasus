# Tasks

## 1. Make the user contract usable from a shell

- [x] 1.1 Start with verification and healthcheck. Fill missing operation descriptions and clarify verification targets, queued work and results. Compare the wording with existing request and response scenarios. Regenerate with `mise run generate-api` and check the contract with `go -C backend test -count=1 -run '^TestResponseContract$' ./internal/lib/contracttest`.
- [x] 1.2 Review the remaining tags, schemas and `Problem` codes against UI hints, submitted JSON, handlers and existing test cases. Fix only gaps or misleading text, especially around secrets, S3 probes, storage changes, retention, copy progress and WAL. Add examples only for unclear formats. Compare the parsed contract with the baseline as described in `design.md`, run `mise run generate-api`, then verify with `mise run backend:lint` and `pnpm --dir frontend typecheck`.

## 2. Publish the installed document

- [x] 2.1 Serve public `GET /api/docs/openapi.yaml` with the shared credential conflict check. Keep versioned routes guarded. Document the fixed resources and their rationale in `docs/architecture.md`, `backend/AGENTS.md` and `.agents/skills/api-design/SKILL.md`. Extend `TestRouter` in both modes to verify anonymous access, YAML media type, exact bytes, no session cookie, `400 invalid_request` for mixed credentials and `404 not_found` for unknown and legacy Swagger paths. Run `go -C backend test -count=1 -run '^Test(Router|RequireContractOperation|PersonalAPITokens)$' ./internal/app ./internal/lib/httpserver ./internal/modules/users`.
- [x] 2.2 Copy the user contract from the backend build into the runtime image as `/app/openapi.yaml`. Document the local path beside the public URL. Extend the current image installation check to read the file and compare it byte for byte with the user contract. Verify with `mise run backend:test-upgrade` and `mise run lint`.
- [x] 2.3 Render the contract at `/api/docs` using the bundled `/api/docs/scalar.js`. Keep resources and interactive requests local. Check the page and script in `TestRouter`. In `TestUrlNavigation`, check the curl example and send an anonymous health request from Scalar.

## Verification

The parsed user contract matched baseline `18b209cf90e25b55b897f7615c6f0849652c7892` after excluding only `summary`, `description` and illustrative `example` values. Validation, security and response definitions stayed unchanged.

`mise run test-change improve-user-api-documentation` completed with 0 failures, including the browser request to `GET /api/v1/system/health` and the Docker upgrade checks.
