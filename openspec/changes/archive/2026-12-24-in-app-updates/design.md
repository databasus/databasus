# Design

## Context

The footer shows the running version, an installation tooltip and an external link on a third row (`frontend/src/app/ui/ApplicationScreen.tsx:225-255`). The release query compares tags and returns a boolean (`frontend/src/app/model/useIsNewGitHubVersionAvailable.ts:8-32`). Release CI publishes six installers (`.github/workflows/ci-release.yml:2005-2058`).

Installed builds provide trusted version and method metadata (`desktop/version.cjs:1-7`). The main process owns the profile lock, service lifetime and exit (`desktop/src/main.cjs:20-33,59-87`); closing a window hides it (`desktop/src/window.js:25-39`). The sandbox restricts navigation and checks external requests against the current main frame (`desktop/src/window.js:7-29`, `desktop/src/preload.cjs:3-18`). Windows setup requests elevation and stops processes under the installation directory (`desktop/setup.nsi:2,40-51`).

## Goals / Non-Goals

Keep progress and the install action tied to one package. Preserve the Desktop sandbox, profile and existing installers. Leave the separate five-minute server reload check and public API alone.

## Decisions

### One release source per running application

Keep the browser's startup and hourly background checks. Return the newer stable `vX.Y.Z` tag for the Helm command after a numeric comparison. Ignore the release body. Discard stale session results.

Installed Desktop checks in the main process so a reload or sign-out cannot interrupt a download. The shell subscribes to the current state and progress through the isolated preload, avoiding a second lookup. Disable native updates in unpacked and development builds.

### One nonmodal popover

Keep the control and its model in `app/ui` and `app/model` because the shell owns this interaction (`docs/architecture.md:354-376`). Follow `frontend/AGENTS.md` for Mantine, accessible control names, `BrowserClipboard` and all seven dictionaries. Anchor a Mantine `HoverCard` directly against the version button without a pointer gap. Set `interactive` and enable touch alongside the default hover and focus events. This keeps the card open as the pointer moves inside without custom timers. Use all four lines as the target and omit the installation tooltip.

Focus alone cannot reopen a dismissed card on Enter or Space, and Mantine disables automatic focus return with focus events enabled (`@mantine/core/esm/components/HoverCard/HoverCard.mjs:64`, `use-hover-card.mjs:47-65`). Use the button's native click to call `useHoverCardContext().openDropdown()` on activation. Keep the dropdown next in tab order. On Escape inside the card, focus the trigger during key capture while the card is still open, then let Mantine dismiss it. This avoids a new focus event after dismissal. Outside clicks keep their normal focus target.

Use one bounded vertical scroll region, wrap translated text and wrap long commands within their fields. Keep the current narrow-screen breakpoint. Render persistent state through the active locale; keep command text and the requested English AI prompt stable across languages. Use the existing notification provider for copy feedback. Copy only on explicit activation.

### Keep the server in the operator's hands

`backend/internal/lib/config/installation.go:32-39` groups Docker Run and Compose. Show both. Copy only the pull command because a generated `docker run` could lose custom settings. The standard mount uses `./databasus-data` (`website/app/components/serverInstallations.ts:50-55`), so the original directory matters. Scope Compose to the Databasus service so it leaves neighboring services alone.

For Helm use the OCI chart with the numeric release version, preserved values and an explicit matching image tag. CI publishes chart and app versions separately (`.github/workflows/ci-release.yml:2093-2102`). A digest overrides the tag (`deploy/helm/templates/statefulset.yaml:53-56`), so a pinned digest can prevent an upgrade. Keep commands static except for validated numeric versions. The prompt never includes deployment data.

### Keep one download

Use the packaged method, architecture and platform to select the exact name from `website/app/components/desktopInstallers.ts:31-48`: Windows x64 EXE, x64/arm64 DEB or RPM, x64 Pacman. Reject missing or duplicate matches. Fetch only the official repository's latest release and exact release asset over HTTPS with bounded redirects to GitHub's release asset hosts. Never forward cookies, credentials or application headers. Use a timeout for stalled requests. Do not pass diagnostics or signed download URLs to the page or logs.

Reuse private profile directory and safe-file checks (`desktop/src/profile.js:9-30`). Stream to a temporary file in a dedicated directory and report percentage from bytes received. Rename only after the download completes at the published size. On startup reuse a regular completed file with the same name and size. This avoids downloading the package on every launch.

Skip scheduled checks during a download or while opening the file. The next hourly check can retry a failure or replace an older installer. This avoids cancelling a working transfer. Remove only the updater's obsolete installers and abandoned partial files, including the consumed installer on the next launch.

### Open the file and exit

Reuse the isolated preload's trusted click pattern for “Update now” and “Show in folder”, including keyboard clicks. Accept only the current local main frame and current package. The main process owns the path, rejects duplicates while opening and checks that the file is still regular and the expected size. Never expose a general file opener to the page. Document this boundary alongside `docs/architecture.md:332-338`.

Call Electron's `shell.openPath` on that file. On an empty result immediately call `app.exit(0)` so the tray exits too. On error keep Desktop open and offer `shell.showItemInFolder` for that same file. The OS handles authorization. The user completes installation and reopens Databasus, so the launcher needs no helper to monitor the installer.

Update exit skips normal launcher cleanup (`desktop/src/main.cjs:48-53,68-87`, `desktop/src/postgres.js:90-100`). When the control pipe closes, the backend retains the profile lock while it tries to finish active work for up to 15 seconds (`backend/cmd/databasus/desktop.go:36-40`, `docs/architecture.md:340-342`). Work can finish after the window disappears or be interrupted by package replacement (`desktop/setup.nsi:40-51`, `desktop/stop-running.sh:36-41`). Leave ordinary tray Quit unchanged.

## Screens

Wide sidebar extending to the bottom edge, with `o` representing the green dot that pulses unless reduced motion is enabled. The entire block is the trigger. All four lines use 13px text with 14px line spacing. Its accessible name starts with the visible version followed by the localized update message. Without a newer release omit the dot and leave plain text.

```text
v3.100.9
server
docker
x64 o
```

Disable the trigger and keep the card closed until the installation type is known. Start each card with the localized heading “New version available”. In Desktop, replace the download progress with a single button when ready. The spinner and bar share one accessible progress value.

```text
+----------------------------+
| (*) Downloading        55% |
| [==============----------] |
+----------------------------+

+----------------------------+
|        [Update now]        |
+----------------------------+

+----------------------------+
|      [(*) Update now]      |
+----------------------------+
```

While opening, show a loading spinner in the disabled button. Two failure states replace the action:

- Download failed or unavailable, including a browser showing a Desktop installation: “Automatic download unavailable. Download the installer manually.” Link the second sentence to the localized installation page at `#desktop-download` via the shared website registry (`frontend/src/shared/i18n/websitePages.ts:16-18`, `website/app/components/DesktopInstallation.tsx:57-60`).
- The OS could not open the file: “Could not open the installer.” and “Show in folder”.

Show only headings, fields and separators. Each field includes an accessible copy icon on its right. Wrap the text without changing the clipboard value. Helm replaces both Docker fields with its upgrade command.

```text
New version available

Docker
[ docker pull databasus/databasus:latest               [copy] ]
                           or
Docker Compose
[ docker compose up -d --pull always databasus         [copy] ]
                           or
AI
[ AI, please upgrade my Databasus to the latest version. [copy] ]
```

## Risks / Trade-offs

- No checksum or signature verification → rely on HTTPS and private storage. A same-size replacement or corruption can go undetected.
- Updating can interrupt backups and leave restored data incomplete. The agreed flow has no warning, job check or confirmation. If the user cancels installation after Desktop exits, local PostgreSQL may keep running.
- The OS may open a Linux archive viewer instead of a package installer → opening a file never counts as a successful upgrade. Users may need to install the package manually. Desktop does not supervise later launches.
- Offline host, limited disk or missing OS tools → keep the application usable and show manual recovery when a known update cannot be prepared.
- Server examples cannot recover custom configuration → keep them selectable and never execute them.

## Migration Plan

Ship through the existing release process. The first upgrade from a build without this feature still uses the existing instructions. No settings conversion is needed. To withdraw the feature, publish a higher patch release restoring the previous footer and removing the native update path. Leave profiles and backups intact; do not downgrade a migrated database.
