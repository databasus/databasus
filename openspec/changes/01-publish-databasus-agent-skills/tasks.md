# Tasks

## 1. Publish the installation skill

- [ ] 1.1 Write `website/public/skill.md` with the server-first choice, restart after reboot, Desktop fallback, private root admin and token setup, recovery link and handoff to the instance. Check commands against the installation page and console usage. Run `mise run website:lint`, `pnpm --dir website build` and `cmp website/public/skill.md website/out/skill.md`.

## 2. Serve the release's backup skill

- [ ] 2.1 Write `backend/api/SKILL.md` with the installation recap, short approval and first-backup flow, two or three examples, safe key delivery, consent rules and brief monitoring and recovery pointers. Add the example and operation documentation check to the existing `api-design` compatibility rule. Run `mise run backend:lint` and compare examples against the contract. Check private startup until root admin creation, logical-only Desktop advice and recovery with a Databasus backup and key. Walk through export and private delivery to root admin and refusal for a workspace owner who is not root admin, even with a root admin token available. In the same walkthrough, trace missed backups, recovery points and the last successful database restore to the installed operations in `tests.md`. Distinguish backup completion, verification and an actual restore.
- [ ] 2.2 Embed and serve the skill as a fixed resource, update `docs/architecture.md` and extend `TestRouter` for exact contents, media type, no cookies and mixed credentials in both modes. Run `TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -run '^TestRouter$' ./internal/app`.
- [ ] 2.3 Forward `/skill.md` through the development proxy while preserving `/api` and frontend routes. Run `mise run frontend:lint` and `pnpm --dir frontend build`. Check proxy matching for the exact path and a neighboring route against the loaded configuration.
