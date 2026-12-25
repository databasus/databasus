# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Server image CLI step and `scripts/release/tests/check_image_test.py` | `suite scripts` | The existing image check must issue a token for the registered admin and fail safely if the command fails or returns no usable output. The Docker stub must exercise that branch. |
| Installed Desktop CLI step in `desktop/tests/installed.mjs` | `suite desktop-e2e-debian-12` | The installed binary must find the recovered account in the ordinary user's default profile and print a token. The check must never echo the result. |
| Command flags, help, output and process startup | `backend ./cmd/databasus` | `TestSelectCommand` rejects empty and nonempty `--new-password` with `--create-user` before configuration. `TestBinary` distinguishes an omitted password from `--password=` and rejects empty roles without creating accounts or printing passwords. Other checks cover static help, profile handling, exit status and separate output streams. |
| Console account service and token lookup | `TestRunConsoleCommand` in `./internal/app` | Check creation output, role rules and audit. A repeat without a password must preserve login and session without disclosing a password. Authenticate as the intended member with the `CLI` token. Verify through the administrator's unfiltered `ListAuditEvents` response that issuance names the host console and target email, has no author and exposes neither the token nor its digest. Reject unknown and inactive owners. |
| Password generation | Existing `TestGeneratePassword` in `./internal/lib/crypto` | Covers length and character classes. Successful sign-in checks that the console returns the password it saved. |
| Shared personal token creation | Existing `TestPersonalAPITokens` in `./internal/modules/users` and `TestPersonalAPITokenAccess` in `./internal/modules/workspaces` | These cover digest storage, independent tokens, listing, deletion and current permissions for the same issuer. No second CLI lifecycle scenario is needed. |
| Environment initialization and log output | `TestLoadEnvironment`, `TestInstallationType` in `./internal/app`, `backend ./internal/lib/logging` | Selecting a writer before configuration affects failure diagnostics, startup logging, redaction, audit and export. Exercise the default sinks as well as the new command's stream separation. |
| Seven website password pages and `docs/architecture.md` | Website lint, static build and translated output comparison in task 1.5 | Examples and anchors can diverge or break the export. The architecture text documents the single logging exception. |

## Not selected

- The real Docker image check runs in the existing native amd64 and arm64 image jobs. There is no separate image smoke selector. `suite scripts` checks the shell flow locally and `TestBinary` runs the real executable. The HTTP-only browser suite, its lifecycle checks and the upgrade suite do not run the edited smoke script. Their Dockerfile, installation inputs, schema and existing administrator listing stay unchanged.
- The other installed Linux packages and Windows installer run the same `verifyInstalledCli` in the existing distribution matrix. Debian 12 exercises the shared step locally. The unpacked Desktop and GNOME session suites do not run that recovery step. There is no launcher or packaging change.
- No engine version, backup, restore or verification agent path changes. The account flow uses only the internal metadata database. Public registration and first-account arbitration stay unchanged. Keep existing coverage without adding a parallel sign-up scenario.
- No frontend code, HTTP operation or token UI changes. The backend checks exercise the existing list and delete operations. Website checks have no test-plan selector; the architecture document has no executable behavior.

## Selection

```tests
backend ./cmd/databasus
backend ./internal/app -run ^(TestRunConsoleCommand|TestLoadEnvironment|TestInstallationType)$
backend ./internal/lib/crypto -run ^TestGeneratePassword$
backend ./internal/modules/users -run ^TestPersonalAPITokens$
backend ./internal/modules/workspaces -run ^TestPersonalAPITokenAccess$
backend ./internal/lib/logging
suite scripts
suite desktop-e2e-debian-12
```
