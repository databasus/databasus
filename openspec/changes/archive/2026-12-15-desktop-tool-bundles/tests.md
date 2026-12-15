# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Desktop installation method and API response schema | `./internal/lib/config`, `TestInstallationType` and `TestInstallationTypeContract` in `./internal/app`, `ApplicationStartup.test.tsx` and `suite browser-ui` | On Linux the pacman marker must produce `desktop-x64-pacman` on x64 and fall back to `desktop-arm64-dev` on ARM64. Preserve deb and rpm on both targets. Check the x64 tooltip and the label below the version in both themes. Regenerate the API and check the response pattern against the six package labels and the invalid ARM64 marker. |
| Target inventory export | New `./tools/desktopclients` tests and `./internal/engines/clienttools` | Compare every inventory with engine requirements before installation. Cover the Windows test preparation invocation, target suffixes, unsupported targets and the arm64 exception. Bundled client tests also check the existing Docker inventory. |
| Desktop records, dependency checks and upgrade guide | Dependency tests in `suite scripts` and a direct `mise run verify-deps` | Reject missing targets, conflicting shared releases, malformed hashes, incomplete redistribution references and partially updated builds. With valid records and an empty cache, require success without changes to source files or the Git index. Capture output and check that it confirms local records and files while explicitly excluding archive downloads, remote archive verification and target execution. |
| Downloads, staging, Windows test installation and Linux assembly | `suite scripts` including Windows installer and new assembly tests | Check archives and cache before extraction. Verify that unsafe ZIP entries leave no escaped files, failed staging directories or changes to published bundles. Reject missing or corrupt OpenSSL license materials for Windows MySQL 8.0. Cover unsafe paths, collisions, mid-build failures, wrong architecture, missing libraries and missing notices. Remove a required notice and require the error to name both the component and the notice. With no usable local or remote input, require failure naming the target and component. Verify no compilation, host substitution or changes to originals. |
| Windows MySQL and MariaDB archive alignment | Engine tests and `TestBackupAndRestoreMysql` on a prepared Windows host | Patch alignment can change the executables used in Windows tests. Exercise each client family against the full engine matrix and compare restored MySQL rows against real data. The successful restore case in the MySQL engine test uses a stub. |
| SQLite reader build and placement | `./cmd/sqlite-reader` and assembly tests in `suite scripts` | The Databasus command must run. Every bundle needs two distinct Linux executables with the correct names, architectures and permissions. |
| Relocation and distribution layout | Verification script tests in `suite scripts`, command tests and direct checks on the three targets below | Even a full inventory can fail at startup because of absolute paths, missing server resources or build-host-only dependencies. |
| Build instructions, glossary, architecture and inventory | Check both glossary terms and follow the documented preparation and verification commands on each target | Stale commands or incorrect system requirements can prevent a maintainer from reproducing a working bundle. |

### Upgrade guide and offline checks

After task 4.1, follow `docs/how-to-upgrade-deps.md` without changing pins. For an internal PostgreSQL 17 patch, find all three targets and shared client archives. For an independent shared library update, identify all consuming tools and targets. Record where to find hashes, licenses, source materials and preparation, relocation and restart instructions for each. Any missing step fails the walkthrough even if automated record tests pass.

Run `mise run verify-deps` on isolated copies of the records. Derive a different MariaDB patch from the current release and change just the Windows record. Require a nonzero exit identifying the component, both targets and both releases. Allow documented package revisions of one upstream release. Check the information a maintainer needs without requiring a particular sentence or number of errors. Check shortened MySQL output with matching and mismatched file hashes during relocation.

Require a successful offline check after reordering archives and updating a MongoDB patch across all platforms. Trap Go invocations on both valid and incomplete inputs. Swap an x64 archive URL and checksum into an arm64 record for each engine and reject the architecture mismatch. On both Linux targets substitute the matching client URL and checksum for the PostgreSQL 17 server package and require rejection. For two versions of one URL require both record numbers and versions in either order. The fixtures exercise consistency and diagnostics only. Archive contents, installed libraries and restored data need separate checks. Stage 13 covers installed packages, stage 14 requires native CI results for each target and stage 15 ties those results to the published files.

Check Linux runtime architecture coverage, shared copyright versions and missing or malformed checksums offline. Check package members, required libraries, licenses and resolved paths during assembly and relocation. Rebuild all targets from pinned inputs and compare file hashes, inventories and dependency maps with the reference from before simplification.

Interrupt preparation of the second target and check the reported component against the requested URL. Fail a replacement separately. Verify that every previous output survives. Send the completion report to `/dev/full` after a successful replacement and verify the new output survives and the process succeeds.

Interrupt a response after transferring a nonempty chunk and verify that the error identifies the target and component and leaves no partial archive. Check a valid HTTPS redirect and an HTTPS chain with an HTTP, FTP or credential-bearing intermediate URL. Include an SFTP destination rejected by urllib before the redirect handler runs. Require the error to name the target and component without revealing the destination, password or token. Reject the unsafe destination before contacting it. With no Windows downloads available, record the requested URL and check the matching component in the diagnostic regardless of download order. Install traps for all Windows commands on the host search path.

Compare the offline command inventory with the backend export on all three platforms. Remove both Linux MySQL 8.0 archives and files along with the Windows ZIP record. Require offline rejection naming the missing line.

Remove each private MySQL 26 library together with its record on both Linux architectures. Require a diagnostic naming the affected target and library. Give the same Windows ZIP two valid but conflicting SHA256 values and require the archive name and both line numbers.

Remove both the arm64 `mongorestore` declaration and its file. Check both Linux target names and versions on a partial update with consistent archive filenames and member paths. Check the ELF machine IDs of the two independently named readers in a successful build, then exercise missing and swapped files separately.

On Linux x64, link a Windows PE executable against a fixture DLL with GNU binutils. Verify the discovered import path and reject removal of the local DLL. Combine two vendor ZIPs that supply case variants of a Visual C++ DLL name and require exactly one file from the runtime provider.

### Direct Windows client checks

Use a Windows x64 test host prepared for native tests following `docs/testing.md`. Use a separate clean machine for relocation. Install and verify the aligned archives in a clean test directory. Run these commands in PowerShell.

```powershell
python scripts/windows_clients.py
python scripts/windows_clients.py --check
go -C backend test -count=1 ./internal/engines/clienttools ./internal/engines/mysql ./internal/engines/mariadb
go -C backend test -c -o ..\mysql.test.exe ./internal/modules/backups/e2e/mysql
if ($LASTEXITCODE) { throw "MySQL test build failed" }
.\mysql.test.exe '-test.count=1' '-test.v' '-test.timeout=10m' '-test.run' '^TestBackupAndRestoreMysql$/^MySQL_(5[.]7|8[.]0|8[.]4|9|26)$/^restores_the_rows$'
```

The Windows test application uses the Desktop profile and locates `assets/tools/windows-x64` beside the executable. Build the test at the checkout root. An ordinary `go test` puts the executable in a temporary directory, so connection setup fails before backup starts.

Confirm a successful row comparison in the output for each changed MySQL line. A skipped case or an unmatched filter leaves that line unverified. On Ubuntu this suite exercises only Linux executables.

### Direct target checks during implementation

Run preparation and relocation commands separately from the tests selected for the current host. Transfer the bundle and verifier to a clean system with only the declared prerequisites. Use a regular account, a new path containing spaces and an unrelated working directory. Exclude network downloads, build tree access, installed database tools and library path overrides. Prepare the reference independently of the files under test.

| Target | Required checks |
|---|---|
| Windows x64 | Run 42 logical backup and restore commands including MySQL 5.7. Check executable suffixes, EDB server resources and local DLLs. Removing a required DLL must fail verification even with a system copy present. |
| Linux x64 | Run 42 logical backup and restore commands including MySQL 5.7. On clean Debian-family and RPM-based systems check architecture, actual bundled library paths, PostgreSQL 12, MySQL 26 and byte equality of MongoDB programs with originals. |
| Linux arm64 | Run 40 logical backup and restore commands. Check the arm64 library inventory separately, both SQLite reader architectures and the absence of MySQL 5.7. Repeat Linux checks on a clean arm64 system. |

On each target compare command names, release lines and exact builds with the inventory and verified sources. Cover PostgreSQL 12 through 19, every supported MySQL and MariaDB client line on the target and both MongoDB commands. Check `mongodump` and `mongorestore` individually against the pinned MongoDB Database Tools release using `--version` and hashes from the verified archive. Substitute a different expected release without changing the files. Require the error to identify the command and both versions even on a successful exit. Test unreadable versions separately.

Reject extra physical-only or WAL commands, missing licenses or source materials, changed executables and incomplete startup resources. Compare both SQLite readers with their build outputs.

Initialize a temporary PostgreSQL 17 cluster with password authentication and restricted access to credentials. Start the server on loopback, query its version with the bundled client, write a row and exercise a loadable server module. Stop and restart the server and verify the row. Check cleanup both after success and after an intentional startup failure.

Report OS, architecture, commands, results and gaps separately for native runs, emulation and static checks. A build-host test run alone cannot establish target support.

## Implementation results

Built with `python3 scripts/desktop_tools.py all` and again with `--out temp/simplified`. The two builds produced identical manifests for each target. Compared every file against the other build's manifest (255 Linux x64 files, 248 Linux arm64 files and 1,072 Windows files). Compared with the earlier `temp/reference` build using `diff -qr`. Only the OpenSSL materials and `licenses/SOURCES.txt` changed. The separate Windows test installer assembled all 42 commands from the same cache on Ubuntu. Their hashes matched the reference.

Repeated offline relocation on Linux x64 and emulated arm64 with the independent reference. The Windows comparison covered files and preparation on Linux. Native Windows results below are from before simplification.

Redirecting stdout to `/dev/full` after publication left every replacement intact and returned zero. On copies of the pins, omitting shared libcrypto failed assembly for both Linux targets at libpq. Substituting a source name failed the package metadata check even with a warm cache.

Ran `python3 scripts/desktop_tools.py all --cache temp/cache --out <directory>` twice with `temp/release` and `temp/reference`. For each target `cmp` confirmed identical `verify/manifest.json` files. Relocation used `bundle` from the first build and `verify` from the second.

After including Microsoft terms, repeated `python3 scripts/desktop_tools.py all` with `temp/desktop-tools` and `temp/reference` as output directories. When a download timed out on the last target, all three previous manifests matched saved copies. Downloaded the file from Microsoft, verified its SHA256 and confirmed all three new manifests matched across builds. Automated tests also covered a failure preparing the second target and a rename failure when publishing the second target.

The isolated x64 build used different license texts in the previous and replacement bundles. Comparing SHA256 values for every file including the manifest confirmed preservation of the previous directory after an arm64 download failure and after removing `system_functions.sql` from the input package. Checked mandatory files against `set_input` calls in [PostgreSQL 17.12 initdb.c](https://github.com/postgres/postgres/blob/REL_17_12/src/bin/initdb/initdb.c). Separately confirmed rejection before creating a cache inside a published target, including through a symlink.

Compared the 12 Windows OpenSSL pairs with their entries in `licenses/SOURCES.txt`. MySQL 8.0 ships 3.5.5. MySQL 8.4, 9 and 26 and PostgreSQL 15–19 ship 3.5.9. MySQL 26 also ships 3.5.9 on Linux. The [3.5.5 license](https://github.com/openssl/openssl/blob/openssl-3.5.5/LICENSE.txt) and [3.5.9 license](https://github.com/openssl/openssl/blob/openssl-3.5.9/LICENSE.txt) both matched the shared file byte for byte. Verified each notice against the tagged README for [3.5.5](https://github.com/openssl/openssl/blob/openssl-3.5.5/README.md#copyright) and [3.5.9](https://github.com/openssl/openssl/blob/openssl-3.5.9/README.md#copyright). PostgreSQL 12, 13 and 14 use 1.1.1za, 1.1.1zd and 1.1.1zj respectively. Each points to the shared 1.1.1 license.

On Linux, ran `python3 -B /check/relocate.py "/relocated tools"` as UID 65534 in isolated containers without networking. Only the read-only verification and bundle directories, system dependencies and Python were available. Each successful run checked hashes, loaded paths, client versions and both reader architectures, created a database, wrote a row through PL/pgSQL, restarted PostgreSQL 17, read the row and shut down cleanly.

- All 42 commands passed natively on Debian 12 and Fedora 45 x64. On a separate Debian copy, an unknown server option caused `pg_ctl` startup to fail. The temporary directory was empty afterward.
- All 40 commands passed on Debian 12 arm64 under QEMU 8.2 with binfmt. MySQL 5.7 was absent. There was no native arm64 processor run.
- Preparation verified original file and archive hashes and MongoDB program equality on both architectures. The loader selected MySQL 26 libraries from `lib/private`. A separate build-host test with `patchelf` invokes the system loader for both MySQL 26 programs with two competing OpenSSL pairs. The test skips when `patchelf` is unavailable and ran on this build host. Docker directories stayed unchanged.

SHA256 values and permissions on isolated Docker file copies matched before assembly, after a successful x64 build and after the arm64 download failure. In a separate test the Linux loader selected system `libcrypto.so.3` for local `libssl.so.3`. Verification detected this through the executable's loader listing and passed after configuring the local path.

Checked `iconv.h` and `libintl.h` in eight EDB ZIPs. PostgreSQL 12–17 ships libiconv 1.15 and 18–19 ships 1.19. PostgreSQL 12–18 uses gettext 0.19.8. PostgreSQL 19 reports DLL version `UNKNOWN` and defines `LIBINTL_VERSION` as `0x010000` (gettext 1.0). All four GNU archive links returned HTTP 200. Verified 16 DLL entries in `licenses/SOURCES.txt`. Tests reject either missing PostgreSQL 17 link and an unknown libiconv release.

On a separate clean Windows 11 Pro x64 machine (build 26200, KVM), regular user `bundlecheck` ran `C:\Transfer\python\python.exe -B C:\Transfer\verify\relocate.py "C:\Transfer\relocated tools"` from the user profile. The system had no installed databases, Go or Docker, no source tree access and no outbound internet. Verification confirmed hashes, all 42 commands, both SQLite readers, PL/pgSQL execution and row persistence across a PostgreSQL 17 restart. After moving `libpq.dll` to another directory on PATH, `where` found it but verification exited 1 with the missing bundled DLL path. This run checked PE imports and local DLL hashes.

On a second Windows x64 machine, regular user `pecanLocal` ran `C:\pecan\python\python.exe -B C:\pecan\verify\relocate.py "C:\pecan\relocated tools"`. DLL load events during `--version` confirmed actual paths for the import graphs of all 45 programs, including 42 clients and three server commands. Version, reader, PL/pgSQL and restart checks passed again. In a separate loader test `psql.exe` found `libpq.dll` after moving it to a directory on PATH. Verification rejected the substitution and reported both paths. Restored the file afterward. `desktop.tests.relocate_test.RelocationTest.test_windows_probe_rejects_dll_from_path` reproduced both cases on a Windows copy of the PostgreSQL 17 client with `DESKTOP_TEST_ROOT` pointing to the relocated bundle.

On Windows the PostgreSQL server inherited the `pg_ctl` output pipe, blocking reads until server shutdown. `test_returns_after_controller_exit_when_server_inherits_output` reproduced the fault. Redirecting output to a temporary file fixed the test and direct checks on all three platforms. On a Linux x64 test copy, substituting MySQL 8.0.46 for 8.4 made `clients --check` reject the client and identify both versions.

### Native Windows client tests

Installed clients on prepared Windows x64 with `scripts/windows_clients.py --cache <ZIP directory>`. The `--check` run confirmed the installed files matched pinned archives. Go 1.27.5 and clients ran on Windows with test servers in Docker inside WSL. All three packages in the command above passed (`clienttools`, `mysql` and `mariadb`). Before the successful run, restored a corrupt MySQL 9 test image layer from the same pinned image and compared the `mysqld` SHA256 against the Ubuntu copy.

Running `mysql.test.exe` from the checkout root passed all five `restores_the_rows` scenarios for MySQL 5.7, 8.0, 8.4, 9 and 26. Each operation logged the corresponding `mysql.exe` under `assets/tools/windows-x64`. Restored rows matched for refreshed clients 8.4.13.1, 9.7.4.1 and 26.10.0.1.

### Dependency release dates

Reviewed on December 14, 2026 using [Check release dates](../../../../docs/how-to-upgrade-deps.md#check-release-dates). Applied the common waiting period of 14 full days to coordinated packages. Where the publisher provides a calendar date only, the first eligible installation date includes one extra day as a precaution. Windows dates refer to releases rather than ZIP modification times.

| Windows x64 archive and source | Released | Eligible from |
| --- | --- | --- |
| [MariaDB 12.3.4](https://mariadb.com/docs/release-notes/community-server/12.3/12.3.4) | 2026-11-16 | 2026-12-01 |
| [MySQL 8.4.13.1](https://dev.mysql.com/doc/relnotes/mysql/8.4/en/news-8-4-13-1.html) | 2026-11-24 | 2026-12-09 |
| [MySQL 9.7.4.1](https://dev.mysql.com/doc/relnotes/mysql/9.7/en/news-9-7-4-1.html) | 2026-11-24 | 2026-12-09 |
| [MySQL 26.10.0.1](https://dev.mysql.com/doc/relnotes/mysql/26.10/en/news-26-10-0-1.html) | 2026-11-24 | 2026-12-09 |

All four updates match Linux client releases. [MariaDB 13.0.2](https://mariadb.com/docs/release-notes/community-server/13.0/13.0.2), which supplies Microsoft Visual C++ Runtime 14.44.35211.0, was released on September 15 and became eligible on September 30. Checked all three DLL versions and included the [Microsoft Runtime 2015–2022 terms](https://visualstudio.microsoft.com/vs2022-cruntime/) and a link to the [redistribution list](https://learn.microsoft.com/en-us/visualstudio/releases/2022/redistribution#visual-c-runtime-files).

On December 15, 2026, checked [Community 2022 terms](https://visualstudio.microsoft.com/license-terms/vs2022-ga-community/) sections 1 and 4 and the official [WinGet manifest](https://github.com/microsoft/winget-pkgs/blob/master/manifests/m/Microsoft/VCRedist/2015%2B/x64/14.44.35211.0/Microsoft.VCRedist.2015%2B.x64.installer.yaml). The SHA256 of Microsoft's `VC_redist.x64.exe` matched `cc0ff0eb1dc3f5188ae6300faef32bf5beeba4bdd6e8e445a9184072096b713b`. Extracted the x64 runtime cabinets with `cabextract`. All 16 copies each of `msvcp140.dll`, `vcruntime140.dll` and `vcruntime140_1.dll` in the Windows bundle matched Microsoft's corresponding files byte for byte. This verifies file identity. Confirm the publisher's license and recipient agreement process before distribution. The offline test covered the relocated bundle only. Full NSIS installation remains part of the installer stage.

For each Debian package in [desktop.json](../../../../tools/dependencies/desktop.json), verified SHA256 before using the file's SHA1 as a [Debian Snapshot](https://snapshot.debian.org/) lookup key. Links identify the exact file's `first_seen` field. Used the first appearance per architecture and the later of the two dates. A dash means the architecture does not require the package. For libpq5, used the publication date of both builds in the PGDG directory.

| Package | Version | amd64 | arm64 | Eligible from |
| --- | --- | --- | --- | --- |
| base-files | 12.4+deb12u15 | [2026-07-05](https://snapshot.debian.org/mr/file/9127e8b37cee2d2f4be081488fc45c1aa155efb7/info) | [2026-07-05](https://snapshot.debian.org/mr/file/1ff1816aad9e6b12619d3c8cfcfbfd139a3ee7c3/info) | 2026-07-20 |
| libbsd0 | 0.11.7-2 | [2023-01-29](https://snapshot.debian.org/mr/file/2ca1a6d76af4e7577fe50aed21e97ce95c61cefd/info) | [2023-01-31](https://snapshot.debian.org/mr/file/6269804c869b6fa5ad01b9a604fb7807714b9340/info) | 2023-02-15 |
| libedit2 | 3.1-20221030-2 | [2022-11-24](https://snapshot.debian.org/mr/file/7a810b1f6c6606e8454e96f650062ed29d1bf254/info) | [2022-11-24](https://snapshot.debian.org/mr/file/261b0fb5a90bbca1e7909ef3356065abb237b819/info) | 2022-12-09 |
| libffi8 | 3.4.4-1 | [2022-10-24](https://snapshot.debian.org/mr/file/5c772838b9fabdbf5f503bd83ce9bb7fe1b4f2da/info) | [2022-10-24](https://snapshot.debian.org/mr/file/a5ce35162ad4207f87b4b53308be802395af31e5/info) | 2022-11-08 |
| libgmp10 | 2:6.2.1+dfsg1-1.1 | [2022-10-08](https://snapshot.debian.org/mr/file/58624c62e76d2df27df02a8d2e52b6dec463ae53/info) | [2022-10-08](https://snapshot.debian.org/mr/file/fe0509224b72cf840eb6594ad79df3956859cf56/info) | 2022-10-23 |
| libgnutls30 | 3.7.9-2+deb12u7 | [2026-05-19](https://snapshot.debian.org/mr/file/0ea1e5567b4b100f4155cffae24e6ff41021ea2c/info) | [2026-05-19](https://snapshot.debian.org/mr/file/112239069796c34df5eb51c550a0ce2aeef674fb/info) | 2026-06-03 |
| libhogweed6 | 3.8.1-2 | [2022-08-12](https://snapshot.debian.org/mr/file/d6d728ee37e5ed959f24ea6f04fd5d9340172f43/info) | [2022-08-12](https://snapshot.debian.org/mr/file/42ac51c7109ebc7647ba80f89f124f42912fcf16/info) | 2022-08-27 |
| libicu72 | 72.1-3+deb12u1 | [2025-06-26](https://snapshot.debian.org/mr/file/33fdfc4e0715648c57182b80bcaf0254a0372776/info) | [2025-06-26](https://snapshot.debian.org/mr/file/dae8ca6a0b69055b8f718e59b71269c992d14c1c/info) | 2025-07-11 |
| libidn2-0 | 2.3.3-1+b1 | [2022-08-29](https://snapshot.debian.org/mr/file/ddabb4ff5aaf45a96aaf4c1de44ba60891e0caf0/info) | [2022-08-29](https://snapshot.debian.org/mr/file/50ec83fa6fd781a0e361a1f9968084e7954377a1/info) | 2022-09-13 |
| libldap-2.5-0 | 2.5.13+dfsg-5 | [2023-02-08](https://snapshot.debian.org/mr/file/b7837c3a177a951bb43644b0e43db78565dcf500/info) | [2023-02-08](https://snapshot.debian.org/mr/file/738f107432409c1362f431734b810ddbea1b913d/info) | 2023-02-23 |
| liblz4-1 | 1.9.4-1 | [2022-08-29](https://snapshot.debian.org/mr/file/e4516219fe705e1e31e39903e9d3b64c418576a4/info) | [2022-08-29](https://snapshot.debian.org/mr/file/36dc27bd9d4dffe3e1ee1e4b12d003ace0b42c97/info) | 2022-09-13 |
| liblzma5 | 5.4.1-1+deb12u2 | [2026-09-17](https://snapshot.debian.org/mr/file/4ca1ab3d93562d042e76186b20476ceded4446a7/info) | [2026-09-17](https://snapshot.debian.org/mr/file/2c2faccca2b28446514551cb6da5fb9ebe859fea/info) | 2026-10-02 |
| libmd0 | 1.0.4-2 | [2022-07-10](https://snapshot.debian.org/mr/file/d801416d4156f8515f18a204e837f62e14cf8aea/info) | [2022-07-10](https://snapshot.debian.org/mr/file/6f4abbf965c0677de445dd5c137c213fd85ce990/info) | 2022-07-25 |
| libncurses5 | 6.4-4 | [2023-05-07](https://snapshot.debian.org/mr/file/a1f2f79e2120547d89878541c199f1452c47b3b6/info) | — | 2023-05-22 |
| libncurses6 | 6.4-4 | [2023-05-07](https://snapshot.debian.org/mr/file/35fbf9e09df2f05b02e77e6caa18f6b0735e3dc4/info) | [2023-05-07](https://snapshot.debian.org/mr/file/276f6a9722369bed27835f1369b53a8b1ad7f941/info) | 2023-05-22 |
| libnettle8 | 3.8.1-2 | [2022-08-12](https://snapshot.debian.org/mr/file/cadc659f22252400327a80217f2dabd1620d1ed4/info) | [2022-08-12](https://snapshot.debian.org/mr/file/9ebb3a232cb660c8c5f097c54794f1f97200b3a1/info) | 2022-08-27 |
| libp11-kit0 | 0.24.1-2 | [2022-12-28](https://snapshot.debian.org/mr/file/21e2cf83ac8a61d200fd829e4439542065c64c75/info) | [2022-12-28](https://snapshot.debian.org/mr/file/d7b5c91a1e9480139cbfd8c85d9e0b0d42716c7b/info) | 2023-01-12 |
| libpq5 | 19.0-2.pgdg12+1 | [2026-11-20](https://apt.postgresql.org/pub/repos/apt/pool/main/p/postgresql-19/) | [2026-11-20](https://apt.postgresql.org/pub/repos/apt/pool/main/p/postgresql-19/) | 2026-12-05 |
| libreadline8 | 8.2-1.3 | [2023-01-14](https://snapshot.debian.org/mr/file/016feb55a9bd787126c3cf689ad1608d9b6498d6/info) | [2023-01-14](https://snapshot.debian.org/mr/file/31c5fa1b10cdef70b5a170bbe192f3c1a05c350a/info) | 2023-01-29 |
| libsasl2-2 | 2.1.28+dfsg-10+deb12u1 | [2026-10-30](https://snapshot.debian.org/mr/file/0668bbbf6e02a2e644fcd50f8d2482f682aeb4c3/info) | [2026-10-30](https://snapshot.debian.org/mr/file/4d831878d3448650a153d4e21fddbb23266b21ff/info) | 2026-11-14 |
| libssl3 | 3.0.22-1~deb12u2 | [2026-10-26](https://snapshot.debian.org/mr/file/9646c07cf15db75bb019e7aa9bdfda2961f9addf/info) | [2026-10-26](https://snapshot.debian.org/mr/file/3ab5134060ac0cccd08cc0a28c12cf68ad0c48a7/info) | 2026-11-10 |
| libtasn1-6 | 4.19.0-2+deb12u1 | [2025-02-10](https://snapshot.debian.org/mr/file/768a3e999faf3da11c3fea6b689f3bfb53e26a64/info) | [2025-02-10](https://snapshot.debian.org/mr/file/4909b2ff94f35afc83f2f0b31bee6fb9a2386212/info) | 2025-02-25 |
| libtinfo5 | 6.4-4 | [2023-05-07](https://snapshot.debian.org/mr/file/24ca0597b4367dc12560a1f0a5c6de9b15a14691/info) | — | 2023-05-22 |
| libtinfo6 | 6.4-4 | [2023-05-07](https://snapshot.debian.org/mr/file/781ec9adada247b594f581c6e6d542082ecddf1f/info) | [2023-05-07](https://snapshot.debian.org/mr/file/73d31c976d99f21afbcd578bdd704528d6c23cca/info) | 2023-05-22 |
| libunistring2 | 1.0-2 | [2022-10-03](https://snapshot.debian.org/mr/file/3501cf357f2645dcc62a6d6a2378026dbcf0496e/info) | [2022-10-03](https://snapshot.debian.org/mr/file/47ab27e7e4beff922211ba202c5470b1059e31e9/info) | 2022-10-18 |
| libxml2 | 2.9.14+dfsg-1.3~deb12u4 | [2025-08-29](https://snapshot.debian.org/mr/file/73d9b287566e6cde666e7edbea1771e0d01246ac/info) | [2025-08-29](https://snapshot.debian.org/mr/file/ddc453d3671198080075ac745e871594a201278d/info) | 2025-09-13 |
| libzstd1 | 1.5.4+dfsg2-5+deb12u1 | [2026-11-27](https://snapshot.debian.org/mr/file/a38a399a2ce846166b1a709c1ed24295a3a42aad/info) | [2026-11-27](https://snapshot.debian.org/mr/file/e41957e97defb033abc944956bb1e14b1d93dc9f/info) | 2026-12-12 |
| zlib1g | 1:1.2.13.dfsg-1+deb12u1 | [2026-11-29](https://snapshot.debian.org/mr/file/85ccc24d8a6c93f039e3a91ac658f3154143c7b2/info) | [2026-11-29](https://snapshot.debian.org/mr/file/2e1d055334bff0bfe3f90ff1174d8565e38ac0f9/info) | 2026-12-14 |

No waiting period exceptions were needed. The last package to qualify was zlib1g. The December 14 PGDG build `19.0-2~20261214.1415.g0badbb5eb3d.pgdg12+1` was a prerelease still within its waiting period and was excluded. MySQL 27.1.0 from December 11 was marked Early Access and fell outside the selected lines. No deferred patches were identified for the four Windows lines under review.

### Upgrade guide walkthroughs

1. For a PostgreSQL 17 patch the Desktop tool bundles section of `docs/how-to-upgrade-deps.md` identified two PGDG pairs in `tools/dependencies/clients.json` (server and clients for x64 and arm) and one EDB ZIP in `windows-clients.txt`. Verify archive and file SHA256 values, release and build family. `scripts/desktop/linux.py` and `notices.py` identify server and client copyright files, EDB licenses and source links. Check all three targets.
2. For a separate shared OpenSSL update the `libssl3` entry in `tools/dependencies/desktop.json` specifies both files, source package, repository, version and per-architecture SHA256 values. The builder derives the archive URL, copyright path and source link. The `lib/libssl.so.3` and `lib/libcrypto.so.3` paths in `verify/manifest.json` identify consumers including libpq, PostgreSQL 17 and SQL clients. Check both Linux architectures. MySQL 26 has its own pair in `lib/private`. Windows ZIPs supply their own libraries.

In both cases Check release dates sets the waiting period. After checking sources and running `mise run verify-deps`, the link to `scripts/desktop/README.md` covers preparation, independent relocation verification and reading the persisted row after restart on each affected platform.

## Exclusions

- Docker upgrade, image-based end-to-end and lifecycle tests cover other deliverables. The image and Dockerfile remain unchanged. The installation label is covered by the frontend and browser UI tests.
- Backup orchestration, SSH transport, the SQLite reader protocol and installed application restores follow existing paths. Use the existing SQLite reader command tests and verify distributed file contents. Installed application end-to-end testing belongs to stage 13.
- Full PostgreSQL and MongoDB server matrices add no coverage with unchanged client releases and engine logic. Run every shipped tool directly. The only included server is PostgreSQL 17. If a client release changes during implementation, include the corresponding engine matrix before the final run.
- Linux arm64 has no MySQL 5.7 client. Platform rules also exclude unavailable test server images. Keep version parsing and inventory tests.
- Run the repository script suite on Linux under existing platform rules. Check Windows tool installation and the relocated Desktop tool bundle separately. Local test execution does not prepare other targets.

## Selection

```tests
suite scripts
backend ./internal/lib/config
backend ./internal/app -run '^TestInstallationType(Contract)?$'
frontend src/app/ui/ApplicationStartup.test.tsx
suite browser-ui
backend ./tools/desktopclients
backend ./internal/engines/clienttools
backend ./cmd/sqlite-reader
backend ./internal/engines/mysql
backend ./internal/engines/mariadb
backend ./internal/modules/backups/e2e/mysql -run '^TestBackupAndRestoreMysql$/^MySQL_(5[.]7|8[.]0|8[.]4|9|26)$/^restores_the_rows$'
```
