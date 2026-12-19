# Proposal

## Why

Users need a single local window that keeps scheduled work running after they close it.

## What Changes

- Connect the prepared services to a sandboxed Electron window and tray. Reopen the same workspace across restarts and port changes.
- Apply after `desktop-06-setup`. Hide server-only controls and allow manual paste.

## Capabilities

### New Capabilities
- `desktop-window` — User interface, session boundary and service lifetime.

### Modified Capabilities
None.

## Impact

Change baseline: aa4964d21bb7adaf2550db98953314c330343238

Owned paths:
- desktop/build.js
- desktop/main.cjs
- desktop/package.json
- desktop/ports.js
- desktop/postgres-owner.js
- desktop/postgres.js
- desktop/preload.cjs
- desktop/profile.js
- desktop/recovery.js
- desktop/settings.js
- desktop/window.js
- desktop/window.test.js
- docs/architecture.md
- docs/testing.md
- frontend/AGENTS.md
- frontend/src/app/ui/ApplicationScreen.tsx
- frontend/src/entities/users/index.ts
- frontend/src/entities/users/model/useIsDesktop.ts
- frontend/src/features/database-connection/ui/DatabaseConnectionForm.test.tsx
- frontend/src/pages/databases/create-wizard/ui/CreateDatabaseComponent.tsx
- frontend/src/pages/databases/settings/ui/EditDatabaseBaseInfoComponent.tsx
- frontend/src/pages/databases/index.ts
- frontend/src/pages/databases/ui/DatabasesPage.tsx
- frontend/src/pages/databases/verification/ui/VerificationsComponent.tsx
- frontend/src/pages/instance-settings/ui/InstanceSettingsPage.tsx
- frontend/src/pages/workspace-settings/ui/WorkspaceMembersComponent.tsx
- frontend/src/pages/workspace-settings/ui/WorkspaceMembersComponent.test.tsx
- frontend/src/shared/i18n/locales/en.ts
- frontend/src/shared/i18n/locales/es.ts
- frontend/src/shared/i18n/locales/fr.ts
- frontend/src/shared/i18n/locales/id.ts
- frontend/src/shared/i18n/locales/pt.ts
- frontend/src/shared/i18n/locales/ru.ts
- frontend/src/shared/i18n/locales/zh.ts
- frontend/src/shared/lib/BrowserClipboard.ts
- frontend/src/shared/ui/ClipboardPasteModalComponent.tsx
- plan.md

Follow root and frontend/AGENTS.md. Budget 500 additions including tests, translations, documentation and OpenSpec.

Size rationale: Reuse the standard build, existing service lifetimes and clipboard fallback. Keep a packaged isolation test because browser tests cannot verify Electron permissions.

**Out of scope**
- Frontend redesign, autostart, installers, new HTTP endpoints.
- Registration and master key download belong in a later E2E journey. Verify package marker forwarding with installers.
