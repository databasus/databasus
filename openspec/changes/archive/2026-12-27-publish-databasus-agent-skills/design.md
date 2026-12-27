# Design

## Context

The website exports static pages and publishes their Markdown after the build (`website/package.json:7-8`). The server embeds the user contract (`backend/api/api.go:7-8`) and registers fixed documentation before the frontend fallback (`backend/internal/app/server.go:143-144`). The development proxy currently forwards only `/api` (`frontend/vite.config.ts:13`).

## Goals / Non-Goals

**Goals:** Keep each guide short and usable on its own, even when the website and server versions differ.

**Non-Goals:** Generating prose from schemas, maintaining a second API reference or changing backup behavior.

## Decisions

### Publish the two original files

Keep `website/public/SKILL.MD` and `backend/api/SKILL.MD` in GitHub with distinct English Agent Skills `name` and `description` front matter. The website's static export publishes public files directly (`website/AGENTS.md:3,20`). Start with `https://databasus.com/llms.txt`. Give both guides a short “Tone of voice” section with examples. End the website skill with an optional recovery handoff: start the matching release, obtain root admin access and follow the instance skill for the upload, confirmation and result.

Embed the instance guide alongside the user contract. Serve `/SKILL.MD` using the fixed documentation pattern and mixed-credential check (`backend/internal/app/api_docs.go:37-50`). Update `docs/architecture.md:142` per `backend/AGENTS.md`. Forward the exact path in development under `frontend/AGENTS.md`.

### Keep the instructions short

Use the standard Compose configuration and a single `docker compose up -d` (`website/app/(en)/installation/page.tsx:63-71`). Create the first account and immediately issue its token. Reuse the user's saved token on return visits. Replace a lost token for the user's signed-in account with the token command alone.

Show the account and token commands without variable assignments, with a short comment above each. Give the user their sign-in URL, email and generated password. Save the token in their credential manager and send it only to the intended instance.

Aim for 60–80 lines on the instance, including a 5–10 line installation recap with a link to the site. Give two or three `curl` examples using private environment inputs, such as listing workspaces and starting and following a logical backup. Point to the installed OpenAPI operations for monitoring and recovery. One sentence each is enough for `checkLimitedUser` and `createLimitedUser` together, and for the optional second cloud.

Use the logical defaults from `frontend/src/pages/databases/backup-config/model/createDefaultLogicalBackupConfig.ts:11-30`. Server example: “I suggest daily encrypted logical backups to S3, kept for three months. I'll create a read-only user. Tell me if you prefer physical backups. Shall I go ahead?” On Desktop, stick to logical backups (`openspec/specs/desktop-window/spec.md:111-116`).

Follow the first job to completion. Keep monitoring and recovery tips separate from setup. The export checks the caller's credentials (`backend/internal/modules/instancebackups/internal/keyexport/service.go:82-87`). Export only for root admin and deliver the file privately to that same person. A workspace owner has no such right by virtue of that role (`docs/glossary.md:62-67`). If private delivery is unavailable, direct root admin to the key step. Leave `MASTER_KEY` pending.

Private handoff to root admin: “Databasus backs itself up too. If the VPS dies, you'll need a Databasus backup and this key to restore Databasus. Keep the key off the VPS. You'll see it again when you sign in.”

### Keep examples current

Extend the existing compatibility rule in `.agents/skills/api-design/SKILL.md:77`. Ask the API author to check `summary`, `description`, error descriptions and affected skill examples when adding or changing operations. A new parameter needs no mention if the examples and guidance still work.

## Risks / Trade-offs

- Authors can miss stale examples. The rule relies on the author and adds no independent automated check.
- A successful database backup says nothing about a specific Databasus archive → Explain automatic backups without promising that an archive exists or adding health checks.

## Migration Plan

Publish each resource with its normal build. No data migration. Reverting the publications removes their URLs without changing stored backups or tokens.
