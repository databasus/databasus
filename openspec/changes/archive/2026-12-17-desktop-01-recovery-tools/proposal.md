# Proposal

## Why

The offline kit lacks pg_resetwal for emergency recovery. The team trusts reviewed repository tools after acquisition. Rechecking their bytes at every copy adds work and duplicates release records.

## What Changes

- Ship pg_resetwal only with the matching PostgreSQL 17 server. Preserve the existing client inventory.
- Have the person or agent updating database tools download and verify fresh and cached inputs. Update the tracked tools manually. Defer third-party licenses and notices to a separate change before distribution. Use the shared client update procedure for MariaDB and remove its dedicated script and wrapper. Remove local tool hashes and substitution tests from Desktop, Windows setup and shared client checks. Remove file inventories, executable scans and Windows installer `--check`. Let build operations and real launches report failures.
- Remove Desktop from `verify-deps`. Keep unrelated CI checks. Use `mise run desktop:build` locally and in release CI for all three targets. Remove the standalone relocation checker, its tests and reference outputs.
- Start from the committed tool builder. Use the numbered series in order. All baseline references use `21bf0ccd`.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `client-tool-bundles` — Ship the internal server's reset utility and build the tool bundles without a separate verification step.
- `dependency-maintenance` — Trust checked-in programs and libraries during offline verification.

## Impact

Change baseline: ea796bd18e47f494a77ea94fed382aec63f8ac60

Owned paths:
- .agents/skills/client-tool-bundles/SKILL.md
- .github/workflows/ci-release.yml
- assets/desktop/arm/SHA256SUMS
- assets/desktop/arm/licenses/OpenSSL-3.5.9-LICENSE.txt
- assets/desktop/arm/licenses/OpenSSL-3.5.9-NOTICE.txt
- assets/desktop/arm/licenses/SOURCES.txt
- assets/desktop/arm/licenses/base-files/copyright
- assets/desktop/arm/licenses/common-licenses/Apache-2.0
- assets/desktop/arm/licenses/common-licenses/Artistic
- assets/desktop/arm/licenses/common-licenses/BSD
- assets/desktop/arm/licenses/common-licenses/CC0-1.0
- assets/desktop/arm/licenses/common-licenses/GFDL-1.2
- assets/desktop/arm/licenses/common-licenses/GFDL-1.3
- assets/desktop/arm/licenses/common-licenses/GPL-1
- assets/desktop/arm/licenses/common-licenses/GPL-2
- assets/desktop/arm/licenses/common-licenses/GPL-3
- assets/desktop/arm/licenses/common-licenses/LGPL-2
- assets/desktop/arm/licenses/common-licenses/LGPL-2.1
- assets/desktop/arm/licenses/common-licenses/LGPL-3
- assets/desktop/arm/licenses/common-licenses/MPL-1.1
- assets/desktop/arm/licenses/common-licenses/MPL-2.0
- assets/desktop/arm/licenses/libbsd0/copyright
- assets/desktop/arm/licenses/libedit2/copyright
- assets/desktop/arm/licenses/libffi8/copyright
- assets/desktop/arm/licenses/libgmp10/copyright
- assets/desktop/arm/licenses/libgnutls30/copyright
- assets/desktop/arm/licenses/libhogweed6/copyright
- assets/desktop/arm/licenses/libicu72/copyright
- assets/desktop/arm/licenses/libidn2-0/copyright
- assets/desktop/arm/licenses/libldap-2.5-0/copyright
- assets/desktop/arm/licenses/liblz4-1/copyright
- assets/desktop/arm/licenses/liblzma5/copyright
- assets/desktop/arm/licenses/libmd0/copyright
- assets/desktop/arm/licenses/libncurses6/copyright
- assets/desktop/arm/licenses/libnettle8/copyright
- assets/desktop/arm/licenses/libp11-kit0/copyright
- assets/desktop/arm/licenses/libpq5/copyright
- assets/desktop/arm/licenses/libreadline8/copyright
- assets/desktop/arm/licenses/libsasl2-2/copyright
- assets/desktop/arm/licenses/libssl3/copyright
- assets/desktop/arm/licenses/libtasn1-6/copyright
- assets/desktop/arm/licenses/libtinfo6/copyright
- assets/desktop/arm/licenses/libunistring2/copyright
- assets/desktop/arm/licenses/libxml2/copyright
- assets/desktop/arm/licenses/libzstd1/copyright
- assets/desktop/arm/licenses/mariadb-10.6/COPYING
- assets/desktop/arm/licenses/mariadb-10.6/CREDITS
- assets/desktop/arm/licenses/mariadb-10.6/THIRDPARTY
- assets/desktop/arm/licenses/mariadb-12.3/COPYING
- assets/desktop/arm/licenses/mariadb-12.3/CREDITS
- assets/desktop/arm/licenses/mariadb-12.3/THIRDPARTY
- assets/desktop/arm/licenses/mariadb-13.0/COPYING
- assets/desktop/arm/licenses/mariadb-13.0/CREDITS
- assets/desktop/arm/licenses/mariadb-13.0/THIRDPARTY
- assets/desktop/arm/licenses/mongodb/LICENSE.md
- assets/desktop/arm/licenses/mongodb/THIRD-PARTY-NOTICES
- assets/desktop/arm/licenses/mysql-26/LICENSE
- assets/desktop/arm/licenses/mysql-8.0/LICENSE
- assets/desktop/arm/licenses/mysql-8.4/LICENSE
- assets/desktop/arm/licenses/mysql-9/LICENSE
- assets/desktop/arm/licenses/postgresql-12/copyright
- assets/desktop/arm/licenses/postgresql-13/copyright
- assets/desktop/arm/licenses/postgresql-14/copyright
- assets/desktop/arm/licenses/postgresql-15/copyright
- assets/desktop/arm/licenses/postgresql-16/copyright
- assets/desktop/arm/licenses/postgresql-17/copyright
- assets/desktop/arm/licenses/postgresql-17/server-copyright
- assets/desktop/arm/licenses/postgresql-18/copyright
- assets/desktop/arm/licenses/postgresql-19/copyright
- assets/desktop/arm/licenses/zlib1g/copyright
- assets/desktop/arm/tools/postgresql/postgresql-17/lib/postgresql/17/bin/pg_resetwal
- assets/desktop/windows-x64/SHA256SUMS
- assets/desktop/windows-x64/licenses/OpenSSL-3.5.5-NOTICE.txt
- assets/desktop/windows-x64/licenses/OpenSSL-3.5.9-LICENSE.txt
- assets/desktop/windows-x64/licenses/OpenSSL-3.5.9-NOTICE.txt
- assets/desktop/windows-x64/licenses/SOURCES.txt
- assets/desktop/windows-x64/licenses/mariadb-10.6/COPYING
- assets/desktop/windows-x64/licenses/mariadb-10.6/CREDITS
- assets/desktop/windows-x64/licenses/mariadb-10.6/THIRDPARTY
- assets/desktop/windows-x64/licenses/mariadb-12.3/COPYING
- assets/desktop/windows-x64/licenses/mariadb-12.3/CREDITS
- assets/desktop/windows-x64/licenses/mariadb-12.3/THIRDPARTY
- assets/desktop/windows-x64/licenses/mariadb-13.0/COPYING
- assets/desktop/windows-x64/licenses/mariadb-13.0/CREDITS
- assets/desktop/windows-x64/licenses/mariadb-13.0/THIRDPARTY
- assets/desktop/windows-x64/licenses/mongodb/LICENSE.md
- assets/desktop/windows-x64/licenses/mongodb/THIRD-PARTY-NOTICES
- assets/desktop/windows-x64/licenses/mysql-26/LICENSE
- assets/desktop/windows-x64/licenses/mysql-5.7/LICENSE
- assets/desktop/windows-x64/licenses/mysql-8.0/LICENSE
- assets/desktop/windows-x64/licenses/mysql-8.4/LICENSE
- assets/desktop/windows-x64/licenses/mysql-9/LICENSE
- assets/desktop/windows-x64/licenses/openssl-1.1.1-LICENSE
- assets/desktop/windows-x64/licenses/postgresql-12/copyright
- assets/desktop/windows-x64/licenses/postgresql-13/copyright
- assets/desktop/windows-x64/licenses/postgresql-14/commandlinetools_3rd_party_licenses.txt
- assets/desktop/windows-x64/licenses/postgresql-14/server_license.txt
- assets/desktop/windows-x64/licenses/postgresql-15/commandlinetools_3rd_party_licenses.txt
- assets/desktop/windows-x64/licenses/postgresql-15/server_license.txt
- assets/desktop/windows-x64/licenses/postgresql-16/commandlinetools_3rd_party_licenses.txt
- assets/desktop/windows-x64/licenses/postgresql-16/server_license.txt
- assets/desktop/windows-x64/licenses/postgresql-17/commandlinetools_3rd_party_licenses.txt
- assets/desktop/windows-x64/licenses/postgresql-17/server_license.txt
- assets/desktop/windows-x64/licenses/postgresql-18/commandlinetools_3rd_party_licenses.txt
- assets/desktop/windows-x64/licenses/postgresql-18/server_license.txt
- assets/desktop/windows-x64/licenses/postgresql-19/commandlinetools_3rd_party_licenses.txt
- assets/desktop/windows-x64/licenses/postgresql-19/server_license.txt
- assets/desktop/windows-x64/licenses/visual-cpp-LICENSE.docx
- assets/desktop/windows-x64/licenses/visual-cpp-NOTICE.txt
- assets/desktop/windows-x64/licenses/winpthreads-LICENSE
- assets/desktop/windows-x64/tools/postgresql/postgresql-17/bin/pg_resetwal.exe
- assets/desktop/x64/SHA256SUMS
- assets/desktop/x64/licenses/OpenSSL-3.5.9-LICENSE.txt
- assets/desktop/x64/licenses/OpenSSL-3.5.9-NOTICE.txt
- assets/desktop/x64/licenses/SOURCES.txt
- assets/desktop/x64/licenses/base-files/copyright
- assets/desktop/x64/licenses/common-licenses/Apache-2.0
- assets/desktop/x64/licenses/common-licenses/Artistic
- assets/desktop/x64/licenses/common-licenses/BSD
- assets/desktop/x64/licenses/common-licenses/CC0-1.0
- assets/desktop/x64/licenses/common-licenses/GFDL-1.2
- assets/desktop/x64/licenses/common-licenses/GFDL-1.3
- assets/desktop/x64/licenses/common-licenses/GPL-1
- assets/desktop/x64/licenses/common-licenses/GPL-2
- assets/desktop/x64/licenses/common-licenses/GPL-3
- assets/desktop/x64/licenses/common-licenses/LGPL-2
- assets/desktop/x64/licenses/common-licenses/LGPL-2.1
- assets/desktop/x64/licenses/common-licenses/LGPL-3
- assets/desktop/x64/licenses/common-licenses/MPL-1.1
- assets/desktop/x64/licenses/common-licenses/MPL-2.0
- assets/desktop/x64/licenses/libbsd0/copyright
- assets/desktop/x64/licenses/libedit2/copyright
- assets/desktop/x64/licenses/libffi8/copyright
- assets/desktop/x64/licenses/libgmp10/copyright
- assets/desktop/x64/licenses/libgnutls30/copyright
- assets/desktop/x64/licenses/libhogweed6/copyright
- assets/desktop/x64/licenses/libicu72/copyright
- assets/desktop/x64/licenses/libidn2-0/copyright
- assets/desktop/x64/licenses/libldap-2.5-0/copyright
- assets/desktop/x64/licenses/liblz4-1/copyright
- assets/desktop/x64/licenses/liblzma5/copyright
- assets/desktop/x64/licenses/libmd0/copyright
- assets/desktop/x64/licenses/libncurses5/copyright
- assets/desktop/x64/licenses/libncurses6/copyright
- assets/desktop/x64/licenses/libnettle8/copyright
- assets/desktop/x64/licenses/libp11-kit0/copyright
- assets/desktop/x64/licenses/libpq5/copyright
- assets/desktop/x64/licenses/libreadline8/copyright
- assets/desktop/x64/licenses/libsasl2-2/copyright
- assets/desktop/x64/licenses/libssl3/copyright
- assets/desktop/x64/licenses/libtasn1-6/copyright
- assets/desktop/x64/licenses/libtinfo5/copyright
- assets/desktop/x64/licenses/libtinfo6/copyright
- assets/desktop/x64/licenses/libunistring2/copyright
- assets/desktop/x64/licenses/libxml2/copyright
- assets/desktop/x64/licenses/libzstd1/copyright
- assets/desktop/x64/licenses/mariadb-10.6/COPYING
- assets/desktop/x64/licenses/mariadb-10.6/CREDITS
- assets/desktop/x64/licenses/mariadb-10.6/THIRDPARTY
- assets/desktop/x64/licenses/mariadb-12.3/COPYING
- assets/desktop/x64/licenses/mariadb-12.3/CREDITS
- assets/desktop/x64/licenses/mariadb-12.3/THIRDPARTY
- assets/desktop/x64/licenses/mariadb-13.0/COPYING
- assets/desktop/x64/licenses/mariadb-13.0/CREDITS
- assets/desktop/x64/licenses/mariadb-13.0/THIRDPARTY
- assets/desktop/x64/licenses/mongodb/LICENSE.md
- assets/desktop/x64/licenses/mongodb/THIRD-PARTY-NOTICES
- assets/desktop/x64/licenses/mysql-26/LICENSE
- assets/desktop/x64/licenses/mysql-5.7/LICENSE
- assets/desktop/x64/licenses/mysql-8.0/LICENSE
- assets/desktop/x64/licenses/mysql-8.4/LICENSE
- assets/desktop/x64/licenses/mysql-9/LICENSE
- assets/desktop/x64/licenses/postgresql-12/copyright
- assets/desktop/x64/licenses/postgresql-13/copyright
- assets/desktop/x64/licenses/postgresql-14/copyright
- assets/desktop/x64/licenses/postgresql-15/copyright
- assets/desktop/x64/licenses/postgresql-16/copyright
- assets/desktop/x64/licenses/postgresql-17/copyright
- assets/desktop/x64/licenses/postgresql-17/server-copyright
- assets/desktop/x64/licenses/postgresql-18/copyright
- assets/desktop/x64/licenses/postgresql-19/copyright
- assets/desktop/x64/licenses/zlib1g/copyright
- assets/desktop/x64/tools/postgresql/postgresql-17/lib/postgresql/17/bin/pg_resetwal
- assets/tools/README.md
- backend/internal/engines/mongodb/version.go
- backend/tools/desktopclients/main.go
- docs/architecture.md
- docs/glossary.md
- docs/how-to-upgrade-deps.md
- docs/testing.md
- mise.toml
- scripts/dependencies/client_bundles.py
- scripts/dependencies/desktop.py
- scripts/dependencies/desktop_files.py
- scripts/dependencies/tests/dependency_verification_test.py
- scripts/dependencies/tests/refresh_mariadb_bundle_test.py
- scripts/desktop/README.md
- scripts/desktop/clients.py
- scripts/desktop/inputs.py
- scripts/desktop/inventory.py
- scripts/desktop/linux.py
- scripts/desktop/notices.py
- scripts/desktop/relocate.py
- scripts/desktop/tests/desktop_tools_test.py
- scripts/desktop/tests/inputs_test.py
- scripts/desktop/tests/inventory_test.py
- scripts/desktop/tests/postgres.py
- scripts/desktop/tests/relocate_test.py
- scripts/desktop/tests/windows_test.py
- scripts/desktop/windows.py
- scripts/desktop_tools.py
- scripts/environment/tests/development_commands_test.py
- scripts/environment/tests/native_runner_clients_test.py
- scripts/refresh_mariadb_bundle.py
- scripts/verify_dependencies.py
- scripts/windows_clients.py
- tools/dependencies/desktop.json
- tools/refresh-mariadb-bundle.sh

**BREAKING** Replace the builder's target argument and `--refresh`, `--cache` and `--out` flags with one build for all targets. Remove automated extraction and package record checks. The builder uses the backend command list and committed binaries. Keep the output layout. Move essential instructions from the scripts README to the client and dependency guides.

Remove tracked Desktop licenses, license records, notice generation and its tests. The development bundle omits the licenses directory. Remove SHA256SUMS, program_sha256, the duplicate commands snapshot in desktop.json and the entire verify/ directory. The desktopclients command lists required clients only. Remove its --check mode. Windows setup leaves existing installations alone. The MariaDB refresh command and its Python entry point are removed. Docker continues to consume the committed clients. Follow root `AGENTS.md` and `backend/AGENTS.md`.

Budget: 166 implementation, 76 test and 122 guidance lines. Cap at 500 additions.

Size rationale: The builder and Windows installer share client selection and copying. Further cuts would lose rollback or the single backend command list. Tests cover failure isolation and Windows installation. The guides explain who verifies downloads and what the build checks.

**Out of scope**
- Distribution of Desktop binaries. A separate change must supply required licenses, notices and source access first.
- Website changes. The security page still describes the removed client hash and permission checks.
- Running a reset, new database versions, Docker image or binary changes.

## Series

Start from the committed repository and implement one numbered change at a time. Each step builds on the previous result. No draft launcher or previous verification result is an input. Keep review policy and shared lint and format tasks separate.

| Step | Deliverable | Implementation | Tests |
|---|---|---:|---:|
| 01 | pg_resetwal, offline build and manual dependency updates | 166 | 76 |
| 02 | Verified application package | 190 | 50 |
| 03 | Private profile and port selection | 170 | 80 |
| 04 | Local PostgreSQL process | 240 | 110 |
| 05 | Managed backend and channel lifetime | 255 | 105 |
| 06 | First setup and safe reopen | 165 | 90 |
| 07 | Usable Linux window and tray | 265 | 155 |
| 08 | Databasus recovery on reopen | 65 | 105 |
| 09 | Automatic WAL recovery | 205 | 125 |
| 10 | Windows integration | 205 | 75 |
| 11 | Offline scheduled restore journey | 0 | 170 |

These are planning estimates, not quotas. Count additions including untracked source when reviewing each step. Extend the same disposable installation and packaged journeys as features land. Delete transitional fixtures when a real journey covers their distinct outcomes.

Run application journeys on Linux x64 only unless separately authorized. Step 01 builds all targets without running the binaries. Cross-builds cannot establish runtime support.
