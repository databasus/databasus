# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Entry, packaged assets, markers, architecture and launch instructions | test:package and installation tests | The application could use the wrong resources or report the wrong installation type |
| Window, tray, services and session | test:window and test:backend | Reopening, exit and browser isolation depend on actual processes |

Run `pnpm --dir desktop test:package`, `pnpm --dir desktop test:backend` and `pnpm --dir desktop test:window` separately. Use the existing packaged journey as an ordinary Linux x64 account with a read-only installation, outbound network denied and a disposable profile. Record those restrictions. Compare the installation type returned by the real application for an installed package marker and for development with that marker present.

Launch again before readiness and while hidden. Observe one focused window and the same backend process throughout. Check tray focus and the opened logs folder. Register, compare the nonempty completed key download, create two workspaces and select the non-first one. Require its ID after a port change. Remove access to it and verify fallback. Revoke the session through the application, switch ports again and require sign-in before workspace access.

Verify sandbox isolation, zero connections to a foreign listener and unchanged page and window count after foreign navigation and popup attempts. Observe external launches only on a trusted click of the allowed URL. On Quit check backend exit before database shutdown. On child loss verify page revocation and closure of an established connection before the dialog. Check safe startup and exit errors and the available log path.

Once the packaged journey proves startup, remove any earlier duplicate happy path. Keep lower-level coverage only for a distinct failure or safety boundary that would otherwise be lost.

## Not selected

The UI and API are unchanged. Existing browser suites run against a server without the native window. Linux x64 only.

## Selection

```tests
backend ./internal/app -run '^(TestInstallationType|TestInstallationTypeContract|TestDesktopTelemetry)$'
```
