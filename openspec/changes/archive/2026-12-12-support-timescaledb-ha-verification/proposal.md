# Proposal

## Why

[Issue #960](https://github.com/databasus/databasus/issues/960) reports a failed PostgreSQL 16 verification whose visible diagnostic names TimescaleDB Toolkit. The standard TimescaleDB image also lacks PostGIS, which the [reported application](https://github.com/lfdominguez/my-car-tracking-platform/blob/main/migrations/001_init.sql#L86-L89) needs to restore GPS columns, so even a valid backup can fail verification.

## What Changes

- Prefer the official TimescaleDB HA image for **every** logical TimescaleDB backup whose PostgreSQL major and exact TimescaleDB version have a compatible HA image in the agent release. This includes backups made before the agent update and databases that use neither Toolkit nor PostGIS.
- Restore data that depends on PostGIS and Toolkit. Keep rejecting restores that lose dependent objects or data.
- Cover every eligible pair at the documented release cutoff. Keep the exact standard TimescaleDB image for supported majors without a matching HA release. Treat an unavailable selected image as an agent setup failure.
- Exempt both upstream TimescaleDB repositories from startup tag removal even if configured as the verification repository. This preserves locally cached images on offline hosts.
- Keep the restored cluster and the staged archive within the existing disk budget and preserve container isolation.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `backup-verification` gains release coverage rules, automatic selection of a version-matched TimescaleDB HA environment, verification of backups that depend on its extensions and protection for cached upstream images.

## Impact

The change follows `AGENTS.md` and `backend/AGENTS.md`. It affects the verification agent's container management, the test image inventory and preload command, agent and image preparation tests, the glossary and the image maintenance guide. The agent ships a reviewed list of HA images. Operators who pre-pull images or restrict registry access need the selected `timescale/timescaledb-ha` images for mapped versions. These images can require substantially more download and cache space, even for simple TimescaleDB databases. Existing API clients, stored metadata and configuration remain valid.

## Out of scope

- Detecting the source Docker image, inspecting archives to pick an image or adding operator settings.
- Changing backup creation, user-initiated restores into a real database, physical verification or plain PostgreSQL image selection.
- Running a high-availability cluster, building custom images, changing diagnostic filtering or relaxing verification verdicts.
