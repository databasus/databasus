# Proposal

## Why

The green dot below the installed version opens the latest GitHub release. Desktop users have to find and download the right installer. Server operators still have to work out how to replace their container or upgrade their chart. The dot is also a small target to hit.

## What Changes

- Extend the wide sidebar to the bottom edge. Below the version, show the mode, installation method and architecture on separate lines in the same compact font.

- When a newer stable release is available, show a gently pulsing green dot after the architecture. Hovering over any line, focusing the block or tapping it opens a card that stays open as the pointer moves inside.
- Installed Desktop downloads the matching installer automatically, even in the tray. Skip hourly checks while downloading or opening the file. Show progress, then just **Update now**. Keep only the latest downloaded installer.
- **Update now** asks the OS to open the file. As soon as the OS accepts that request, the window and tray exit, even if the user later cancels installation. The user reopens Databasus after installation. A failed download offers a manual download link. A failed open leaves Desktop running and offers **Show in folder**.
- Show Docker pull alongside a single Compose command. On Helm show the chart upgrade command. Include the AI prompt on both server variants. Put a copy icon inside each field and omit explanatory text.
- Updates can interrupt work and leave a restore incomplete. The card intentionally omits warnings, job checks and confirmation.
- Out of scope: release notes and release links, download controls, signing or checksum verification, an installer helper, custom elevation, update locks, automatic relaunch, Docker detection, executing server commands or contacting an AI provider.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `frontend-application`: replace the release link, adjust the footer layout and show actions for the current installation.
- `desktop-window`: download the latest installer, open it on demand and exit.
- `runtime-configuration`: exempt only an accepted installer request from the launcher's normal PostgreSQL shutdown sequence.

## Impact

Change baseline: 081f68f662f1a0e6faa3243147f89c99398dff74

Owned paths:
- frontend/src/app/ui/UpdateCard.test.tsx
- frontend/src/app/ui/ServerUpdate.tsx
- frontend/src/app/ui/DesktopUpdate.tsx
- desktop/tests/workspace.mjs
- frontend/browser/references/application-shell-light.png
- frontend/browser/references/application-shell-dark.png
- frontend/browser/references/connection-paste-dark-en-1280.png
- frontend/browser/references/connection-paste-light-en-1280.png
- frontend/browser/references/physical-restore-target-calendar.png
- frontend/browser/references/wal-overview-light.png
- frontend/browser/references/wal-overview-dark.png
- frontend/src/widgets/app-shell/ui/AppShell.tsx
- frontend/src/widgets/app-shell/ui/SidebarComponent.tsx
- desktop/src/update.js
- desktop/src/window.js
- desktop/src/main.cjs
- desktop/src/preload.cjs
- desktop/tests/update.test.js
- docs/architecture.md
- frontend/src/shared/i18n/locales/en.ts
- frontend/src/shared/i18n/locales/ru.ts
- frontend/src/shared/i18n/locales/fr.ts
- frontend/src/shared/i18n/locales/es.ts
- frontend/src/shared/i18n/locales/pt.ts
- frontend/src/shared/i18n/locales/zh.ts
- frontend/src/shared/i18n/locales/id.ts
- frontend/src/shared/i18n/websitePages.ts
- frontend/src/app/ui/ApplicationScreen.tsx
- frontend/src/app/ui/UpdateCard.tsx
- frontend/src/app/model/useRelease.ts
- frontend/src/app/model/useIsNewGitHubVersionAvailable.ts
- frontend/src/app/ui/ApplicationScreen.test.tsx
- frontend/src/app/ui/ApplicationStartup.test.tsx
- frontend/browser/scenarios/appShell.spec.ts

The frontend shell and its seven dictionaries present the update action. The Desktop launcher supplies progress and opens the file. Follow `frontend/AGENTS.md` and the root rules for Desktop. Document that boundary in `docs/architecture.md`. No new backend operation, dependency or packaging change.

Initial estimate: 355 handwritten lines. The implementation measures 1146 additions including seven dictionaries and tests. OpenSpec artifacts are excluded.

Size rationale: The browser and Desktop share the same version control and release state. Splitting them would leave the Desktop action disconnected from the card. The implementation reuses the release query, HoverCard, profile checks and OS file handler. The screen tests share setup. Further cuts would lose localized instructions, progress, safe cleanup or checks that a trusted click opens only the intended package.
