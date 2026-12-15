# Test plan

## Impact and coverage

### Installation mode

- Use the shared image built by `scripts/test.sh`. A missing image selector can break early storage checks and separate console processes even if the startup script sets the variable. Verify `DATABASUS_INSTALLATION=docker` without overrides or Desktop resources, the early probe, serving on port 4005, upgrade and `docker exec` with `databasus --list-admins`. Retain physical and WAL checks. Compose and Helm inherit the image setting.
- Start a clean volume with no environment file or optional mail, OAuth, bot or log settings. Disable external reporting. Expect `no .env file found`, info messages, installation verification and `client tools verified` with engine and version. Check current file logs, empty GitHub, Google and Turnstile keys and mail disabled in `runtime-config.js`. Register and check `isEmailConfigured=false` in instance settings. Browser tests on the main service should find no OAuth or bot controls and an unconfigured mail notice.
- In `scripts/local_settings_test.py` verify the mise shell and task receive the selector from the example. Test no local file, one override and an old example without the key. Retain custom log levels, server paths and listener even with a valid Desktop profile. Explicit empty overrides stay empty. Isolate child environments and set Docker mode explicitly in server fixtures to avoid opening a real profile.
- In `TestLoad` check nonempty process priority, empty `SMTP_PORT` filled from file and Docker refusal of invalid telemetry. In `TestBinary` supply only the Docker selector without files, published string, application mode or DSN. Expect the missing-file log, missing `ENV_MODE` and nonzero exit. Separately omit only the DSN in production.
- Check empty, absent, docker and unknown selectors including `server`, conflicting profile arguments and decoy files. Invalid selection names the variable and exits nonzero before storage changes, database access or listening. Help, argument validation and `healthcheck` precede selection.
- In `TestRun` confirm the explicit profile is unreadable using `--list-admins`. With the same profile help exits zero, writes usage and explains `--desktop-profile` on stderr. Authenticator reset without email exits one with the missing email diagnostic. Neither prints stdout, profile or database errors.
- Isolate user directories in `TestDesktopSettings`. Check absolute, missing, empty and relative XDG locations, local versus roaming Windows data, unavailable defaults, relative overrides and valid overrides with no default. In `TestDesktopProfile` run without arguments and with an explicit directory under one home. Use distinct accounts, keys, settings and leftovers. Check that empty `--desktop-profile=` fails before profile access or connection for startup, account commands and storage even with a valid default. Remove default settings and supply a working Docker DSN through an observed endpoint. Expect a profile error without creating settings, connecting or listening.

### Docker build context

Copy the actual `.dockerignore` into an isolated context. In each of backend and frontend create distinct ordinary controls and sentinel files named `.env`, `.env.local`, `.env.production` and `.env.production.local`. Never copy real settings. Export outside the context with `printf 'FROM scratch\nCOPY . /\n' | docker build --file - --output "type=local,dest=$out" "$context"`. Verify only the two control files arrive with correct contents and no sentinel values. Always clean up. This checks the boundary before either compiler receives input.

### Anonymous reports

- `TestDesktopSettings` checks the [profile and process combinations](specs/runtime-configuration/spec.md#requirement-users-can-disable-anonymous-reporting-in-the-desktop-profile), including a dangling link. Expect sanitized warnings, no console loading, version from the process and no effects from foreign database, OAuth, mail, recovery, log export or unrelated opt-out settings. Invalid server ports must not block startup. Preserve the environment.
- `TestTelemetryAnnouncement` retains the Docker notice and checks the Desktop opt-out line, location beside selected settings and restart instructions. Suppress the notice when disabled.
- `TestDesktopTelemetry` uses a local receiver and advances the clock. Test ordinary reporting, both opt-outs and invalid profile settings. Verify disabled runs make no requests and neither create nor read an identifier. Use inotify with a control read. Check health and another background job.
- `TestDesktopProfile` blocks external traffic. Disable reporting by default except when testing announcements and errors. Start both profiles without a file and verify none is created. Move an opt-out from the default to the explicit profile. Only the enabled profile announces reporting after each restart. Neither console command warns about an unreadable telemetry file.
- Test unreadable and malformed files and invalid values from either source separately without a second opt-out. Wait for the version response and stop normally. Check console and file warnings exclude raw parser errors, contents and sentinel values. Expect no notice, identifier or requests to an inherited log collector.

### Internal PostgreSQL protection

Test nonstandard ports in source validation, embedded target checks and tunnel opening. Cover sockets, loopback, local and remote SSH hops, unrelated ports, Docker port 5437 and port-independent logical name checks.

Use a dedicated cluster on a random loopback port. Try creating, updating and testing a physical source pointing to it. Save a previously valid source through the API and make its port coincide with the internal cluster after recovery and restart. Try connecting and starting a backup after application recreation and restart. Require the internal cluster diagnostic, no source connections, replication slots or source client invocations. Distinguish metadata connections and internal dumps. A missing client or authentication error cannot establish this protection.

### Profiles and recovery

- Test absent, empty and conflicting DSNs without published credentials. Supply valid recovery files from another installation through both environment variables. Preserve original account, catalog marker and key without recording an import.
- Prepare an API import with distinct data and key. Restart before Apply and check staging removal, original login, catalog and exact key bytes. Exercise accepted Apply, interruption between database swap and key replacement and unfinished cleanup separately. Restart again and verify the journal, database marker, key and restore invocation count show no repeated work.
- With accepted Apply and the server stopped, try listing administrators and resetting a password. Require nonzero exit and instructions to start the server before initialization, migrations or database access. Compare the journal, staged inputs and key byte for byte and independently check the password hash. Log neither password.
- Probe default and explicit writable profiles without settings, clients, environment files or PostgreSQL. Verify the file is saved and removed there without working-directory writes or connections. Repeat with malformed settings.
- Check malformed JSON, missing, empty and wrongly typed fields, zero, equal and out-of-range ports, NUL and passwords containing spaces, quotes, backslashes and URI punctuation. Parse credentials with the driver and internal backup code. Verify exact password handling without printing it, production mode, version, opt-out and unchanged process environment.

### Installed files and updates

Run the built backend with read-only packaged UI markers, SQLite readers and wrappers around real logical tools. Use Unicode and spaces, a symlinked Linux executable and a foreign working directory containing competing resources and settings. Give each fixed-name `databasus` database a private PostgreSQL 17 container with test password and random loopback port. Never create it on the shared server. Ordinary application tests retain `testdb`.

Allocate HTTP through `127.0.0.1:0`. Register cleanup early and restore changed permissions. Wait for startup from the actual child and poll with `testwait.Until`. Verify loopback success, external refusal, busy port failure, root page, static file, nested UI route, version and unknown API route. Preserve settings, profile locations and listener across recovery. Check connection refusal, wrong credentials and malformed profiles with a reachable fallback. Inspect exit status, destination, migrations and sanitized logs.

Use two installations with distinct UI and client markers. Record probes separately from operations without passwords or arguments. With a profile opt-out, create a local PostgreSQL backup and check the first dump marker. Stop, retain the key privately and clear markers. Keep the first installation accessible while starting the second from the same working directory and profile. Verify the new UI, previous account, key and opt-out, a new backup and restoration of the previous backup into an empty database. Check restored contents and exclusive use of the second installation's tools.

### Crash cleanup and profile isolation

Leave distinct files in each temporary directory. Without UI or clients, list only the selected administrators and probe storage without disturbing either directory. By the first HTTP response only the running profile's leftovers should be gone. Redirect the temporary directory and then the data directory to a neighboring profile. Expect startup and both commands to refuse and preserve neighboring logs, key, journal and temporary files. Refuse credential creation through the redirected temporary directory. In `TestServe` use a regular file instead of the directory, expect `failed to clean temp folder` and a successful version response.

### Client execution and temporary files

- Exercise API backup and restoration of known data with PostgreSQL 17, MySQL 8.0, MariaDB 10.6 and MongoDB 7.0. Compare rows or documents. Reuse server source and restore settings. Verify both tools ran for each engine without profile secrets in arguments or environment. Check installed SQLite reader content sent over SSH for both remote Linux architectures.
- Include PostgreSQL 18 mutual TLS. Inspect live password, certificate, key, root certificate and MySQL-family defaults files before executing real clients. Check private directories, owner and 0700/0600 modes on Linux, owner-only Windows access, cleanup on success, error, cancellation and partial creation. Check PostgreSQL connection tests create and remove `pgcreds_*` only in the profile by monitoring both temporary locations. Cover MySQL-family compression probes. In Docker use an isolated system temporary directory and verify live paths, permissions and cleanup for all three engines.
- In `TestPrivateFileAccess` simulate permissions ignored on Unix with 0755 directories and 0644 empty files. Include wrong ownership and inspection failures. Expect no credential bytes, launch or fallback, clean up and check successful private writes. Exercise excess permissions and positive cases on Windows.
- In `TestParentManifest` decrypt a known manifest with separate profile and system locations. Verify contents before cleanup, correct parent per mode, removal after cleanup or decryption error and no fallback when the profile is unavailable. In `TestDesktopProfile` recover a physical PostgreSQL 17 source, create an encrypted full backup and request an incremental. Inspect the decrypted manifest path and contents in a failing `pg_basebackup` wrapper. Repeat with the executable missing. Verify creation and removal of the profile subdirectory in both cases.

### Child environments

In `TestDockerDumpEnvironment` set an explicitly empty operator variable and a file-only sentinel. Confirm the application loads the file version. Run a logical backup through the API. Have the live dump wrapper verify the empty variable is present and the file-only value absent. Record only the outcome and check successful backup.

In `TestInternalDatabase` direct inherited `PGHOSTADDR`, `PGSERVICE` and `PGSERVICEFILE` individually and together to an observed decoy. Run real internal dump and staging restore commands. Check snapshot and restored contents on the selected cluster, no decoy connections, filtered child environments and an unchanged parent. Preserve Docker inheritance. Repeat through the Desktop binary with a valid conflicting service to test driver wiring.

### Inventory, startup and health

Compare engine, version, directory, executable suffix and exclusions against both runtime inventories before files exist. Independently check all three targets, PostgreSQL 12–19 logical commands, Docker physical commands for 17–19 and every shipped MySQL, MariaDB and MongoDB bundle. Run all real Linux version probes. In `TestParseServerVersion` on x64 use an arm tree with a working 8.0 pair and no 5.7. Require architecture-specific refusal of 5.7.44 and retain native checks.

On Linux x64 launch a Linux 386 build with a populated x64 tree. Expect an unsupported target diagnostic, zero probes and no database connections. Do not add a runtime target override.

In `TestBinary` and `TestStartupRecoveryRefusal` start with complete wrappers forwarding to real clients. Cover migration failures, schema compatibility and recovery with working clients. In both modes change one dependency at a time and restore it between cases.

- Remove `pg_restore`, make it unlaunchable and substitute a wrong major. Check name and required major each time. Put a proven working replacement on the search path and verify it remains unused.
- Remove x64 MySQL 5.7 `mysqldump` even without a configured MySQL source. Fail `mysql` execution separately. Check version or failure cause.
- Substitute a different `mariadb-dump` release line. Check both versions.
- Remove `mongorestore` or fail `mongodump --version`. Do not compare tools and server versions.
- Remove the entire bundle. Check the missing bundle diagnostic.
- Remove PostgreSQL 17 `pg_receivewal` in Docker. Verify Desktop succeeds without physical and WAL clients.

For each refusal use a dedicated observed TCP endpoint with a positive control. After child exit check nonzero status, diagnostic, no migrations and zero attempted connections. Combine a newer schema with one broken client and require only the client error. Compare migration histories on an older database with pending migrations. Both modes allow console commands without clients.

Exercise checker, startup and instance health tests. With other dependencies healthy, remove `pg_restore`, `mysql`, `mariadb-dump` and `mongorestore` separately after an initial 200. Expect HTTP 503 with `CLIENT_TOOLS` and `TOOLS_UNUSABLE` without paths or secrets. Count version probes to exclude repeated execution. Modify only test-owned files.

### Native checks

Run the selected suites on Linux x64. From the repository root set `out` to a fresh temporary directory and build both targets and the Windows test programs.

```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go -C backend build -o "$out/databasus-arm64" ./cmd/databasus
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go -C backend build -o "$out/databasus.exe" ./cmd/databasus
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go -C backend build -o "$out/client.exe" ./internal/engines/clienttools/testdata/client_windows.go
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go -C backend test -c -o "$out/clients.exe" ./internal/engines/clienttools
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go -C backend test -c -o "$out/config.exe" ./internal/lib/config
```

Wait for the test runner lock. Follow the [Windows VM procedure](../2026-12-12-portable-tool-processes/tests.md#windows-vm-command) and hold the VM lock through transfer, execution and cleanup. Copy each test binary as `check.exe` to its own guest directory, put `client.exe` beside the client tests, verify hashes and propagate exit status. Use `-test.v -test.count=1` with `-test.run "^(TestNativeClient|TestNativeRestore)$"` and `-test.run ^TestDesktopSettings$` respectively. Require execution without skips. Check Unicode paths, real version execution, missing files, directories, invalid executables, wrong versions, exactly one suffix and logical error names.

Build and run `TestPrivateFileAccess` following the [NTFS procedure](../2026-12-12-portable-recovery-locks/tests.md#run-the-ntfs-tests-on-the-development-vm) with a second account. Verify pre-write refusals.

Keep `TestNativeRestore` in the external client tools test package to exercise production restore code without Linux container fixtures. Install the helper as `pg_restore.exe` under the selected major. Exercise single-thread logical restore. Verify the invocation marker and exact stdin bytes. Return distinctive stderr and a nonzero exit. Check classified errors retain stderr and the suffix-free command. Inspect live credential ACLs and removal. Repeat privacy checks for both MySQL-family clients. Use native executable names on Linux.

## Exclusions

Native Linux arm64 execution, the installed Windows application and vendor clients await the runner and packaging. For intermediate versions sharing client lookup, inventory and version checks supplement boundary round trips. Cover PostgreSQL 16/17, the first available arm64 MySQL line, each MariaDB client family and the shared MongoDB pair. Physical PostgreSQL 18 uses the same lookup as 17 and 19.

Agent process, frontend implementation, Compose and Helm templates, API contract, storage implementations, SSH protocol and installers remain unchanged. Static files, agent download, server startup, recovery and browser tests cover affected integration points. Separate deployments, managed service and filesystem suites would exercise unrelated behavior. Process termination, atomic replacement and archive formats retain existing fault coverage.

## Target verification

The working tree based on `116810b2` passed Linux x64 binary tests with PostgreSQL 17 and bundled clients, including logical restoration for all four engines. Windows x64 VM runs passed `TestDesktopSettings`, `TestNativeClient`, `TestNativeRestore` and `TestPrivateFileAccess` with the native helper and NTFS checks. Vendor clients were not run on Windows. The backend cross-compiled for Windows x64 and Linux arm64. Linux arm64 execution remains unverified.

## Selection

```tests
backend ./internal/lib/config
backend ./internal/lib/privatefiles
backend ./internal/lib/process -run '^TestShortCommand$'
backend ./cmd/databasus
backend ./internal/app
backend ./internal/app/systemhttpapi -run '^TestGetVersion$'
backend ./internal/app/apptest -run '^(TestNew|TestApplicationIsolation|TestSystemAgentDownload|TestDownloadAgentBinary)$'
backend ./internal/lib/httpserver -run '^(TestListen|TestHandleUnknownPath)$'
backend ./internal/engines/clienttools
backend ./internal/engines/postgresql/shared
backend ./internal/engines/postgresql/internaldb
backend ./internal/engines/postgresql/logical -run '^(TestDump|TestRestore|TestDumpVersionMismatch|TestOpenTunnel)$'
backend ./internal/engines/postgresql/logical -run '^TestSource$/^postgres:(12|19)$/^(TestConnection|DetectVersion)$'
backend ./internal/engines/mysql -run '^(TestDump|TestRestore|TestGetClientToolBundles|TestParseClientVersion|TestParseServerVersion)$'
backend ./internal/engines/mariadb -run '^(TestDump|TestRestore|TestGetClientVersionForServer|TestParseClientVersion)$'
backend ./internal/engines/mysqlfamily -run '^(TestCompressionProbe|TestIsCompressionRejection|TestWriteClientConfigFile)$'
backend ./internal/engines/mongodb -run '^(TestDump|TestRestore)$'
backend ./internal/engines/sqlite
backend ./internal/modules/databases -run '^(TestTestDatabaseSettings|TestTestDatabase|TestCreateDatabase|TestUpdateDatabase)$'
backend ./internal/modules/databases/internal/providers/mysql -run '^TestValidate$'
backend ./internal/modules/databases/internal/providers/mariadb -run '^TestValidate$'
backend ./internal/modules/databases/internal/providers/postgresqllogical -run '^TestValidate$'
backend ./internal/modules/databases/internal/providers/postgresqlphysical -run '^TestValidate$'
backend ./internal/modules/backups -run '^(TestCancelLogicalBackup|TestCancelRestore)$'
backend ./internal/modules/backups/internal/physical/backuping -run '^TestParentManifest$'
backend ./internal/modules/backups/internal/pipeline -run '^(TestStreamDumpToStorage|TestRestoreFromStorage|TestBackupRoundTrip)$'
backend ./internal/modules/backups/e2e/postgresql -run '^TestBackupAndRestorePostgresql$/^PostgreSQL_(12|16|17|19)$'
backend ./internal/modules/backups/e2e/mysql -run '^TestBackupAndRestoreMysql$/^MySQL_(5[.]7|8[.]0|26)$'
backend ./internal/modules/backups/e2e/mysql -run '^(TestBackupAndRestoreMysqlOver(Tls|SshTunnel)|TestBackupMysqlToFailingStorage|TestStartMysqlRestoreVersionCheck|TestMysql(ConnectionValues|VersionChange))$'
backend ./internal/modules/backups/e2e/mariadb -run '^TestBackupAndRestoreMariadb$/^MariaDB_(5[.]5|10[.]6|13[.]0)$'
backend ./internal/modules/backups/e2e/mariadb -run '^(TestBackupAndRestoreMariadbOver(Tls|SshTunnel)|TestBackupMariadbToFailingStorage|TestStartMariadbRestoreVersionCheck|TestMariadb(ConnectionValues|VersionChange))$'
backend ./internal/modules/backups/e2e/mongodb -run '^TestBackupAndRestoreMongodb$/^MongoDB_(4[.]2|9[.]0)$'
backend ./internal/modules/backups/e2e/sqlite -run '^TestBackupSqlite$'
backend ./internal/engines/postgresql/physical -run '^(TestStreamBaseBackup|TestReceiveWal|TestOpenTunnel)$'
backend ./internal/engines/postgresql/physical -run '^TestWalTransactionTime$/^postgres:(17|19)$'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg17 -run '^TestRestorePhysicalBackupChain$'
backend ./internal/modules/backups/e2e/postgresqlphysical/pg19 -run '^TestRestorePhysicalBackupChain$'
backend ./internal/modules/instancebackups -run '^(TestApplyInstanceRecovery|TestRecoveredInstallation)$'
backend ./internal/modules/instancebackups/e2e -run '^TestRecoveryCycle$'
backend ./internal/modules/instancebackups/internal/recovery -run '^(TestInterruptedPublication|TestPublishedState|TestUploadPreparation|TestStartupRecovery)$'
suite upgrade
suite e2e-browser
suite scripts
```
