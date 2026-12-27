# Proposal

## Why

An operator installing Databasus from a script must supply a password to create an account from the host. Getting the first personal API token then requires an authenticated web request. The binary's help mixes commands with arguments, omits the health check and gives no examples. A deployment agent needs a short, discoverable path from a running container to authenticated API access.

## What Changes

- Allow `docker exec databasus databasus --create-user --email=alex@example.com --role=admin` to generate a password. Keep `--role` required for every account. The first administrator becomes root admin. On a configured instance, the same command with a new address creates an ordinary administrator.
- Keep the existing account confirmation and append the saved name. Show a generated password once after creation. Never echo a supplied password or change an existing password. An explicitly empty `--password=` still fails.
- Add `docker exec databasus databasus --create-api-token --email=alex@example.com`. Each successful call prints just one new personal token named `CLI` to stdout. Anyone who can run the command on that installation can act as any active user, including root admin, without knowing their password. Record issuance from the host console with the target account and no authenticated author. Subsequent requests retain the owner's permissions, confirmations, audit attribution and revocation rules.
- Group the built-in help by task and give examples for every command and Docker. Explain both steps and how to capture the token in the existing account creation section in all seven website languages.
- In the existing Server and installed Desktop checks, issue a token for the administrator already present and verify that the command succeeded and returned a token. Keep the token out of test reports.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `root-admin-account`: generate omitted passwords for new users and document the two commands.
- `host-console-commands`: extend account creation, add token issuance and make help usable without configuration.
- `personal-api-tokens`: allow local issuance for an active account with the same lifecycle as a token from the profile.
- `log-export`: reserve stdout for the issued token during this command while retaining all log destinations.
- `ci-pipeline`: include token issuance in the existing Server image checks on both architectures.
- `desktop-package-e2e`: check token issuance in the shared installed Linux and Windows journey.

## Impact

The CLI, application wiring, users module and console logging follow `backend/AGENTS.md`. The password guide and its six translations follow `website/AGENTS.md`. The existing Docker smoke script, its tests and the shared installed Desktop driver cover distribution. No new dependency, HTTP operation, migration or workflow job is needed.

Estimated handwritten additions: 120 lines for commands, account and token services and output routing, 40 for static help, 80 for backend tests, 35 for the two E2E steps and Docker test support, and 95 for documentation and translations (370 total).

Size rationale: Reuse the account confirmation, log handler, generator, token service and existing tests for password format and token permissions, listing and deletion. Add both Docker examples to one section per language. The remaining work covers both commands, clean token output, credential safety, help and the two existing distribution checks. Further cuts would drop a check at the CLI boundary or omit examples or translations.

### Out of scope

- Separate signup or bootstrap commands, automatic account creation at startup, and changes to role assignment, registration or recovery.
- New token permissions, expiry, UI, role management or authentication policies.
- A new concurrent CLI and browser registration test, new E2E environments or extra authentication requests in the installed-product checks.

### Change measurement

Change baseline: 451d1668aec80300d613a2ab233fe4f8fcdc5652

Owned paths:
- backend/cmd/databasus/binary_test.go
- backend/cmd/databasus/main.go
- backend/cmd/databasus/options.go
- backend/cmd/databasus/options_test.go
- backend/cmd/seed_dev/main.go
- backend/internal/app/console.go
- backend/internal/app/console_test.go
- backend/internal/app/environment.go
- backend/internal/lib/logging/logging.go
- backend/internal/lib/logging/logging_test.go
- backend/internal/lib/logging/stdout_sink.go
- backend/internal/modules/users/internal/accounts/api_token_service.go
- backend/internal/modules/users/internal/accounts/console_service.go
- backend/internal/modules/users/internal/accounts/errors.go
- backend/internal/modules/users/internal/module/module.go
- backend/internal/modules/users/module.go
- desktop/tests/installed.mjs
- docs/architecture.md
- scripts/check_image.sh
- scripts/release/tests/check_image_test.py
- website/app/(en)/password/page.tsx
- website/app/[lang]/password/content/es.tsx
- website/app/[lang]/password/content/fr.tsx
- website/app/[lang]/password/content/id.tsx
- website/app/[lang]/password/content/pt.tsx
- website/app/[lang]/password/content/ru.tsx
- website/app/[lang]/password/content/zh.tsx
