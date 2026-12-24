# Tasks

## 1. Show the update in the sidebar

- [x] 1.1 Return the newer stable tag and replace the release link with an interactive `HoverCard` on the full footer. Place the pulsing dot after the architecture and remove the installation tooltip. Put a copy icon inside each command field. Preserve polling and the narrow layout. Adapt the existing layout checks and verify Tab to Copy, Escape back to the trigger without reopening, then Enter and Space to reopen. Run `pnpm --dir frontend test src/app/ui/ApplicationStartup.test.tsx src/app/ui/ApplicationScreen.test.tsx` and `mise run test-group browser-ui`.
- [x] 1.2 Add the Compose alternative, the Helm command and the AI prompt. Localize labels and copy feedback. Check the exact clipboard contents in `UpdateCard.test.tsx`. Run `pnpm --dir frontend test src/app/ui/ApplicationStartup.test.tsx`, `mise run frontend:lint` and `pnpm --dir frontend build`.

## 2. Download and open the Desktop installer

- [x] 2.1 Have installed Desktop download the matching package, skip checks during transfer and clean up old installers. Expose progress through the isolated preload. Explain when automatic download is unavailable and offer one manual download link. Check the downloader against controlled responses and a temporary directory in `mise run test-group desktop`.
- [x] 2.2 Replace progress with “Update now”. On trusted activation open the file once and skip checks while opening. Exit Electron immediately when the OS accepts the request. On failure stay open, offer “Show in folder” and resume checks at the next interval. Document the sandbox and the update-only exception to PostgreSQL shutdown in `docs/architecture.md`. Preserve ordinary Quit, startup failure cleanup and the backend's profile lock. Run `mise run test-group desktop`, `mise run desktop:lint`, `pnpm --dir frontend test src/app/ui/ApplicationStartup.test.tsx src/shared/i18n/dictionaries.test.ts src/shared/i18n/websitePages.test.ts`, `mise run frontend:lint` and `pnpm --dir frontend build`.
