---
name: ci-and-docker-security
description: Apply Databasus security rules when editing GitHub Actions workflows, Dockerfiles or Trivy ignore entries.
---

# CI and Docker security

- Don't disable or weaken security checks to make a build pass. For genuine false positives, suppress explicitly with a documented reason (e.g. `.trivyignore`) and explain why in the PR.
- Pin every new GitHub Action to a full commit SHA with a `# vX.Y.Z` tag comment. No floating tags like `@v4` or `@main`.
- Workflows default to top-level `permissions: contents: read`. Elevate per-job only when justified.
- Keep Dockerfiles free of secrets, floating base-image tags and unjustified root. If root-at-start is required (PUID/PGID remap, volume chown, initdb), drop privileges with `gosu` before `exec`-ing the app.
- Keep the README security section consistent across English and all six translations (see `assets/readme/AGENTS.md`).
