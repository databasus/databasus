# Upgrading dependencies

**Agree on a plan before editing.** List affected files, proposed versions, compatibility changes, end-of-life (EOL) releases, deferred migrations and checks. Review upstream release notes and security notices, including new dependencies. Preserve other contributors' work. Publish only with separate approval.

## Inventory and sources

Update related pins together across development, CI, containers and both architectures. Check for additional references outside this table. Keep historical fixtures on the database lines they test. Handle host prerequisites, operator-selected images and Databasus test builds separately.

| Area | Records | Official sources |
| --- | --- | --- |
| Backend and Go tools | `go.mod` and `go.sum` in `backend/` and `tools/go/<tool>/`, compiler in `mise.toml` | Project releases, Go module and checksum services |
| Frontend, API generator and website | `package.json`, `pnpm-workspace.yaml` and `pnpm-lock.yaml` in `frontend/` and `website/` | npm, project releases |
| Development tools | `mise.toml`, `mise.lock`, referenced `.mise/locks/` files | Vendor releases, mise backend registries |
| pnpm | `mise.toml` declaration and backend alias, `tools/pnpm/{package.json,package-lock.json}` | pnpm GitHub binaries for mise, npm package for containers |
| Browser tests | `e2e/browser/{pyproject.toml,uv.lock}`, `frontend/browser/environment.json`, browser Dockerfile and Compose files | PyPI, Node.js, Microsoft Playwright images |
| CI | `tools/dependencies/mise-bootstrap.json`, workflow action commit pins | Project releases and repositories |
| Images | [Image inventories and pin checks](#images-and-verification-extensions) | Publisher's container registry |
| Database clients | [Linux files](../assets/tools/), [clients.json](../tools/dependencies/clients.json), [windows-clients.txt](../tools/dependencies/windows-clients.txt) | PGDG, EDB, Oracle MySQL, MariaDB, MongoDB Database Tools |
| Linux installers | Pin [nFPM](https://github.com/goreleaser/nfpm/releases) from aqua in mise. Check both Linux locks and test all [formats](testing.md#linux-desktop-packages). | [nFPM advisories](https://github.com/goreleaser/nfpm/security/advisories) |
| Desktop application | `desktop/package.json`, `pnpm-workspace.yaml` and `pnpm-lock.yaml` | npm, [Electron releases](https://releases.electronjs.org/) |
| Desktop | [Extracted files](../assets/desktop/), [desktop.json](../tools/dependencies/desktop.json), client records, backend Go modules for SQLite | Debian bookworm and security indices, client vendors |
| Verification extensions | [Dockerfile and vectorchord.sha256](../backend/cmd/verification-agent/images/postgres/) | PGDG, GitHub releases of `pgsty/vchord` for PostgreSQL 15+ and `tensorchord/VectorChord` for 14 |

## Check release dates

Choose the newest eligible patch on the agreed line. Count complete days from official publication. Coupled updates use the longer period.

| Dependency | Waiting period after publication |
| --- | --- |
| Packages, development tools and GitHub Actions | Seven complete days |
| Container images, database clients and standalone verification extensions | Fourteen complete days |

Use supported age filters and automated update cooldowns. Check publication dates yourself, including exact pins, new transitive dependencies and security updates. For images, use the digest's publication date. Build timestamps can be earlier.

For EOL clients, target the final eligible patch. If a patch is too recent, use the previous eligible one and report when the deferred patch qualifies. If none qualifies, defer the update. Preserve supported lines and architectures.

**Shorten the wait only for a critical fix** addressing a security issue or a defect that breaks backups, restores or verification. Limit the exception to that official release. Record the reason, version, publication date and days waived in both the commit and the report.

## Coordinate versions during the update

Check the affected versions together before running the native installations.

- Match the mise bootstrap to `min_version`. Check the Go versions in the backend, its Docker stages and the Go tool modules against their respective mise declarations.
- Match Node.js in the root Dockerfile and browser environment to mise. Compare the browser's x64 and arm64 Node archive checksums with `mise.lock`.
- Check pnpm in the frontend, website and Desktop manifests and in the browser environment and container bootstrap against mise.
- Match Playwright across the JavaScript and Python packages, browser environment, browser Dockerfile and Compose image, including the image digest.

## Install from lock files

Update manifests with their package managers and commit the matching locks. Refresh locks only when inputs change. Review new packages, publisher changes and lifecycle scripts before allowing scripts to run. Use frozen installs and stop on stale locks or integrity failures.

When mise inputs change, retain both Linux architectures, [Windows test tools](testing.md#native-windows-tools) and referenced lock files. To refresh only an unchanged tool's transitive dependencies, use `mise lock --bump <tool>` and review its sidecars.

```sh
mise lock --platform linux-x64,linux-arm64
mise lock --platform windows-x64 go python uv node pnpm golangci-lint
```

With pinned tools installed, check the committed locks. Do not let `go mod download` rewrite `go.mod` or `go.sum` before `tidy -diff`. Image builds use `-mod=readonly`.

```sh
mise run dev:prepare
go -C backend mod tidy -diff
uv sync --locked --project e2e/browser
```

- Run **Go tool wrappers** from the target project directory. For [API generator updates](../backend/api/templates/README.md), run `mise run generate-api` then `mise run frontend:lint`.
- **pnpm** must match on both architectures. Do not use global npm installs, unlocked setup or `pnpm dlx`. Keep overrides and build permissions in each project's `pnpm-workspace.yaml`. Include the frontend copy in Docker inputs and the browser environment hash.

## Database clients

Follow the [bundle checklist](../.agents/skills/client-tool-bundles/SKILL.md) and [platform requirements](../assets/tools/README.md). Update Linux and Windows records together. Commit client binaries so image builds need no client downloads. Use the same upstream release across targets, including the fourth MySQL component. OS package revisions may differ.

- In `clients.json`, record the exact package version, URL, archive SHA256 and file hashes for programs and private libraries. Use the same vendor build variant (`build_family`) for sibling tools and both Linux architectures. MySQL 5.7 is x64 only. Existing MySQL file hashes describe committed binaries and cannot prove equality with archive members.
- In `windows-clients.txt`, update vendor archive URLs and SHA256 values.

**The person or agent updating the tools downloads and verifies every input, including cached copies, before extraction.** Use credential-free HTTPS through all redirects. Discard partial files. Compare `sha256sum <file>` with the reviewed record and available publisher checksums. Verify available signatures. A local hash alone cannot authenticate the publisher. Stop on mismatch and never overwrite expected hashes automatically.

List client archive checksums and URLs from the repository root.

```sh
jq -r '.archives[] | [.sha256, .url] | @tsv' tools/dependencies/clients.json
cat tools/dependencies/windows-clients.txt
```

### Stage Linux clients

Extract each archive as an ordinary user into a separate temporary directory. For Debian packages use `dpkg-deb -x <package.deb> <empty-directory>`. Resolve links with `realpath` and reject targets outside the extracted package.

Run `stage=$(mktemp -d)` once for both architectures. For each program and private library, set `source` to the extracted regular file and take the repository-relative `path` and decimal `mode` from `clients.json`. Convert the mode to octal for `install` (493 → 0755, 420 → 0644).

```sh
install -D -m "$(printf '%04o' "$mode")" -- "$source" "$stage/$path"
sha256sum "$stage/$path"
```

Compare every staged hash with its reviewed record. Preserve MongoDB binaries byte for byte. Mount `$stage/assets/tools` read-only in each architecture's runtime image and check every program's `--version`. Different builds can report the same version. **Replace files only after the whole bundle passes.** Run the engine tests in the checklist.

## Desktop application

Check [Electron advisories](https://github.com/electron/electron/security/advisories) and the [release dates](#check-release-dates). Use `pnpm --dir desktop add -DE --ignore-scripts electron@<version>` for an exact release. Review its downloader and ZIP extractor pins together. Run `mise run lint` and [build all three targets](#refresh-and-build).

For Windows native calls, pin Koffi with `pnpm --dir desktop add -DE --ignore-scripts koffi@<version>`. Update the matching disabled build script in `desktop/pnpm-workspace.yaml`. Check its [release notes](https://koffi.dev/changelog), the Windows x64 binding and the loader paths copied by `desktop/build.js`. Verify that only the Windows package contains the binding and [run the native suite](testing.md#native-windows-tools).

## Desktop tool bundles

Apply the [release rules](#check-release-dates) and [download checks](#database-clients) to Linux x64, Linux arm64 and Windows x64. Check signed indices or vendor downloads against release notices. Separate [system prerequisites](../assets/tools/README.md#desktop-runtime-requirements) from shipped files.

**Development and testing only.** Desktop bundles omit third-party licenses and notices. Before distributing any binaries, provide the required terms, notices, corresponding sources and offers. This also applies to binaries shared through the repository.

### Packages

- **PostgreSQL 17** — Update the Linux client and server packages together in `clients.json` for both architectures. The server package supplies `pg_waldump`, `postgres` and `pg_resetwal`. Windows uses one EDB ZIP for clients and server. Check modules and shared data.
- **Linux libraries** — Record source package, binary version, filenames and SHA256 per architecture in `desktop.json`. Use the Debian pool, `repository: security` for security updates and PGDG for libpq5 matching the newest clients. Use the signed index’s `Filename` and `SHA256` for the recorded package, version and architecture. Check dependencies with `readelf -d` on both architectures.
- **OpenSSL** — Check Windows libssl/libcrypto pairs and MySQL 26's private Linux copies against the corresponding vendor releases. Check the shared Linux `libssl3` package separately.
- **Windows PostgreSQL** — Match libiconv and gettext DLLs against `pgsql/include/iconv.h` and `pgsql/include/libintl.h` in each ZIP.

### Windows Visual C++ runtime

Check SQL client imports and the version resources of all three runtime DLLs from the MariaDB 13.0 ZIP. Verify Microsoft's matching x64 package against its published SHA256. Compare every copy of `msvcp140.dll`, `vcruntime140.dll` and `vcruntime140_1.dll` byte for byte with the corresponding Microsoft DLL.

Before publishing, confirm the publisher's Visual Studio license. For [Community 2022](https://visualstudio.microsoft.com/license-terms/vs2022-ga-community/), check section 1 eligibility for developing and testing [OSI-licensed applications](https://opensource.org/license/apache-2-0) separately from section 4 distribution rights.

- Ship only unmodified, non-preview files on the [redistribution list](https://learn.microsoft.com/en-us/visualstudio/releases/2022/redistribution#visual-c-runtime-files) with an application providing substantial functionality of its own. Place DLLs beside SQL programs for offline installation and startup without elevation.
- Keep [Microsoft terms](https://visualstudio.microsoft.com/vs2022-cruntime/) separate and available offline. Require distributors and external users to accept equally protective terms. Verify acceptance for interactive, one-click and silent installs. A license file alone cannot establish consent.

### Refresh and build

Use Ubuntu with the pinned Go and Python and `patchelf` (tested with 0.18.0). Updates also need `dpkg-deb` and `objdump` with x64 PE support. Start with a clean checkout and keep a backup for power loss.

1. Update `assets/desktop/<target>/tools/` manually from the [verified archives](#database-clients), following the [existing layout](../assets/tools/README.md#desktop-runtime-requirements). Linux uses the PostgreSQL 17 server and shared libraries under `lib/` named by SONAME. Windows also needs the listed clients, their DLLs and private resources. Use `objdump -p` to follow DLL imports.
2. Run `mise run desktop:build` as in release CI. It installs locked dependencies, builds the tools, UI and backend, and packages them with Electron in `temp/desktop/{linux-x64,linux-arm64,win32-x64}`. Use these directories only for development and testing.
3. On [Windows x64](testing.md#native-windows-tools), move any existing `assets/tools/windows-x64` aside. Run `python scripts/windows_clients.py`, then `go -C backend test -count=1 ./internal/engines/clienttools` and affected engine tests, including [MySQL row restoration](testing.md#mysql-row-restoration-on-windows). Keep this installation local.
4. Commit refreshed files under `assets/desktop/` with their pins. Change `assets/tools/` only for client updates.

Restore damaged inputs from the same commit before rebuilding. Tool preparation and rename failures preserve previous tool bundles. The application directories are disposable. Fix any build error and rerun the command.

## Images and verification extensions

Pin third-party image digests in Dockerfiles, Compose, the test catalog or [Desktop groups](../backend/internal/lib/testplatform/groups.json). For Desktop check the index digest and each native manifest with `docker buildx imagetools inspect`. Apt packages still use signed distribution repositories and may change between builds.

### PostgreSQL verification images

When raising or adding a [pinned PostgreSQL version](glossary.md), use two commits.

1. Update [postgres_versions.json](../backend/internal/agent/container/postgres_versions.json), the verification Dockerfile base digest and the catalog's `postgres:<major>` together. Remove the old verification image entry if present. Agent tests build locally until publication.
2. After release, add the published `databasus/verification-postgres:<version>` digest to the catalog. Agent tests then use that image.

For recipe-only changes, build locally for affected tests. After release, replace the republished tags' digests. Agents receive updates through [verification image refresh](glossary.md).

### TimescaleDB verification

For each PostgreSQL major, paginate [Docker Hub tags](https://hub.docker.com/v2/repositories/timescale/timescaledb-ha/tags) with `name=pg<major>.`. Keep stable, full, single-major `pg<major>.<minor>-ts<x>.<y>.<z>` images. Verify Toolkit and PostGIS in the [release notes and recipe](https://github.com/timescale/timescaledb-docker-ha/releases), both Linux architectures and index publication dates.

For each major and TimescaleDB patch, select the highest PostgreSQL minor whose index digest qualifies after 14 days. Compare the full eligible set with [timescale_ha.json](../backend/internal/agent/container/timescale_ha.json). Update tags, index digests and the test catalog for affected fixtures. Record cutoff, coverage and exclusions. Run agent container and end-to-end tests.

Before upgrading offline agents, run `docker pull timescale/timescaledb-ha@sha256:<index-digest>` on a connected host of matching architecture. Preserve the index reference during transfer and verify it with `docker image inspect` on the agent. Use the selected HA image even without Toolkit or PostGIS. Only unlisted pairs on supported majors use `timescale/timescaledb:<extension-version>-pg<major>`.

### Verification extensions

Verify standalone downloads against recorded SHA256 values before extraction, installation or execution. The VectorChord fork publishes checksums alongside packages without a signature or attestation. They detect changes after review but cannot authenticate the publisher.

## Run the checks and report the result

Run `mise run verify-deps` with Python from the root or a module directory. This read-only offline check covers mise tool pins and locks, workflow tools, action commits and image digests. CI requires it before release and development publication.

Use static, single-line `install_args` in workflows. List global mise tools by name or exact declared version. Include the exact version for task-only tools.

Check release age and upstream provenance yourself. Check application locks during frozen installation and [coordinate versions](#coordinate-versions-during-the-update) manually. `verify-deps` skips database client and Desktop tool bundle records. Follow [Refresh and build](#refresh-and-build) for those updates. Run frozen installs, [functional tests](testing.md#checking-work), architecture checks, vulnerability scans and secret scans separately.

Report versions or digests, official sources, compatibility effects, coordinated changes, release dates, exceptions, deferrals and EOL lines. Flag uncertain sources or missing dates with reasons. State which checks passed, failed or remain unverified.
