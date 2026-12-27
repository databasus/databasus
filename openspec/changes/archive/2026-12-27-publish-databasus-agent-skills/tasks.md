# Tasks

In tasks 1.1 and 2.1, follow each guide independently for the first server startup check in `tests.md`.

## 1. Publish the installation skill

- [x] 1.1 Write `website/public/SKILL.MD` with `llms.txt` first, tone examples, server-first choice, restart after reboot, Desktop fallback, account and token commands and handoff to the instance. End with recovery on request. Check the handoff against the instance skill and its recovery endpoints. Run `mise run website:lint`, `pnpm --dir website build` and `cmp website/public/SKILL.MD website/out/SKILL.MD`. Verify both skill addresses near the top of the exported `llms.txt`.

## 2. Serve the release's backup skill

- [x] 2.1 Write `backend/api/SKILL.MD` with the installation recap, short approval and first-backup flow, two or three examples, safe key delivery, consent rules and brief monitoring and recovery pointers. Add the example and operation documentation check to the existing `api-design` compatibility rule. Run `mise run backend:lint` and compare examples against the contract. Check new account setup, lost token replacement, logical-only Desktop advice and recovery with a Databasus backup and key. Walk through export and private delivery to root admin and refusal for a workspace owner who is not root admin, even with a root admin token available. In the same walkthrough, trace missed backups, recovery points and the last successful database restore to the installed operations in `tests.md`. Distinguish backup completion, verification and an actual restore.
- [x] 2.2 Embed and serve the skill as a fixed resource, update `docs/architecture.md` and extend `TestRouter` for exact contents, media type, no cookies and mixed credentials in both modes. Run `TESTCONTAINERS_RYUK_DISABLED=true go -C backend test -count=1 -run '^TestRouter$' ./internal/app`.
- [x] 2.3 Forward `/SKILL.MD` through the development proxy while preserving `/api` and frontend routes. Run `mise run frontend:lint` and `pnpm --dir frontend build`. Check proxy matching for the exact path and a neighboring route against the loaded configuration.
