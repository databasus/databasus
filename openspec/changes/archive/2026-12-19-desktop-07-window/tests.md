# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Packaged entry, profile and services | Desktop profile, PostgreSQL, backend and window | Check service lifetime and actual renderer isolation |
| Installation type and settings | Startup, navigation, databases, verification, members, instance settings and browser UI | Server controls must remain accessible on servers |
| Paste and registration copy | Dictionaries, clipboard, database connection and Neon Object Storage | Both import forms must accept manual input |

After `mise run desktop:build`, run `pnpm --dir desktop test:profile`, `pnpm --dir desktop test:postgres`, `pnpm --dir desktop test:backend` and `aa-exec -p playwright-chromium -- pnpm --dir desktop test:window` on Linux x64.

## Not selected

Desktop has no suite selector. The packaged test checks launch, sandbox, clipboard denial, foreign requests and popups. Repeat the following manually with a disposable profile.

- Launch a read-only copy. Relaunch during startup. Hide and relaunch, check original window focus and backend PID, then hide and reopen from the tray. Check one window and uninterrupted scheduled work. Sign in, switch workspaces and Quit. Verify both processes exit. Occupy the old port and reopen the same workspace without signing in.
- Capture system browser launches. Only a trusted external HTTPS click opens one URL. Check scripted HTTPS, HTTP and custom scheme clicks and external navigation leave one unchanged window, no launch and no foreign requests. Check internal links and both local and blob downloads.
- Preconnect the session to a loopback listener. Kill the backend and require the window and accepted socket closed before the dialog shows the backend log path.
- Block initial document loading after readiness. Require backend exit before PostgreSQL stops and a window startup error with restart guidance and log paths. Check that inaccessible profile directories prompt permission checks, while malformed settings identify desktop.json.
- Check PostgreSQL creation and Back, manual paste, verification history, member search and instance settings. Check for absent server controls.

Linux x64 verification: The one-time packaged run passed both relaunch paths, tray actions, a background backup while hidden, session recovery on a changed port, downloads, link and navigation restrictions, and socket closure before the failure dialog. Read-only startup, blocked navigation with ordered shutdown, invalid settings, an incomplete cluster and a symlinked data directory passed separately. These journeys and Desktop-specific screen checks are manual on subsequent builds.

## Selection

```tests
suite browser-ui
frontend src/pages/databases/restores/ui/RestoresComponent.test.tsx
frontend src/pages/databases/verification/ui/VerificationsComponent.test.tsx
frontend src/pages/databases/ui/DatabaseComponent.test.tsx
frontend src/shared/i18n/dictionaries.test.ts
frontend src/app/ui/ApplicationStartup.test.tsx
frontend src/app/ui/UrlNavigation.test.tsx
frontend src/pages/databases/ui/DatabasesComponent.test.tsx
frontend src/pages/databases/create-wizard/ui/CreateDatabaseComponent.test.tsx
frontend src/pages/instance-settings
frontend src/pages/workspace-settings
frontend src/shared/lib/BrowserClipboard.test.tsx
frontend src/features/database-connection
frontend src/features/edit-storage/ui/edit/EditStorageComponent.test.tsx -t "EditStorageComponent Neon Object Storage"
```
