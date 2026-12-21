# Design

## Decisions

Use the unpacked build from desktop/build.js:55–65. Preparation checks the entry declared by the application. The version entry supplies the backend version even outside the DEB. Otherwise the UI reloads on a version mismatch (frontend/src/app/model/useVersionCheck.ts:15–34). Rename Electron and set the installation method only in the DEB copy because desktop/src/main.cjs:46 clears that marker in development.

Use two disposable Debian systems. A host install could hide dependencies. A fresh home on the second system prevents files from the original installation from masking a failed recovery. Scope the Chromium namespace permissions to these containers and keep the window unprivileged as required by docs/architecture.md and root AGENTS.md.
