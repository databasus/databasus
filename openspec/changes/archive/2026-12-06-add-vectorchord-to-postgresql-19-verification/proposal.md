# Proposal

## Why

Every verification of a PostgreSQL 19 backup that uses VectorChord fails. Immich is the common case: it ships PostgreSQL 19 with VectorChord 1.5.0, and the PostgreSQL 19 verification image has no `vchord` extension. Without the extension, `pg_restore` cannot create the vector indexes, so the restore is incomplete and the verification is reported as failed (issue #956).

Publishing a fixed image is not enough on its own. An agent that already holds `databasus/verification-postgres:19.0` keeps restoring into that local copy, because it downloads a tag only when the tag is missing. A fix to the image recipe that keeps the same PostgreSQL minor therefore never reaches existing agents. This already forced a separate workaround when the image gained `zstd`.

## What Changes

- The verification images for PostgreSQL 15 to 19 carry VectorChord 1.5.0 from `pgsty/vchord`, the fork maintained by Pigsty. The original project (`tensorchord/VectorChord`, now `supervc-stack/VectorChord`) has published nothing after 1.1.1 and has no PostgreSQL 19 build. Immich installs the same fork. 15 to 18 move from 1.1.1 to 1.5.0, so the images restore backups of sources that run 1.5.0 and use its new index features, such as an index that also filters by an integer column. Backups made with older VectorChord versions keep restoring, because `pg_restore` creates the extension in the image's version and 1.5.0 contains every SQL object of 1.1.1.
- The PostgreSQL 14 image keeps VectorChord 1.1.1 from the original project, because the fork does not build for 14.
- The recorded SHA256 list covers the 1.5.0 packages for 15 to 19 and the 1.1.1 packages for 14. The pin check reads both versions.
- The agent performs a verification image refresh: on the first use of a verification image tag after it starts, it downloads the tag again from its verification image repository, so the host's copy follows what the release published. When the download moves the tag to a different image, the agent removes the previous image unless a container or another tag still uses it. A self-upgrade restarts the agent, so the first verification after an upgrade gets the current image. When the download fails and a local copy exists, the agent restores into the local copy and logs a warning. Later verifications in the same agent run use the local copy without downloading. Official PostgreSQL and TimescaleDB images are not downloaded again.
- The physical verification drops its own repeated download of an image without `zstd`, because the refresh on first use already covers a stale copy. An image that still lacks `zstd` after the refresh fails the attempt as before.
- `docs/glossary.md` defines the verification image refresh.
- The dependency guide names the fork as the source of VectorChord for 15 to 19 and says that its published checksums come from the same release as the packages, without a signature.

Nothing is **BREAKING**. No API, configuration or schema changes.

## Out of scope

- rum, mysql_fdw, tds_fdw and documentdb for PostgreSQL 19. PGDG still has no PostgreSQL 19 build of them.
- VectorChord for PostgreSQL 12 and 13, which no VectorChord release builds.
- Choosing an image by the VectorChord version of the source, or carrying several VectorChord versions per major.
- Refreshing images on a schedule, or while an agent keeps running without a restart.
- Refreshing official PostgreSQL images the agent fell back to and TimescaleDB images.
- Raising any pinned PostgreSQL minor.
- Moving other extensions to sources outside PGDG.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `backup-verification`: the PostgreSQL 19 verification restores VectorChord backups, the verification images for 14 to 19 restore backups made with the same or an older VectorChord version, and the agent performs a verification image refresh on the first use of a tag after a start and removes the image the refresh replaced.

## Impact

- Answers to the root `AGENTS.md` and `backend/AGENTS.md`, including its "Verification agent" rules.
- Image recipe: `backend/cmd/verification-agent/images/postgres/Dockerfile` and `vectorchord.sha256`.
- Dependency checks: `scripts/verification_extension_pins.py` and `scripts/verification_extension_test.py`.
- Agent: `backend/internal/agent/container` (image selection for logical and physical verification).
- Tests: agent end-to-end tests in `backend/internal/agent/e2e` and unit tests of image selection.
- Documentation: `docs/how-to-upgrade-deps.md` and `docs/glossary.md`.
- Dependencies: VectorChord 1.5.0 is a new upstream source for a binary installed into a published image. The release publishes the images for 15 to 19 again under their existing tags, and the test-image catalog records of those tags are refreshed after that release, as the guide describes for published images.
- Release timing: VectorChord 1.5.0 was published on 2026-11-24, so its fourteen-day waiting period ends on 2026-12-08. If the work is committed before that date, the change takes it earlier as a critical fix of broken verification, as `docs/how-to-upgrade-deps.md` allows. From 2026-12-08 on, no exception is needed.
