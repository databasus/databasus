# Test plan

## Impact

| Changed                      | Tests it can break                                              | Why                                                                                                                                                                                                                                                                                             |
| ---------------------------- | --------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Sidebar layout and focus     | `browser-ui`, existing `appShell.spec.ts`                       | Adapt the link and position checks to the dot after the architecture. Keep narrow layout coverage. In the Docker case focus the trigger, Tab to Copy and press Escape. Verify focus returns to the trigger and the card stays closed. Reopen with Enter, dismiss and reopen with Space. |
| Release query and actions    | `UpdateCard`, `ApplicationStartup`, `ApplicationScreen`, `ApplicationSession` | Update the link assertions for the card. Retain polling, development, failure and session checks. Check Docker, Compose, Helm and prompt copies, clipboard failure and the Desktop download link without native support.                                                                        |
| Labels and download URL      | Dictionary and website page tests                               | Check all seven dictionaries and the localized installation link.                                                                                                                                                                                                                               |
| Desktop launcher and preload | `desktop`                                                       | Keep the existing unpacked startup, window and offline checks. The new downloader checks below run without launching an installed app.                                                                                                                                                          |

In the Docker browser case, hover the version, move to Copy and then outside the card. Check that the card stays open until the pointer leaves.

Use controlled HTTP responses and a temporary directory to check the downloader. Hold one transfer across a scheduled check and verify progress without a second request. Check reuse and cleanup without touching unrelated files or following links. Reject a wrong package, a truncated transfer and an off-service redirect before contacting its destination. Keep the production HTTPS policy intact.

Check the native open request at the OS boundary without running an installer. Reject untrusted or stale requests and changed file sizes. While opening, a repeat opens nothing and a scheduled check leaves the package alone. An error keeps Desktop running, allows revealing the file and resumes checks at the next interval. Only OS acceptance requests immediate exit without PostgreSQL cleanup. Retain the existing ordinary quit, startup failure and profile ownership checks.

Run `desktop-e2e-debian-12` to check the shared installation label matcher against both the published single-line label and the candidate's multiline label during a package upgrade.

## Not selected

- Update E2E is manual by agreement. No installed-build fixture or new browser journey. The real tray download, interaction with the card, OS handler and exit together remain outside automated coverage.
- Other installed-package suites: the label matcher is shared across distributions. The application stops at OS acceptance.
- Backend, agent, engines, Docker upgrades, website, Helm chart and lifecycle suites: the change only displays commands and links. No API, deployment or test runner changes.

## Selection

```tests
frontend src/widgets/app-shell/ui/AppShell.test.tsx
frontend src/widgets/app-shell/ui/SidebarComponent.test.tsx
frontend src/app/ui/ApplicationStartup.test.tsx
frontend src/app/ui/UpdateCard.test.tsx
frontend src/app/ui/ApplicationScreen.test.tsx
frontend src/app/ui/ApplicationSession.test.tsx
frontend src/shared/i18n/dictionaries.test.ts
frontend src/shared/i18n/websitePages.test.ts
suite browser-ui
suite desktop
suite desktop-e2e-debian-12
```

## Verification

`mise run test-change in-app-updates` passed in 340 seconds with 0 failures. All selected frontend, browser UI and Desktop suites ran, including the Debian 12 package upgrade. `mise run frontend:lint`, `mise run desktop:lint`, `pnpm --dir frontend build` and `openspec validate in-app-updates --strict` passed. The browser reference update passed all 339 scenarios. The seven changed screenshots were inspected. Launching a downloaded installer from the update card remains a manual check.
