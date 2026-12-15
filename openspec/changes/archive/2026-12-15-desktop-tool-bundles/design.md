# Preparing Desktop tool bundles

## Context

The application shell manages the internal PostgreSQL cluster. Desktop looks for resources next to the executable and stores mutable data in a separate profile (`docs/architecture.md:547`, `backend/internal/app/environment.go:175`). Docker builds take their clients from the repository (`docs/architecture.md:43`). Desktop can download pinned components before packaging. The [proposal](proposal.md) defines the scope.

The engine registry lists the required Desktop clients even before installation (`backend/internal/engines/bundles/requirements.go:13-20`). At the start of this change the export command only produced Windows paths and extensions (`backend/tools/desktopclients/main.go:14-21`). Windows test preparation already checks archive hashes and copies client DLLs (`scripts/windows_clients.py:37-61,77-136`). Offline verification checks committed Linux files and build consistency across both architectures (`scripts/dependencies/client_bundles.py:112-165`, `scripts/verify_dependencies.py:24`).

## Goals and non-goals

Deliver one Desktop tool bundle per target for the next stage to copy into the backend directory.

A client tool bundle covers one version of one engine (`docs/glossary.md:198`). A Desktop tool bundle combines all required client tool bundles, the internal server, both SQLite readers for remote hosts, runtime resources and redistribution materials.

Separate preparation, static file checks and target execution. Successful cross-compilation alone cannot establish that the tools run on the target.

The builder leaves user profile management, service installation and client selection for connected databases to other components. The Dockerfile stays unchanged.

## Decisions

### Match the installation marker to the package architecture

The six planned packages use three tool bundles. The x64 Linux bundle supports deb, rpm and pacman packaging. Linux arm64 supports deb and rpm. Reject the pacman marker on Linux arm64 by applying the existing development fallback. Use the x64 label in the tooltip and browser scenarios. This changes the API response pattern and the value reported to telemetry without changing any installation permissions.

### Get the target inventory from the backend

Let the Go command accept an explicit OS and architecture. Use the existing platform directory mapping (`backend/internal/engines/clienttools/bundle_root.go:41-54`), the Desktop command requirements and the target OS's executable suffix. Preserve the existing invocation for Windows tests. Reject incomplete pairs and unsupported combinations.

A second version table in the packaging script would require synchronization whenever an engine changes. Engines retain responsibility for client selection under `backend/AGENTS.md:24-32,75-80,173-179`. Keep inventory export as a separate command and build the SQLite reader from its existing entry point.

A Python command in `scripts/` creates a separate untracked output directory per platform. Reuse Windows preparation functions and keep the test installation separate. The resulting tree mirrors the future backend directory.

```text
<output>/<target>/bundle/
  assets/tools/<platform>/
    postgresql/postgresql-17/bin
    postgresql/postgresql-17/{lib,share}  (Windows)
    postgresql/postgresql-17/{lib/postgresql/17,share/postgresql/17}  (Linux)
    lib/  (Linux)
    postgresql/postgresql-<other-major>/bin
    mysql/...
    mariadb/...
    mongodb/bin
  sqlite-reader-binaries/databasus-sqlite-reader-linux-{amd64,arm64}
  licenses/
```

Windows x64, Linux x64 and Linux arm64 use `windows-x64`, `x64` and `arm` respectively. Build each Linux reader once with pinned modules and the flags from `Dockerfile:78-94`. Compiling Databasus programs also compiles their pinned Go dependencies. The SQLite reader uses `modernc.org/sqlite` and `github.com/klauspost/compress/zstd` (`backend/internal/engines/sqlite/reader/snapshot.go:9-10`, `backend/internal/engines/sqlite/reader/page_copy.go:8`). The prebuilt requirement applies to third-party tools and libraries delivered as separate files. Check each reader's architecture independently of local clients. Shipping only the local architecture would break SQLite reads over SSH from hosts of the other architecture.

### Assemble verified prebuilt components

Reuse the server archive references in `tools/dependencies/clients.json:928-940,960-972` and `tools/dependencies/windows-clients.txt:17`. Docker already uses the two Linux packages for its WAL inspection tool. Select only the files Desktop needs.

Initial inspection confirmed the recorded SHA-256 values of all three archives and located the server, initialization and control programs, startup data and procedural language module. Relocation requires a separate execution check.

Reuse verified Linux clients from `assets/tools` where available. Downloading them again would duplicate committed files and risk divergence from Docker. Use pinned binary packages for the remaining dependencies and fail if a required prebuilt component is unavailable. Compiling PostgreSQL and its dependencies would require a separate build and upgrade process. Downloading them at first launch would make startup depend on a vendor mirror.

Key the cache by checksum and verify every read. Require credential-free HTTPS for the original URL and every redirect before following it. Verify archives before extracting selected files into a fresh private staging directory.

Reject absolute paths, traversal, escaping links and duplicate destinations, including names the target OS considers equivalent. Create additional names for libraries only when they refer to verified files inside the directory.

Before publication check architectures, permissions, inventory, checksums and required materials. Keep the download cache outside published targets. Never write over an existing bundle or modify files hard-linked to the repository. Discard incomplete staging on failure. In-place updates could leave obsolete executables after a downgrade or failed copy.

### Preserve each platform's runtime layout

**Windows.** Extract the PostgreSQL 17 client, server, control and initialization programs, modules and shared data from the same EDB 17 archive. Use the existing application-local deployment of Visual C++ libraries (`scripts/windows_clients.py:104-123`). Keep the PE import graph for each executable. Compare actual DLL paths from Windows load events during `--version` with the relocated paths. Check the Visual C++ Runtime version separately and include Microsoft's terms. System installations can mask missing dependencies. Exclude extra EDB programs and every physical-only or WAL-only command.

Keep installation offline by shipping unmodified release DLLs next to the programs. The publisher must qualify for and hold a license that permits redistribution. Verify the files against Microsoft's distribution and follow the distribution terms in `docs/how-to-upgrade-deps.md`. The installer and any downstream distributor must obtain the required acceptance of terms. Installer implementation is a later stage.

**Linux.** Extract the required PostgreSQL 17 files from the target PGDG package without running installer scripts. Preserve PGDG's paths relative to `/usr` under the PostgreSQL 17 prefix. Server commands live in `lib/postgresql/17/bin`, modules in the adjacent `lib` and data in `share/postgresql/17`. Moving the server to a plain `bin` makes PostgreSQL look for time zone tables in the system directory even with `initdb -L`. Installing the package on the host would create a system cluster and undermine the relocation test.

**Libraries.** Recursively check program and shared library dependencies on each target, including dynamically loaded server modules. Use pinned prebuilt packages for distributed libraries. Document host dependencies separately, including the loader, C runtime and Kerberos where applicable.

Keep private libraries with their programs. Set relative search paths such as `$ORIGIN/../lib` and `$ORIGIN` on working copies. Preserve MySQL 26's private OpenSSL search path (`assets/tools/README.md:132-136`). A single global search path could cause another client to load an incompatible OpenSSL. Record path changes and resulting checksums. Leave MongoDB programs unchanged and compare them byte for byte with the verified vendor archive.

**Architectures.** Check each independently. The PostgreSQL 12 interactive client needs libedit on x64 and readline on arm64. The original common description in `assets/tools/README.md:127-128` missed this difference. Document actual system requirements and verify supported desktop environments individually. A glibc version alone cannot establish compatibility.

### Include Desktop in the shared dependency workflow

Reference existing records by identifier for shared files. Add missing prebuilt component records in `tools/dependencies/`. For Linux runtime packages record the source package, repository, version, library filenames and hashes by architecture once. Derive Debian archive and source URLs, library names and copyright paths. Check the real archive contents during preparation and use ELF dependencies to detect missing libraries. Offline checks cover declared targets, release consistency, URL safety and hashes without interpreting vendor directory layouts.

Include applicable licenses, notices and required source access information for each exact program and library version. Check copied materials against the required inventory. Copying entire vendor archives would add unnecessary programs and still omit materials distributed separately.

Check coverage against a snapshot of the backend's Linux x64 command export in `desktop.json`. This catches removal of an entire client line even when the remaining archive records and repository files agree. Compare the snapshot with the live backend export for all three targets in the script suite. Account for Windows suffixes and x64-only MySQL 5.7. Check Windows ZIPs against the verified Linux release lines. Assembly still queries the Go inventory directly. Running Go during offline verification could trigger dependency downloads in a fresh checkout.

Review Windows and Linux records together under `docs/how-to-upgrade-deps.md:51-81,133-155`. Initially Windows pinned MariaDB 12.3.3 and MySQL 8.4.13 while Linux used 12.3.4 and 8.4.13.1 (`tools/dependencies/windows-clients.txt:4,9`, `assets/tools/README.md:70,84`). Verify the vendor release behind each archive before pinning and align Windows releases where needed.

Platform filenames and abbreviated version output cannot establish the exact patch. Compare upstream releases separately from documented platform package revisions. Reject discrepancies even when each individual URL and hash is valid. Preserve Linux build family checks. Unresolved conflicts block assembly. A separate Desktop guide would make it easier to overlook a distribution during upgrades.

### Verify relocation independently of the build host

Transfer the bundle to a target with the documented prerequisites. Include a path containing spaces. Remove build paths, installed database settings and library search overrides from the environment. Invoke programs by absolute path. Check version output, actual loaded libraries and distributed file checksums.

Use the backend checker for PostgreSQL, MySQL and MariaDB release lines (`backend/internal/engines/clienttools/checker.go:117-126`). MongoDB tools have their own release numbering, so backend startup only checks that `--version` succeeds (`backend/internal/engines/mongodb/client_tools.go:36-37`). Preserve that behavior. During relocation parse `mongodump --version` and `mongorestore --version` independently and fail on an unreadable or unexpected MongoDB Database Tools release.

Identify each exact client build by trusted archive and file hashes. When relocation requires modifying a working copy, verify the original first and compare the result against an independently prepared reference. This matters particularly for MySQL, which omits its fourth version component (`assets/tools/README.md:74-76`).

Start a real server with a temporary data directory, a free loopback port and password authentication. Restrict access to temporary credentials and bound process shutdown and cleanup times. A version probe alone would miss absent initialization data or loadable modules.

## Risks and limitations

- Distribution packages may need additional host data or a newer runtime. Check dependencies and clean-system execution before claiming support.
- Changing search paths changes some file contents. Retain original hashes and compare the finished bundle with an independently verified reference. Check separately that programs requiring unmodified distribution remain intact.
- Arm64 emulation helps detect loader errors. Confirming native behavior requires a native run. Report native execution, emulation and static checks separately.

## Migration and rollback

Keep the Docker build working with its existing files and preserve Windows test commands throughout. Build in fresh directories and retain previous verified outputs until all requested replacements succeed. Completion messages are best effort after publication. To revert a dependency update, restore the previous component records and rebuild. No user data migration is required.
