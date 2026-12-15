# Upgrading dependencies

Databasus uses software maintained by other projects: libraries, development tools, container images and database clients. These are its **dependencies**. Updating them brings fixes and improvements, but can also change behavior or break a build.

A dependency update means choosing a suitable release, recording its exact version and checking that Databasus still works with it. Some versions appear in several places, such as local development settings, CI workflows and Dockerfiles. Those declarations need to agree.

Two kinds of files usually describe a package installation:

- A **manifest**, such as `package.json` or `go.mod`, declares the dependencies the project needs.
- A **lock file**, such as `pnpm-lock.yaml`, records the exact versions to install, including dependencies required by other packages. Those indirect dependencies are also called **transitive dependencies**.

Go uses `go.mod` and `go.sum` to select module versions and verify downloaded content.

**The person or agent preparing the update is responsible for choosing releases and checking compatibility.** Read the maintainers' release notes and security notices. Package managers check that the recorded dependencies and downloaded content agree. `mise run verify-deps` catches common mistakes in version declarations and committed client files. Neither check proves that every dependency is old enough or safe.

## Inventory and sources

Start with the files below. Check every area affected by the requested update, including any dependencies it adds. **Do not rely on automated checks to discover every dependency.** Review affected files outside this list too.

| Area | Files that record the dependencies | Official source |
| --- | --- | --- |
| Backend | `backend/go.mod`, `go.sum` | Go module and checksum services; official project releases |
| Go development tools | `tools/go/<tool>/go.mod`, `go.sum`; compiler in `mise.toml` | The tool's official repository and Go services |
| Frontend and API generator | `frontend/package.json`, `pnpm-workspace.yaml`, `pnpm-lock.yaml` | npm registry and official project releases |
| Website | `website/package.json`, `pnpm-workspace.yaml`, `pnpm-lock.yaml` | npm registry and official project releases |
| Development tools | `mise.toml`, `mise.lock`, referenced `.mise/locks/` sidecars | Vendor releases and the registry used by the mise backend |
| pnpm installation | `tools/pnpm/package.json`, `package-lock.json`; mise's `pnpm` declaration and backend alias | Official pnpm GitHub binaries for mise; the official pnpm npm package for containers |
| Python browser tests | `e2e/browser/pyproject.toml`, `uv.lock` | PyPI and official project releases |
| Browser environment | `frontend/browser/environment.json`, browser Dockerfile and Compose configuration | Node distributions and Microsoft Playwright images |
| CI installer and actions | `tools/dependencies/mise-bootstrap.json`, workflow action commit pins | Official project releases and repositories |
| Build/test images | Dockerfiles, Compose files, `backend/internal/lib/testimages/images.json` | The publisher's container registry |
| Desktop tool bundles | [Extracted files and SHA256 inventories](../assets/desktop/), [runtime records](../tools/dependencies/desktop.json), shared database client pins below, SQLite reader modules in `backend/go.mod` and `go.sum` | Debian bookworm and security package indices, PGDG, EDB and the client vendors below |
| Database clients | `assets/tools/README.md`, files under `assets/tools/`, `tools/dependencies/clients.json`, `tools/dependencies/windows-clients.txt` | PGDG, Oracle MySQL, MariaDB archives and MongoDB Database Tools |
| Verification extensions | Verification Dockerfile and its `vectorchord.sha256` | PGDG apt; VectorChord GitHub releases: the Pigsty fork `pgsty/vchord` for PostgreSQL 15 and newer, the original `tensorchord/VectorChord` for 14 |

This procedure covers dependencies from other projects. Treat these separately:

- Images built from Databasus for testing.
- Runtime images selected by operators.
- Software required on the host.

**Keep supported database versions intact.** Some test fixtures use older releases to check compatibility with them. Keep each fixture on the release line it tests. Do not upgrade it just to make version declarations easier to manage.

## Plan before editing

1. Inspect the working tree and preserve other contributors' changes.
2. Find the current versions and suitable releases. Read official release notes and security notices. Check required runtime versions, compatibility with other packages and every place that declares a related version.
3. **Agree the upgrade scope before editing.** Explain the selected versions, breaking changes and required checks. List major-version migrations left for later. Flag dependencies that have reached end of life (EOL), which means their maintainers no longer support them.
4. Update manifests with their package managers and commit the matching lock files. Update related runtime, package and image versions together. Keep the records for both supported architectures in sync.
5. Review installation scripts changed by the update. Check this procedure for obsolete commands or unnecessary work. Fix routine defects within the agreed scope; propose broader process changes separately.

## Check release dates

**Wait before selecting a new release.** The normal waiting periods are:

| Dependency | Waiting period after publication |
| --- | --- |
| Packages, development tools and GitHub Actions | Seven complete days |
| Container images, database clients and standalone verification extensions | Fourteen complete days |

Use the longer period when several dependencies must be updated together. Package managers' minimum-age settings help filter releases where supported.

**Check official publication dates yourself.** Age filters may not cover exact version selections, newly selected transitive dependencies or security updates. Review the lock-file changes for unexpected packages, publisher changes and installation scripts.

Report missing dates, uncertain sources and any exception to the waiting period. Explain the reason for an exception. Do not invent dates or use an image's build timestamp as the publication date of its digest. A digest identifies exact image content. That content may have been built before it was published.

Choose the newest patch release that has completed the waiting period within the agreed release line. A patch updates an existing line, such as a later `8.0.x` release. You make this choice. `mise run verify-deps` works offline and does not look up available releases.

| Case | Selection |
| --- | --- |
| Maintained client line; newest patch was published at least fourteen complete days ago | Select that patch. |
| EOL client line; final patch was published at least fourteen complete days ago | Select the final patch and report EOL status. |
| Newest client patch is too recent; the previous patch has completed the waiting period | Keep the previous patch. Report the deferred patch and the date its waiting period ends. |

If no suitable release has completed the waiting period, report that the update is deferred. Keep the agreed release line and documented architecture support intact.

**Shorten the waiting period only for a critical fix.** A release may be taken sooner when it fixes a security issue or a defect that breaks users' backups, restores or verification. The exception has these conditions:

- The release must come from its official source.
- The exception covers only that release. The other updates of the same task keep their normal period.
- The report and the commit name the reason, the release, its publication date and how many days the period was shortened.

## Install from lock files

**Install the recorded versions without changing them.** This is called a frozen or locked installation. It checks that the manifests and lock files agree instead of choosing new versions during installation.

Use the tool versions pinned in the repository. Tasks do not install missing tools automatically. Prepare them with the locked installation below.

Refresh a lock file only when the update changes its inputs. For mise, retain the Linux records for both architectures, the [Windows test tool records](testing.md#native-windows-tools) and all referenced files under `.mise/locks/`. These extra lock files are called sidecars.

```sh
mise lock --platform linux-x64,linux-arm64
mise lock --platform windows-x64 go python uv node pnpm golangci-lint
mise install --locked --include-task-tools
go -C backend mod tidy -diff
pnpm --dir frontend install --frozen-lockfile --ignore-scripts
pnpm --dir website install --frozen-lockfile --ignore-scripts
uv sync --locked --project e2e/browser
```

To refresh an unchanged mise tool's transitive dependencies, use `mise lock --bump <tool>`. Review the changes to its sidecar files.

Go preparation uses `go mod tidy -diff`. It downloads dependencies but fails if the committed `go.mod` or `go.sum` needs to change. Image compilation also uses `-mod=readonly`. **Do not run a `go mod download` command that changes those files before this check.**

Keep each package manager's own lock files. A separate list of resolved versions cannot replace them. Frozen installation and checksum verification check the dependency selection and downloaded content. The offline checker only checks that required lock files exist and that known declarations agree.

### Go tools and API generation

Go development tools isolate their dependencies in separate modules and use the pinned compiler. Run their installed wrappers from the project directory you want to analyze.

API generation uses locked tools:

```sh
mise run generate-api
mise run frontend:lint
```

Generator-specific upgrade instructions live beside the [server template](../backend/api/templates/README.md).

### Installation scripts and pnpm

**Review package installation scripts before allowing them to run.** Package managers may call these lifecycle scripts during installation. Do not disable verification checks just to make installation succeed.

Keep package-manager installation locked too. Do not reintroduce:

- `pnpm dlx` commands that resolve packages independently.
- Global npm installs.
- Package-manager setup without a lock.

Local development, CI and container builds must resolve the same locked pnpm version for both architectures. The [mise configuration](../mise.toml) owns the local/CI tool mapping. The [container installer manifests](../tools/pnpm/package.json) own the container selection. Keep lifecycle scripts disabled until their reviewed installation step.

Dependency overrides and build-script permissions belong in each project's `pnpm-workspace.yaml`. Keep the frontend's `pnpm-workspace.yaml` among the Docker build inputs and the files used to calculate the browser-environment hash.

## Check clients, images and direct downloads

### Database clients

For Windows x64, update the vendor archive URLs and SHA-256 digests in [windows-clients.txt](../tools/dependencies/windows-clients.txt) alongside the Linux bundle refresh. Check each release against the publisher. Complete the [Desktop refresh](#desktop-tool-bundles) before testing. If `assets/tools/windows-x64` already exists, move it aside first. The installer verifies existing files in place. From a Windows checkout run `python scripts/windows_clients.py` and then `python scripts/windows_clients.py --check` to verify the installed Desktop commands and their DLLs. Run `go -C backend test -count=1 ./internal/engines/clienttools` on Windows. Only the native test installation stays local.

Read the [client bundle procedure](../.agents/skills/client-tool-bundles/SKILL.md) and [client inventory](../assets/tools/README.md) before refreshing a bundle. In `tools/dependencies/clients.json`, record:

- The exact vendor release and `build_family`.
- The source URL and archive SHA256 checksum.
- The hashes of committed executables and their private libraries.

The `build_family` identifies the vendor's distribution or binary compatibility variant. Examples are MongoDB's `ubuntu2204` and MySQL's `linux-glibc2.28`. It must match across related files and both architectures, even when the release version stays the same.

**Verify the download before extracting it.** Compare its checksum with the vendor's official checksum and check available vendor signatures with standard tools. A SHA256 checksum, also called a hash, identifies file content. Computing one locally does not prove who published that content.

After extraction, check the resulting files and executable permissions. Preserve existing requirements for files to match the vendor distribution, including the unmodified MongoDB tools. Local hashes detect changes to committed clients. They do not establish that the existing MySQL executables are byte-for-byte copies of their archive members.

Update related tools and both supported architectures together. MySQL 5.7 remains intentionally absent on arm64.

For MariaDB, update the exact package and source records before running `tools/refresh-mariadb-bundle.sh <bundle> <arch>`. The refresh verifies recorded package and archive-member hashes. It does not choose versions.

Run refreshed binaries in the runtime image. Follow the database engine's test requirements in the bundle procedure. **Never replace expected hashes automatically after a mismatch.**

### Desktop tool bundles

When supported client lines or commands change, refresh `commands` in [desktop.json](../tools/dependencies/desktop.json) from `go -C backend run ./tools/desktopclients linux amd64`. This snapshot lets `mise run verify-deps` detect missing client lines without invoking Go. The script tests compare it with the exports for all three targets, accounting for Windows executable names and the absence of MySQL 5.7 on Linux arm64. Patch releases with unchanged commands need no snapshot update.

Follow [Check release dates](#check-release-dates) and the [database client procedure](#database-clients) for all three targets. Compare release and security notices with the signed repository indices or vendor downloads. Record the publisher's exact upstream version, including the fourth MySQL component. PostgreSQL package revisions differ by OS. For example, PGDG `17.12-1.pgdg12+1` and EDB `17.12-2` both distribute 17.12.

- For the internal PostgreSQL 17 server, find `postgresql-17` in [clients.json](../tools/dependencies/clients.json). Update the client and the server package containing `pg_waldump` together for x64 and arm. The refresh extracts the server from that package. Update the single Windows EDB ZIP for clients and server in [windows-clients.txt](../tools/dependencies/windows-clients.txt). Recheck the selected modules, shared data, client copyright and EDB notices.
- For a shared Linux library, update its package in [desktop.json](../tools/dependencies/desktop.json). Record the source package name, exact binary version, library filenames and SHA256 for each architecture. Use `repository: security` for Debian security updates. Other packages use the Debian pool except libpq5, which uses PGDG and follows the newest PostgreSQL clients. Check the generated URLs against the repository index and the copyright and source links in the finished bundle. Review transitive dependencies with `readelf -d` on both architectures. MySQL 26 uses private OpenSSL from its client archive.
- On Windows check DLL imports and the Visual C++ runtime from the MariaDB 13.0 ZIP, which affects every SQL client. Check the version resources of all three DLLs against the `visual-cpp` record, the [Microsoft runtime terms](https://visualstudio.microsoft.com/vs2022-cruntime/) and the [redistribution list](https://learn.microsoft.com/en-us/visualstudio/releases/2022/redistribution#visual-c-runtime-files). Update the version, terms URL and checksum together in `desktop.json`.
- Check the OpenSSL versions in all Windows libcrypto and libssl pairs and in MySQL 26's private Linux libraries. Record each OpenSSL 3 release and its tagged LICENSE.txt SHA256 under `openssl3` in [desktop.json](../tools/dependencies/desktop.json). Releases with identical license text share a file. Verify each copyright against the tagged README and check each client’s version, notice and source link in `licenses/SOURCES.txt`. For OpenSSL 1.1.1 check the shared license under `windows_notices` against the vendor terms. The shared Linux OpenSSL package has its own version and copyright file.
- For each Windows PostgreSQL ZIP, compare the libiconv and gettext DLLs with the versions in `pgsql/include/iconv.h` and `pgsql/include/libintl.h`. Check the matching GNU source archives, update `EDB_LIBRARIES` in [notices.py](../scripts/desktop/notices.py) for new versions and verify each DLL’s source link in `licenses/SOURCES.txt`.
- Check the vendor license files and source locations selected in [the builder](../scripts/desktop/notices.py). MySQL and MariaDB use the same release notices on every platform. Recheck the Go license texts and module checksums when updating the SQLite reader. Preserve corresponding sources and any required offers alongside distributed binaries.

**Offline Windows distribution.** Keep unmodified release DLLs next to the SQL programs so installation and first launch need no runtime download or elevation. Compare every copy of `msvcp140.dll`, `vcruntime140.dll` and `vcruntime140_1.dll` byte for byte with the corresponding x64 files from Microsoft's matching Visual C++ release. Verify the Microsoft package against its published SHA256. A version match or the presence of the files in a vendor ZIP alone cannot establish redistribution rights.

Before publishing, confirm that the publisher holds an applicable Visual Studio license. Under [Visual Studio Community 2022](https://visualstudio.microsoft.com/license-terms/vs2022-ga-community/), check eligibility under section 1 and distribution under section 4 separately. The organization provision covers development and testing of applications released under an [OSI-approved license](https://opensource.org/license/apache-2-0). Ship only unmodified, non-preview files covered by the [Microsoft redistribution list](https://learn.microsoft.com/en-us/visualstudio/releases/2022/redistribution#visual-c-runtime-files) as part of the application with substantial functionality of its own. Preserve Microsoft's license and restrictions separately from the project license. Require distributors and external end users to agree to terms at least as protective of the Microsoft code as the applicable agreement. Provide the terms offline and check how acceptance is obtained for interactive, one-click and silent installation. Including a license file alone does not establish acceptance.

After reviewing changes to `clients.json`, `windows-clients.txt` or `desktop.json`, run `python3 scripts/desktop_tools.py all --refresh` on Ubuntu. The refresh checks archive contents and libraries before replacing the extracted files under `assets/desktop/<target>`. Review the changes to binaries, notices and each generated `SHA256SUMS`. All three inventories cover the same input records. Commit them together with the reviewed pins and files. Keep the original Linux clients in `assets/tools` unchanged unless the client update itself requires replacement.

Run `mise run verify-deps` offline to check platform pins, version agreement, URL safety and file hashes. Rebuild with `GOPROXY=off python3 scripts/desktop_tools.py all --out temp/desktop-offline` with the Go modules already cached. Compare each `verify/manifest.json` with the refresh output from the same revision. Then [prepare and relocate](../scripts/desktop/README.md) every affected target. Check the loaded libraries and the PostgreSQL 17 write, restart and read on each. Rebuild the independent verification files whenever an input changes. Run the Windows installer checks above and the affected engine tests on Windows, including the [MySQL row restoration check](testing.md#mysql-row-restoration-on-windows).

### Images and verification extensions

Keep third-party image digests in their existing declarations or the test-image catalog. The verification Dockerfile pins a base image for each PostgreSQL major version. This makes `PG_MAJOR` select the same base locally and in CI.

For ordinary PostgreSQL the verification agent restores into the [pinned PostgreSQL version](glossary.md) of each major. These versions are listed in `backend/internal/agent/container/postgres_versions.json`. The test catalog holds each major's base under `postgres:<major>` and each published verification image under `databasus/verification-postgres:<version>`. The image of a new pinned version exists only after the release that raises it, so a raise takes two commits:

1. The raise commit changes the version in the list, the Dockerfile's base digest and the catalog's `postgres:<major>` record together. It removes the catalog record of the old version's verification image. Until the next step, the agent tests of that major build the image from the Dockerfile.
2. After the release publishes the new verification image, a later commit adds its record to the catalog, and the agent tests restore into the published image.

A new major follows the same order with nothing to remove.

A recipe change that keeps the pinned versions, such as a new extension version, makes the next release publish the existing tags again with new content. Agents pick it up through the [verification image refresh](glossary.md). After that release, a later commit replaces the digests of the republished tags in the catalog. Until then, agent tests that need the change build the image from the Dockerfile.

Two checks catch a mismatch:

- The image build fails when its base or installed server is not the pinned version.
- `mise run verify-deps` fails when a major's Dockerfile base differs from the catalog's `postgres:<major>` record, or when a catalog record of a verification image names a version that is not pinned.

#### TimescaleDB verification

For each supported PostgreSQL major, page through [Docker Hub tags](https://hub.docker.com/v2/repositories/timescale/timescaledb-ha/tags) with the filter `name=pg<major>.`. Keep exact `pg<major>.<minor>-ts<x>.<y>.<z>` tags for stable single-major full images. Check the [release notes and build recipe](https://github.com/timescale/timescaledb-docker-ha/releases) for Toolkit and PostGIS, the Linux amd64 and arm64 manifests and the index publication date. Apply the fourteen-day waiting period to the digest. For each major and TimescaleDB patch choose the highest eligible PostgreSQL minor.

Update `backend/internal/agent/container/timescale_ha.json` with each tag and index digest. Compare the complete eligible set and digests against the inventory and record the cutoff, coverage and exclusions in the change. Update the test catalog for affected fixtures, run `mise run verify-deps` and the agent container and end-to-end tests.

Before upgrading an offline agent, preload each matching image with `docker pull timescale/timescaledb-ha@sha256:<index-digest>` on a connected host of the same architecture. Transfer it with a method that preserves the index reference and verify that exact reference with `docker image inspect` on the agent host. This includes backups without Toolkit or PostGIS. A cached standard image cannot replace a selected HA image. For an unlisted pair on a supported major, preload `timescale/timescaledb:<extension-version>-pg<major>`.

#### Verification extensions

Standalone VectorChord downloads check their recorded SHA256 before installation. The original VectorChord project has published nothing after 1.1.1, so PostgreSQL 15 and newer take VectorChord from the Pigsty fork, which Immich installs too. The fork publishes each package's checksum in the same release as the package, without a signature or attestation. The recorded hash therefore detects a replaced file after review, but does not authenticate who built the package. Keep database clients committed to the repository; application image builds do not download them.

**A fixed base image does not guarantee an identical rebuilt image.** Extra packages installed through apt still come from distribution repositories and use their normal signature checks. This repository does not lock or retain all those packages and their dependencies, so their content can change on a later rebuild.

## Run the checks and report the result

```sh
mise run verify-deps
```

Run this from the root or a module directory with Python available. It checks:

- Known local pins and the presence of lock files.
- Agreement between related declarations.
- Both client architectures.
- Integrity of committed files in the working tree and the existing index.

It only reads. It does not install dependencies, query registries or change the checkout.

The [dependency checker](../tools/dependencies) owns its supported declarations and coverage. Review and extend that coverage when adding a dependency kind or declaration form. Dynamic or multiline workflow tool selections need checker support before use. CI requires the same check before release and development publication.

**A passing `verify-deps` check covers only those local checks.** Frozen installations, architecture tests, vulnerability scans and secret scans remain separate requirements. Choose functional checks using [docs/testing.md](testing.md#checking-work).

When reporting the update, include:

- Selected versions or digests and their official sources.
- Compatibility effects and related declarations updated together.
- The release-age review and any exceptions.
- Deferred updates and EOL release lines.
- The local verification result and functional checks actually run.

Put any incomplete check beside the claim it limits, so the reader can see what remains unverified.
