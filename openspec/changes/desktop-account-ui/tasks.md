# Tasks

## 1. Desktop controls

- [ ] 1.1 Hide membership and instance access controls. Verify retained controls and server behavior with `pnpm --dir frontend test src/pages/workspace-settings src/pages/instance-settings`.
- [ ] 1.2 Apply Desktop tab rules to navigation, database settings, connection fields and backup rows. Keep healthcheck history on the single physical source view. Check redirects, history, saved values and server controls with `pnpm --dir frontend test src/pages/databases src/features/database-connection src/app/ui/UrlNavigation.test.tsx`.

## 2. Packaged Electron on Ubuntu x64

- [ ] 2.1 Add a test named `first use` covering key download, workspace and storage setup, logical backup, restore, row comparison and repeat sign-in. Build with `mise run desktop:build` and verify the journey passes with `aa-exec -p playwright-chromium -- xvfb-run -a pnpm --dir desktop exec node --test --test-name-pattern='^first use$' tests/window.test.js`.
- [ ] 2.2 Extend recovery coverage to sign in as administrator and member with distinct access. Run `aa-exec -p playwright-chromium -- xvfb-run -a pnpm --dir desktop test` and `aa-exec -p playwright-chromium -- xvfb-run -a pnpm --dir desktop test:offline` for the shared setup.
