# Proposal

## Why

The interface shows only the container architecture under the version and can leave that line blank on Desktop. The interface and anonymous report need one description of the running installation. The existing report lists storage types across the instance without identifying which types each database uses. It also lacks the current Databasus backup and system mail settings.

## What Changes

- Determine `installationType` once at startup. The Helm chart marks the delivery method while preserving Docker mode. Examples include `server-arm64-helm` and `desktop-x64-windows`.
- Include the type in sign-in options and instance settings. Recognize Desktop through either startup path without an extra request.
- Show the full type below the version in the lower left corner, explain it in a localized tooltip and put the green update link on a third line.
- **BREAKING** Remove `CONTAINER_ARCH` from the Docker image, browser configuration and frontend exports. The application reads the full type from the API.
- Send `installationType`, `isInstanceBackupEnabled` and `isEmailConfigured` in anonymous reports. Automatic selection or any manual destination enables Databasus backups. System mail configuration is independent of email notifiers.
- Include sorted `storageTypes` for each active database, including its primary storage. Preserve repeated types and send an empty array when there are no assignments.
- Update the startup documentation, glossary and Helm guide.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `runtime-configuration` defines how mode, architecture and method determine the installation type.
- `frontend-application` covers both startup paths and the label below the version.
- `anonymous-telemetry` specifies the four additions, explicit empty arrays and false values, privacy and opt-out.

## Impact

The change touches backend configuration, the Docker image and startup script, Helm, users, backups, storages, telemetry, the user OpenAPI contract, generated clients and the frontend shell. The root, backend and frontend agent rules apply.

The API responses expand. Request schemas, the agent contract, database schema and existing report fields remain intact. No new dependencies are needed. Older charts appear as Docker. The owner of `metrics.databasus.com` must separately verify acceptance of the additional fields.

### Out of scope

Desktop packaging, Electron startup, macOS releases, hiding features, permissions, backup behavior, scheduling, database activity rules and the 200-entry collection limits remain unchanged. The change adds no user tracking or identifiers. Website changes, external receiver work and publishing a release are outside this change.
