# Design

## Context

See proposal.md for the motivation.

**The image recipe.** `backend/cmd/verification-agent/images/postgres/Dockerfile` pins one VectorChord version, `ARG VCHORD_VERSION=1.1.1` (line 29). It downloads `postgresql-<major>-vchord_<version>-1_<arch>.deb` from `tensorchord/VectorChord` only when `PG_MAJOR` is between 14 and 18 (line 97). It looks the file name up in `vectorchord.sha256`, checks the SHA256 before `apt-get install` (lines 102-105) and appends `vchord` to `shared_preload_libraries`. `scripts/verification_extension_pins.py:16-19` requires a checksum line for every major from 14 to 18 and both architectures of that one version.

**Upstream state, checked on 2026-12-06.**

- `tensorchord/VectorChord` now redirects to `supervc-stack/VectorChord`. Its latest release is 1.1.1 (2026-02-28), with packages for 14 to 18 and none for 19. Its last commit is from April 2026.
- `pgsty/vchord` is a fork by Pigsty. Its description reads "VectorChord fork by PGSTY", and GitHub does not mark it as a fork. Release 1.5.0 was published on 2026-11-24 by `Vonng`. It has `.deb` packages for 15 to 19 on amd64 and arm64, each with a `.sha256` file in the same release, and no build for 14. The repository has no artifact attestations.
- Immich's `immich-app/base-images` installs VectorChord from `pgsty/vchord` for 15 to 19 and from `tensorchord/VectorChord` 1.1.1 for 14.
- All ten 1.5.0 packages for 15 to 19 were downloaded, and their SHA256 matched the published `.sha256` files.
- Both packages for PostgreSQL 18 have the same package name, `postgresql-18-vchord`, and install the same `vchord.so` and `vchord.control`. The 1.5.0 package adds a dependency on `postgresql-18-pgvector`, which the image already installs.
- The extension scripts of 1.5.0 contain every function, type, operator, operator class and access method of 1.1.1. The upgrade scripts from 1.1.1 to 1.5.0 only add objects, mostly operator classes for filter columns of a `vchordrq` index.

**Compatibility, checked on 2026-12-06 with Immich's PostgreSQL 18 images.**

- A database on VectorChord 1.1.1 had a table and a `vchordrq` index with the options Immich uses. Its `pg_dump -Fc` restored into PostgreSQL 18 with VectorChord 1.5.0 under `pg_restore --exit-on-error` without errors. The extension was created as 1.5.0, all 200 rows were present, and the planner used the index.
- `CREATE INDEX ... USING vchordrq (embedding vector_l2_ops, tenant_id)` succeeds on 1.5.0 and fails on 1.1.1 with `access method "vchordrq" does not support multicolumn indexes`. A backup of an Immich-like source on 1.5.0 that uses such an index cannot restore into an image that keeps 1.1.1.

**How the agent obtains an image.** `ensureJobImage` (`backend/internal/agent/container/job_image.go:35-74`) calls `EnsureImage`. That method downloads only a tag that is missing locally (`dockerengine.go:83-89`). When `EnsureImage` fails, the agent falls back to the official `postgres:<minor>` image, except when the official repository is configured or the job restores a TimescaleDB backup (`stockFallbackImage`, `job_image.go:86`). A physical verification calls `EnsureImage` too, probes the started container for `zstd`, and pulls the tag a second time when `zstd` is missing (`physical_image.go:46-75`). That second pull exists only because a stale local copy never refreshes.

**Agent lifetime.** `start.Run` creates one `container.Manager` per process (`backend/internal/agent/start/start.go:64`). After a background upgrade the process replaces itself through `syscall.Exec` with the same PID (`start.go:143-152`), so state held by the manager starts empty after every upgrade and every restart.

**Release and tests.** The release builds the images for 12 to 19 and publishes each under `:<minor>`, `:<major>` and `:<major>-v<version>` (`.github/workflows/ci-release.yml:1456-1581`). Agent end-to-end tests restore into the published image that the test-image catalog records for the pinned minor (`backend/internal/agent/e2e/verification_images_test.go:58-82`). That published `19.0` image has no `vchord`, so a test that needs `vchord` builds the image from the recipe through `provideRecipeVerificationImage` (lines 84-96).

**Constraints.** `backend/AGENTS.md`, "Verification agent": the agent imports only `lib`, `engines` and the generated agent client, and talks to containers only through the Docker Engine API. Its "Logging" rules fix the warning's shape, and its "Errors" rules put new errors into `errors.go`. The root `AGENTS.md` puts each concept in its own file. `docs/how-to-upgrade-deps.md` sets the fourteen-day waiting period and the checksum rules for standalone verification extensions.

## Goals / Non-Goals

**Goals:**

- One VectorChord version per major, chosen so that the image is never older than what common sources run.
- A recipe fix that keeps the same PostgreSQL minor reaches every agent after its next start.
- The issue's failure reproduced by an end-to-end test that fails before the change.

**Non-Goals:**

- Detecting the VectorChord version of a source.
- A verification image refresh while an agent keeps running.
- Authenticating the fork's packages beyond the recorded SHA256.

## Decisions

### VectorChord 1.5.0 from the Pigsty fork for 15 to 19, 1.1.1 from the original project for 14

The recipe takes VectorChord 1.5.0 from `pgsty/vchord` for majors 15 to 19 and keeps 1.1.1 from `tensorchord/VectorChord` for 14. The fork is the only source with a PostgreSQL 19 build, and Immich, the main source of VectorChord databases, installs exactly this split.

Rejected alternatives:

- **The fork for 19 only, 1.1.1 for 14 to 18.** The change would be smaller, but Immich already ships 1.5.0 on PostgreSQL 18. A backup that uses an index with a filter column then fails to restore into 1.1.1, as the compatibility check above showed.
- **Both versions in one image.** Both packages have one name and install the same files, so the second replaces the first. The server also loads one `vchord.so` through `shared_preload_libraries`, and `pg_dump` writes `CREATE EXTENSION` without a version. Any image creates the extension in its single installed version.
- **One image per VectorChord version.** The agent would need the source's extension version before choosing an image, plus a new tag scheme and release matrix. 1.5.0 already restores 1.1.1 backups, so the extra images buy nothing.
- **Building VectorChord from source.** The image build would need a Rust toolchain, pgrx and LLVM for each major and architecture, which adds build time and inputs for no benefit over a checksummed release package.
- **The Pigsty apt repository.** It would let one third-party repository supply any package of the image. A single release file pinned by SHA256 limits the trust to one artifact.
- **Waiting for the original project.** It has published no release since February and no PostgreSQL 19 build.

### The recipe names a version and a source per major

The recipe keeps two pairs of arguments: `VCHORD_VERSION_PG15_PLUS=1.5.0` with `VCHORD_RELEASES_URL_PG15_PLUS=https://github.com/pgsty/vchord/releases/download`, and `VCHORD_VERSION_PG14=1.1.1` with `VCHORD_RELEASES_URL_PG14=https://github.com/tensorchord/VectorChord/releases/download`. Majors 15 to 19 use the first pair, and 14 uses the second. The bounds stay numeric comparisons, so a future major still needs only its stage and, once the fork builds for it, a raised upper bound. `vectorchord.sha256` keeps one line per file. The file names already carry the version, so one list holds both versions without ambiguity. `scripts/verification_extension_pins.py` reads both versions from the recipe and requires lines for 14 with 1.1.1 and for 15 to 19 with 1.5.0, on both architectures.

Rejected alternative: **one version argument with a per-major lookup table in shell.** It hides which version each major gets, and the pin check would have to parse the table.

### The agent performs a verification image refresh on the first use of a tag in a process

A verification image refresh is the agent's single download of a verification image tag from its verification image repository on the first use of that tag after the agent starts, even when a local copy exists. The term is added to `docs/glossary.md`, and the artifacts use it for this concept only.

The container manager owns a `verificationImageRefresh` in `backend/internal/agent/container/verification_image_refresh.go`. It records in memory which tags it has refreshed since the process started. On the first use of a tag from the agent's verification repository, it pulls the tag through the Docker Engine API and records the tag. Later uses in the same process go through `EnsureImage`, which takes the local copy. The record starts empty in every process, so an upgrade, which re-executes the process, and any restart perform the refresh again. It applies to the Databasus repository and to a repository the owner configured. It does not apply when the official PostgreSQL repository is configured, to the official image the agent falls back to, or to TimescaleDB images. Those tags belong to their publishers and are not republished by a Databasus release.

When the pull fails and a local copy exists, the refresh logs a warning with the image and the error, and the job restores into the local copy. When the pull fails and no local copy exists, the existing fallback to the official image applies. A failed refresh is recorded like a successful one, so an unreachable registry costs one refresh attempt per tag and process, not one per verification. Without a local copy a later job still downloads the missing tag through `EnsureImage`, as today. Concurrent first uses of one tag may both pull it, and Docker serves the second from the layers the first fetched.

**The replaced image.** Before the pull, the refresh reads the image ID behind the local tag. When the pull moves the tag to a different ID, it removes the previous image by ID without force. Docker refuses that removal while a container uses the image or another tag points to it. The refresh then logs a warning and leaves the image, and the job proceeds. Without this step, every refresh after a republished release would leave an untagged image of over a gigabyte that `removeSupersededVerificationImages` never sees, because it lists tags only (`superseded_images.go:19-31`).

Logical verification (`ensureJobImage`) and physical verification (`startPhysicalContainer`) both call the refresh. The physical path then drops its second pull on a missing `zstd`, because a stale copy is already refreshed on first use. A refreshed image without `zstd` fails the attempt as before, with the same message.

Rejected alternatives:

- **Pull on every verification.** Each verification would query the registry, and Docker Hub rate limits are shared with everything else on the host. A busy agent verifying many databases would spend that budget for nothing.
- **Pull every pinned tag at startup.** An agent would download eight images of over a gigabyte each on every start, including majors it never verifies. Refreshing on first use touches only the majors that appear.
- **A Databasus version label on the image, compared with the agent's version.** The release workflow would have to stamp it, recipe builds in tests and owner-built images would carry no label, and a missing label would mean either a pull on every verification or no refresh at all. The in-memory record reaches the same result with no image or release change.
- **Addressing the image by digest from the agent release.** The agent binaries are built inside the application image (`Dockerfile:52-72`, job `push-image`), in parallel with `push-verification-image`, so no digest exists when the agent is built. Embedding digests would serialize the release, and configured repositories would need their own digests.
- **Restoring into the `:<major>-v<version>` tag.** Configured repositories and the official fallback publish only `<major>.<minor>` tags.
- **Asking owners to remove the image by hand.** Only owners who read the release notes would get the fix, and the next recipe fix would need the same instruction.

### The end-to-end tests reproduce the issue through a local registry

A new scenario reproduces the issue as reported. A registry container from the test-image catalog serves the agent's configured repository. The Docker Engine API pushes a local reference, so the order matters:

1. Tag the recipe-built 19 image as `<registry>/verification-postgres:19.0` and push it.
2. Build an image without `vchord` from the catalog's `postgres:19.0` with a label unique to the test, tag it under the same local reference and remove its build tag. The registry keeps the fixed image, and the host's only tag of the stale image is now the pinned one, as on a host where an earlier agent pulled it. The stale image is the test's own, so the refresh removes it without touching the shared `postgres:19.0` image that other tests use, and the scenario asserts that the stale image ID is gone after the verification. This runs the real `DockerEngine.RemoveUntaggedImage`, which the unit tests reach only through the fake engine.
3. Check that the local tag resolves to the stale image ID before the agent starts.

An agent configured with that repository then verifies a PostgreSQL 19 backup whose source runs from the recipe-built 19 image and has a `vchordrq` index with a filter column. Before the change, the agent restores into its stale local copy and the verification fails on the missing extension. After the change, it performs the verification image refresh and the verification completes and reports the vector table with its row count. This scenario also covers the spec scenario "Verify a PostgreSQL 19 backup with VectorChord indexes", so there is no separate PostgreSQL 19 VectorChord scenario. Docker treats a registry on `127.0.0.1` as insecure by default, so the test needs no daemon configuration. The registry helper lives in `backend/internal/lib/testcontainers`, where `docs/testing.md` keeps container fixtures.

Two more `TestVerifyBackup` scenarios cover PostgreSQL 18. Each builds its target image from the recipe:

- VectorChord 1.1.1: the source runs from the published `databasus/verification-postgres:18.7` image, which the catalog already records and which carries 1.1.1.
- VectorChord 1.5.0 with a filter column: the source runs from the recipe-built 18 image.

**What shows that `vchord` was restored.** The verification report has no field for skipped extensions. A `vchordrq` index cannot be created without the extension, and a failed index is not an ignorable error, so a completed verification of a backup with such an index already shows that the extension and the index were created. Every VectorChord scenario also asserts that the report's `pg_restore` exit code is 0. A restore that skips an unavailable extension exits with 1 even when the agent counts the error as ignorable, so a missing `vchord` cannot hide behind an ignorable error. The extension version after the 1.1.1 restore is the image's only installed version, 1.5.0. Task 1.1 checks that version in the built image, because the report does not carry it.

The 1.1.1 scenario also asserts that its source reports `extversion` 1.1.1. Step 3 of the migration plan later moves the catalog record of `databasus/verification-postgres:18.7` to the republished image with 1.5.0. The assertion then fails loudly instead of letting the scenario silently stop testing an older version, and the scenario must take a source that still carries 1.1.1.

The spec scenario "An upgrade starts a new run" has no test of its own. The record of refreshed tags is a field of the `Manager`, which `start.Run` builds once per process. A self-upgrade replaces the process through `syscall.Exec`, which the self-upgrade end-to-end test already covers, and an exec'd process cannot inherit memory from the old one. A test would need a second published release with a different pinned minor or a republished tag in a registry the upgraded agent reads. That costs a full upgrade run per scenario and would only show that a new process starts with empty memory.

The unit tests of image selection (`job_image_test.go`, `physical_image_test.go`) keep their fake engine and gain the refresh cases from the spec: first use pulls, a later use does not, a failed pull with a local copy uses it, logs one warning with the image and the error and is not retried, a failed inspection followed by a failed pull leaves the decision to `EnsureImage`, which takes a local copy when there is one, the official and TimescaleDB repositories are not refreshed, a replaced image is removed by ID and a refused removal only logs a warning, and a physical image without `zstd` is not pulled a second time.

Rejected alternatives:

- **Only unit tests with the fake engine for the refresh.** They prove the decision but not that a real Docker daemon moves a local tag on pull. The issue is exactly that difference.
- **Third-party Immich images as sources.** They would add container images to the catalog that the published Databasus 18.7 image and the recipe build already cover.

### The waiting period is shortened as a critical fix

VectorChord 1.5.0 was published on 2026-11-24, and its fourteen-day period ends on 2026-12-08. The guide allows a release from its official source sooner when it fixes a defect that breaks verification. Every verification of a PostgreSQL 19 database with VectorChord fails today, so the change takes 1.5.0 early. The commit names the reason, the release, its publication date and how many days the period was shortened. If the work is committed on or after 2026-12-08, no exception is needed and the commit says so instead. "Official source" here means the fork's own GitHub release, and the guide's source table records that this source is a fork.

### A first source cluster is created behind the database row lock

The first runs of the end-to-end verification tests under full load exposed a deadlock on the server. It was flaky and unrelated to VectorChord. A physical database gets its first source cluster from whichever comes first: the first backup or the first WAL session. A starting backup locks the database row and creates the cluster in the same transaction. A WAL session inserted the cluster without that lock. Its insert held a pending row of the unique index of current clusters and then waited for the database row in the foreign key check. Meanwhile, the backup waited for that pending row. PostgreSQL broke the cycle by aborting the backup start, and the scenario failed with `no_restorable_backup`.

`SourceClusters.GetCurrent` now creates a missing cluster in a transaction that first takes the same database row lock through `LockDatabaseForBackup`. Every creator then queues behind that lock, and the second one finds the row the first one created. Reading an existing cluster takes no lock, so the common path does not change. The test "creates one first source cluster when two requests need it at once" reproduces the order deterministically. The backup side holds the lock, the second creator goes through the real `GetCurrent`, and the backup inserts only after the second creator waits. Without the fix the test fails with `deadlock detected`.

Rejected alternative: retrying the backup start on a deadlock. A retry hides the conflicting lock order instead of removing it.

## Risks / Trade-offs

- [The fork is maintained by a third party, not by the VectorChord authors] → The package is pinned by SHA256, so a replaced file fails the build. The guide states that the checksum comes from the same release and proves no authorship. The 14 image keeps the original project's package.
- [A future fork release changes the extension in a way old backups cannot restore into] → A version raise goes through the dependency guide, and the 1.1.1 end-to-end scenario fails on such a break.
- [The fork stops building a major the image supports] → The recipe's numeric bounds and the pin check name the gap at the next raise, and the build fails on a missing checksum line instead of shipping an image without `vchord`.
- [Every agent start now contacts the registry once per verified major] → One manifest request per tag and process, made only when a verification needs that tag. Air-gapped agents with a local copy keep working and log one warning per tag.
- [Agent end-to-end scenarios now attempt a verification image refresh of their unique repository, which no registry serves] → The pull fails, the local copy is used, and the warning appears in the agent log. These scenarios also cover the refresh-failure path for free. A run without network fails the pull just as fast.
- [Two concurrent first uses of one tag download it twice] → Docker deduplicates layers, so the second download transfers only the manifest.

## Migration Plan

1. The release publishes the images for 15 to 19 again under their existing tags, and the agent of the same release performs a verification image refresh on the first use of each tag.
2. Agents of older releases keep their local copies until they upgrade. Upgrading is the documented path, and no manual step is required.
3. A later commit refreshes the test-image catalog records of the republished tags, as the guide describes for published images. Until then, tests that use the catalog records restore into the previous images, which is valid for scenarios without VectorChord.
4. Rollback: reverting the recipe and the agent change restores the previous behavior. An agent that already pulled the new image keeps it until the next pinned minor, and that image remains valid for every backup the old one restored.
