# Tasks

## 1. Fix logical PostgreSQL authentication

- [x] 1.1 Reproduce the inherited password failure with the sequential engine test in tests.md using the existing PostgreSQL server fixture and real clients. Run `go -C backend test -count=1 ./internal/engines/postgresql/logical -run '^TestSource$/^postgres:17$/^isolates_client_passwords_when_PGPASSWORD_conflicts_with_configured_credentials$'` before and after excluding PGPASSWORD at the shared logical launcher. Verify both tools reject invalid configured credentials directly. Run `go -C backend test -count=1 ./internal/engines/postgresql/logical -run '^Test(Dump|Restore)$'`.

## 2. Package Windows x64

- [x] 2.1 Add the NSIS task, interactive and silent setup, safe upgrade and removal. Reuse the application, version and database program checks. Document Ubuntu prerequisites. Run `VITE_APP_VERSION=0.0.2 mise run desktop:build win32-x64` and `mise run desktop:nsis`. Verify the EXE, unchanged input and rejection of inconsistent versions as in tests.md.

## 3. Verify and require the installed result

- [x] 3.1 Prepare the single EXE from 2.1 with the PowerShell script, Playwright driver and test tools. Document and run `python scripts/desktop_e2e_windows.py` to stage the files without rebuilding Desktop. Run `mise run test-group desktop` for the shared window actions.
- [x] 3.2 Confirm or provision a Namespace Windows x64 profile available to the repository. On a disposable host from that profile run `powershell.exe -NoProfile -File .\desktop_e2e_windows.ps1 -Revision <commit>` from the extracted directory. Verify silent installation, both backups, removal, reinstallation, both recoveries and cleanup as in tests.md. Check blocked and successful in-place setup and unrelated file preservation once outside CI. Record the runner label, OS, interactive session and ordinary user execution.
- [x] 3.3 After 3.2 passes, use the verified label for the Windows job after Debian succeeds. Document the profile, pass one artifact and require Windows before version selection. Extend workflow assertions for both triggers and the dependency order. Run `mise run test-group scripts` and `mise run lint-workflows`.
