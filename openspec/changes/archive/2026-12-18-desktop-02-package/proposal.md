# Proposal

## Why

Developers and CI need one command to produce a complete application directory for each target.

## What Changes

- Use `mise run desktop:build` locally and in CI to package Electron, its application entry, the existing UI, the backend and the target’s tool bundle.
- Keep tool locks, workflow pins and image digests in `verify-deps`. Coordinate runtime and verification image versions during upgrades. Let native installations check package locks and the PostgreSQL image build verify the downloaded VectorChord package.
- Apply after `desktop-01-recovery-tools`. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
- `desktop-distribution` — Build unpacked applications for the three Desktop targets.

### Modified Capabilities
- `client-tool-bundles` — Keep the intermediate tool bundles separate from application outputs.
- `dependency-maintenance` and `ci-pipeline` — Limit offline checks to tool locks, workflow pins and image digests.

## Impact

Change baseline: 51144ee50c6c292b97af0e7e1371049480c6da55

Owned paths:
- .github/workflows/ci-release.yml
- .github/workflows/lint-python.yml
- desktop/build.js
- desktop/main.cjs
- desktop/package.json
- desktop/pnpm-lock.yaml
- desktop/pnpm-workspace.yaml
- docs/architecture.md
- docs/glossary.md
- docs/how-to-upgrade-deps.md
- mise.toml
- openspec/changes/desktop-02-package/design.md
- openspec/changes/desktop-02-package/proposal.md
- openspec/changes/desktop-02-package/specs/desktop-distribution/spec.md
- openspec/changes/desktop-02-package/tasks.md
- openspec/changes/desktop-02-package/tests.md
- openspec/changes/desktop-03-profile/tasks.md
- openspec/changes/desktop-04-postgres/tasks.md
- openspec/changes/desktop-05-backend/tasks.md
- openspec/changes/desktop-06-setup/tasks.md
- openspec/changes/desktop-07-window/tasks.md
- openspec/changes/desktop-07-window/tests.md
- openspec/changes/desktop-08-restore/tasks.md
- openspec/changes/desktop-10-windows/tasks.md
- openspec/changes/desktop-10-windows/tests.md
- openspec/changes/desktop-11-offline-backup/tasks.md
- openspec/specs/ci-pipeline/spec.md
- openspec/specs/client-tool-bundles/spec.md
- openspec/specs/dependency-maintenance/spec.md
- pyproject.toml
- scripts/dependencies/image_pins.py
- scripts/dependencies/runtime_pins.py
- scripts/dependencies/tests/dependency_verification_test.py
- scripts/dependencies/tests/go_installation_test.py
- scripts/dependencies/tests/read_mise_bootstrap_test.py
- scripts/dependencies/tests/verification_extension_test.py
- scripts/dependencies/tests/website_installation_test.py
- scripts/dependencies/tool_pins.py
- scripts/dependencies/verification_extension_pins.py
- scripts/dependencies/workflow_tool_pins.py
- scripts/verify_dependencies.py
- website/app/(en)/security/page.tsx
- website/app/[lang]/security/content/es.tsx
- website/app/[lang]/security/content/fr.tsx
- website/app/[lang]/security/content/id.tsx
- website/app/[lang]/security/content/pt.tsx
- website/app/[lang]/security/content/ru.tsx
- website/app/[lang]/security/content/zh.tsx

The existing root task now builds the application as well as the tools. Update later Desktop plans to reference the shared commands and documentation.

Estimate 190 implementation, 50 test and 40 documentation lines (280 total). Cap at 500 additions against the preceding step, including replacements, new files, build code, config, fixtures and handwritten guidance. Deletions are unlimited and give no credit. Exclude generated lockfiles and vendored binaries. Split before exceeding the cap.

**Out of scope**
- User-facing launcher, installers, signing and public distribution.
