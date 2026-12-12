# Design

## Context

See [the proposal](proposal.md#why) for the failure report. The visible error alone cannot explain the verdict. The agent classifies the entire restore output separately from the diagnostic it sends to the user (`backend/internal/agent/restore/restorer.go:70-86`). The filter cuts off everything from the first sensitive section (`backend/internal/engines/postgresql/logical/pgrestore/failure_diagnostic.go:76-87`). A missing extension with no dependent errors can pass, while a failed table definition cannot (`backend/internal/engines/postgresql/logical/pgrestore/ignorable_errors.go:21-39`). The [application's hypertable migration](https://github.com/lfdominguez/my-car-tracking-platform/blob/main/migrations/013_timescaledb.sql#L9-L25) gives us a concrete reproduction to test. The omitted error in the original database remains unknown.

The backup records the installed TimescaleDB version (`backend/internal/engines/postgresql/logical/timescaledb.go:12-32`). The agent checks the assigned PostgreSQL major against the release's supported majors and passes the TimescaleDB version into container creation (`backend/internal/agent/runner/runner.go:359-369`, `backend/internal/agent/runner/job_execution.go:192-201`). Today the container manager requests `timescale/timescaledb:<extension>-pg<major>` for that pair (`backend/internal/agent/container/job_image.go:102-119`).

## Goals / Non-Goals

Resolve the image before staging the archive, using only the assignment and the agent release. Run one disposable PostgreSQL server. HA denotes the upstream distribution that bundles Toolkit and PostGIS. No replication, cluster manager or network service is needed.

Keep image policy inside `backend/internal/agent/container`. The verification agent rules in `backend/AGENTS.md` and `docs/architecture.md:73,218,509-518` keep server modules out of the agent, put restore policy with its caller and require the Docker Engine API for Docker and Podman. No new module boundary or server dependency is needed.

## Decisions

### Select from a release inventory

Load an embedded inventory alongside the existing PostgreSQL pins when constructing the manager (`backend/internal/agent/container/manager.go:66-81`, `pinned_postgres_versions.go:13-35` in the same directory). Keep the two inventories separate. The standard PostgreSQL pin is a single minor per major, while [upstream HA tags](https://github.com/timescale/timescaledb-docker-ha#readme) specify both a PostgreSQL minor and a TimescaleDB patch. A historical TimescaleDB version may exist only on an older minor. Requiring the current PostgreSQL minor would discard those matches. A floating tag such as `pg16` could start a different TimescaleDB version.

Store exact single-major HA tags and their immutable multi-platform index digests. Derive the lookup key from each tag's PostgreSQL major and full TimescaleDB version. Build references under the fixed official repository. Reject duplicate keys, unsupported majors, noncanonical tags and invalid digests when loading the inventory. An invalid inventory is a release defect. Treating it as an empty list would hide the defect. Use a typed lookup on the manager, with no mutable package state or runtime registry search.

For the initial inventory and subsequent dependency updates, enumerate all pages of the [publisher's tags](https://hub.docker.com/r/timescale/timescaledb-ha/tags) across all majors the agent verifies. Keep one stable full distribution per exact pair with both Linux amd64 and arm64 manifests and the bundled extensions. Exclude moving aliases, OSS-only, builder, multi-major, staging and pre-release variants. Choose the highest eligible PostgreSQL minor for each pair. Confirm digest publication dates and apply `docs/how-to-upgrade-deps.md:52-80`. Record the inventory cutoff, coverage by major, exclusions and any deferrals in the change during implementation. Repeat the procedure in the dependency guide so maintainers can add new pairs. An inventory limited to the reported PostgreSQL 16 combination would leave other eligible backups on the smaller image.

Use [pg16.16-ts2.32.0](https://hub.docker.com/v2/repositories/timescale/timescaledb-ha/tags/pg16.16-ts2.32.0) as the regression fixture. Docker Hub lists both architectures and a November 19, 2026 publication. The [standard counterpart](https://hub.docker.com/v2/repositories/timescale/timescaledb/tags/2.32.0-pg16) exists as well. Recheck the manifests before pinning. This example does not assume the reporter's exact extension version. Keep fixture digests in the existing test catalog (`backend/internal/lib/testimages/image.go:26-56`). Validate the production inventory offline through the container package tests and compare the fixture's selected index against its catalog record. Production must not import test fixtures.

### Preload the references the tests actually request

The test launcher resolves a platform digest (`backend/internal/lib/testimages/image.go:26-56`). The HA restore target uses a multi-platform index digest. The preloader currently selects only the standard TimescaleDB repository and emits the native platform reference (`mise-tasks/backend/pull-testcontainers:20-33`). Adding an HA catalog record alone would skip it. Pulling only the native manifest would also leave the agent's exact index reference unresolved on some hosts.

Use the PostgreSQL 16 pair above for both automatic triggers, with the HA source for the GPS case and the standard source for the scheduled case. Pin both sources. For each distinct HA target used by the end-to-end suite, include its release reference in the test catalog, including the PostgreSQL 17 target if its existing fixture matches a release entry. Keep the fixture set aligned with the release inventory through an offline consistency check. Select both TimescaleDB repositories in the preloader. Pull the native source references and the exact HA index references the agent requests, using the existing retry and failure handling. Limit preloading to the test fixtures, since downloading the entire release inventory would fetch historical images that no test starts.

The preparation test at `scripts/native_release_test.py:350-412` currently reduces pulled references to catalog keys. Check the original references as well on both simulated architectures. A key alone cannot distinguish the two digests.

### Choose once per assignment

Check the assigned major first as required by `backend/internal/agent/runner/runner.go:359-369`. An unsupported major fails setup before any image request. For supported majors, use the existing TimescaleDB branch for every nonempty extension version. A match selects HA even if a standard image is cached. An absent key retains the standard exact reference. Neither path uses the configurable PostgreSQL repository, the official PostgreSQL fallback or the verification repository refresh (`backend/internal/agent/container/job_image.go:82-125`). Archive inspection would require staging the dump before choosing its container. Recording extension usage in new backups would leave old backups without that information.

Keep local-first image acquisition through the engine (`backend/internal/agent/container/dockerengine.go:84-105`). A pull or startup failure follows the existing setup error path before restore (`backend/internal/agent/container/manager.go:132-190`). Switching to standard after a failed HA pull could misclassify an infrastructure failure as an invalid backup. Do not change plain PostgreSQL or physical job selection.

### Protect the upstream caches

Startup currently exempts only official PostgreSQL from cleanup of the configured repository (`backend/internal/agent/container/superseded_images.go:23-51`). If an operator configures either TimescaleDB repository, its extension tags can be removed because they do not match PostgreSQL minor tags. Extend the exemption to both upstream repositories. Compare normalized repository names using the existing rules in `backend/internal/agent/container/image_repository.go:7-26`. Literal string comparisons would miss equivalent Docker Hub names. Keep cleanup for other custom repositories. Define the two TimescaleDB distributions in `docs/glossary.md` alongside the existing verification terms at lines 125-127.

### Measure the cluster where HA creates it

The [HA image](https://github.com/timescale/timescaledb-docker-ha/blob/master/Dockerfile) keeps its cluster under `/home/postgres/pgdata`. The agent currently sums `/var/lib/postgresql` and `/tmp` using an in-container disk probe (`backend/internal/agent/container/container.go:46-80`). Carry the selected image's data root into the container handle. For HA count `/home/postgres/pgdata` and `/tmp` exactly once. Keep the existing roots for standard TimescaleDB, plain PostgreSQL and physical containers. Check the actual data directory against the HA root at startup before accepting a restore. Fail setup if the directory falls outside it. A missing path would otherwise cause repeated probe errors that the watcher treats as transient (`backend/internal/agent/runner/diskwatch.go:36-62`).

Keep the image's writable data directory. Overriding it assumes that every historical HA image makes the alternative path writable for the database user. Summing both possible roots can also fail when one is absent. Require a successful initial disk probe before handing the HA container to the runner. The existing watcher still cancels work at the assigned ceiling and reports the logical budget failure (`backend/internal/agent/runner/job_execution.go:87-126`). Shared image layers remain outside the per-job budget.

### Check the environment before restoring

After readiness, use the existing in-container database connection to check the actual PostgreSQL major, installed TimescaleDB version, availability of PostGIS and Toolkit, and data directory on HA. Ensure TimescaleDB is installed before checking its version, using the existing idempotent extension creation if necessary. A mismatch fails setup before the archive runs. This avoids silently accepting an image whose default extension or layout differs from its tag. Keep the standard pre-restore and post-restore steps and one restore job (`backend/internal/agent/runner/job_execution.go:294-318,430-452,513-516`). The extension check cannot prove the data will restore, so the existing verdict and statistics checks still apply.

Keep the unprivileged user, empty capabilities, network isolation, resource limits and cleanup labels from `backend/internal/agent/container/manager.go:154-173,212-242`. Use the image's PostgreSQL entrypoint. Running privileged startup scripts or exposing a service would weaken the existing trust boundary. Exercise startup and cleanup with a real container.

### Test the real triggers and disk limit

The existing helper starts a manual run (`backend/internal/app/apptest/verification.go:92-105`). For automatic cases use the configuration API and the scheduler or backup completion paths demonstrated in `backend/internal/modules/verification/scheduler_test.go:19-55,228-260`. Find the generated verification by backup ID and trigger. Hold the backup stream while inspecting its container as in `backend/internal/agent/e2e/restore_container_test.go:35-60`, then release it and check the reported data.

Keep all real container checks in the agent end-to-end suite. The unit runner excludes that suite (`mise-tasks/agent/test:6-9`). The disk watcher probes immediately and then every three seconds (`backend/internal/agent/runner/diskwatch.go:36-62`, `backend/internal/agent/runner/runner.go:93`). A tiny limit could fail before staging. Use a compressible dataset and a test-controlled database lock on a later restore step so the restored rows remain measurable until the watcher trips. Observe the active restore and the cluster's growth in the container. A delay or a failure message alone cannot prove which stage reached the limit.

## Risks / Trade-offs

- **Larger downloads and cache**. An agent fetches each missing digest once. Hosts with restricted registry access must pre-load the exact HA references. A cached standard image alone no longer covers a mapped pair.
- **New upstream versions**. A release only knows the pairs reviewed at its cutoff. Publish the refresh procedure and report uncovered pairs. Never round an extension version to a nearby patch.
- **Extension compatibility**. A dump may depend on features newer than the bundled Toolkit or PostGIS. Keep the failure when an object cannot be restored. Prove the supported case with a populated geography hypertable, a spatial index and a view that calls a Toolkit aggregate.
- **Platform differences**. Check both manifests. Record the native platform used for runtime tests separately. An amd64 pass cannot demonstrate arm64 execution.

## Migration Plan

Ship the inventory with the agent update. Existing backups require no rewrite. Before upgrading an offline agent, pre-load the HA references needed for its backups. Rolling back the agent release restores standard image selection. Previously fetched HA images remain in the host cache.

## Verification evidence

On Linux amd64, the PostgreSQL 16.16 source installed TimescaleDB 2.32.0, PostGIS and Toolkit. Its 20 GPS rows yielded a mean speed of 10.5. Before the fix the after-backup run reached the standard image and failed with pg_restore exit code 1. The filtered diagnostic reported missing Toolkit. The standard image lacked both extension control files.

### Initial inventory at 2026-12-12 00:00 UTC

Reviewed all 3,414 Docker Hub tag results filtered by `pg<major>.` for majors 12 through 19, including every page for each filter. Checked the [publisher's releases](https://github.com/timescale/timescaledb-docker-ha/releases) and full image recipes from the [first arm64 release](https://github.com/timescale/timescaledb-docker-ha/blob/v1.9.0/Dockerfile) onward for Toolkit and PostGIS. Extension availability is also checked at runtime. Of 328 canonical tags, 59 lacked both required platforms together and 10 were too recent. Moving aliases, revision suffixes, development, OSS, builder, compiler, staging and multi-major variants do not qualify. No age exceptions.

| PostgreSQL | 12 | 13 | 14 | 15 | 16 | 17 | 18 | 19 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Eligible pairs | 1 | 5 | 17 | 46 | 55 | 46 | 27 | 0 |

PostgreSQL 19 had no exact releases. PostgreSQL 17 with TimescaleDB 2.17.0 has no exact HA match. The standard PostgreSQL 16 fixture was published November 12 and the HA fixture November 19. Defer TimescaleDB 2.32.1 for PostgreSQL 16–18 until December 15 after 19:13 UTC, 2.32.2 and 2.32.3 for those majors and 2.28.5 for PostgreSQL 15 until December 24 after 21:36 UTC.

An independent grouping of the Docker Hub records by major and extension version, taking the numeric maximum eligible minor, matched all 197 inventory entries including their index digests. No missing or extra pairs.
