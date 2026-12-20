# Tasks

## 1. Ship pg_resetwal with the internal server

- [x] 1.1 Extract only the required internal PostgreSQL 17 tools from the pinned sources for all targets. Inspect the refreshed server directories for the reset utility and unwanted backup tools.

## 2. Trust reviewed repository tools

- [x] 2.1 Delete Desktop checksum inventories and program pins. Remove local hashing from shared client checks, verify-deps, Linux copying, Windows setup and assembly. Keep staged build publication.
- [x] 2.2 Delete the corresponding tests and fixtures. Update the guides, command descriptions and desktop-02-package plan. Run `mise run python:lint`, `mise run verify-deps` and `mise run test-change desktop-01-recovery-tools`.
- [x] 2.3 Review all three server directories against the matching vendor packages.
- [x] 2.4 Delete the standalone relocation checker, manifests, Go probe and related tests. Run `mise run desktop:build` for all three targets locally and add the same command to release CI. Run `mise run lint-workflows` and `mise run backend:lint`.

## 3. Update dependencies manually

- [x] 3.1 Document manual acquisition and verification for fresh and cached inputs. Remove automatic downloads, checksum comparisons and their tests from Desktop and MariaDB refreshes.
- [x] 3.2 Remove repository file inventories, the duplicate command snapshot, Windows installer `--check`, static scans and their tests.
- [x] 3.3 Remove both MariaDB refresh entry points and their tests. Use the common client procedure and exercise it with the existing MariaDB 10.6 Linux x64 package pair in temporary storage.
- [x] 3.4 Remove Desktop from the shared dependency checker and its fixtures. Keep Windows installation and build rollback tests.
- [x] 3.5 Remove the Desktop scripts README. Keep one local and CI build without manual assembly.
- [x] 3.6 Build from repository files and the backend command list without reading package records.
- [x] 3.7 Remove Desktop licenses, their records, generation and tests. Retain safe replacement without notice files.
- [x] 3.8 Remove the Desktop updater, archive handling, package parsers and their tests. Document manual updates and compare all three outputs from `mise run desktop:build` with the previous build.

## Manual verification for 3.3

For the pinned Linux x64 MariaDB client and client-core packages, `sha256sum -c` passed before `dpkg-deb -x`. Staging with `install -D -m 0755` and comparing each program with `cmp` matched both committed files. With the staging directory mounted read-only in `databasus/databasus:v3.81.0` under `docker run --network=none`, `mariadb --version` and `mariadb-dump --version` both reported `10.6.28-MariaDB`.
