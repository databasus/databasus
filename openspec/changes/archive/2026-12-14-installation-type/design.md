# Design

## Context

The image selects Docker mode even on a personal computer. Direct launches, Compose and Helm share an image. The browser may run on a different architecture, and Desktop has no container configuration. The backend knows the mode and binary architecture before either the sign-in page or an authenticated session loads.

The reporting job runs independently of the browser. It checks the opt-out before accessing its identity and collecting data. The existing report has an instance-wide list of storage types and a bounded list of active databases.

## Goals / Non-Goals

Determine one installation type per process. Let both startup paths recognize the mode and report current settings without per-database queries. Keep feature visibility, permissions, identity, scheduling, backup behavior and external services unchanged.

## Decisions

### 1. Separate runtime mode from installation method

Only `backend/internal/lib/config` reads the environment. Read `DATABASUS_INSTALLATION_METHOD` from the process independently of the merged settings. A launcher such as mise can export a value from a file. Files opened by the backend itself cannot supply the marker. Compose the type once, including for configuration loads in tests, and pass it to users and telemetry through their dependencies.

| Mode | Source | Accepted methods | Missing or invalid |
|---|---|---|---|
| Docker | Image, Compose or Helm chart | `docker`, `helm` | `docker` |
| Windows x64 Desktop | Launcher | `windows` | `dev` |
| Linux x64 and ARM64 Desktop | Launcher | `deb`, `rpm`, `pacman` | `dev` |

Use the binary architecture from `runtime.GOARCH`. Render amd64 as `x64` only in the new field. Keep `arch=amd64` in telemetry. Exercise the platform and architecture combinations from the [runtime specification](specs/runtime-configuration/spec.md) with a table of inputs.

The chart sets `DATABASUS_INSTALLATION_METHOD=helm` and inherits `DATABASUS_INSTALLATION=docker`. Kubernetes detection would misclassify manual deployments. Changing the mode selector to Helm would prevent startup. Invalid methods fall back safely without exposing the original value or affecting access.

### 2. Extend the responses already used at startup

Define a shared lowercase string pattern with examples in `backend/api/openapi.yaml` so clients need no exhaustive package enumeration. Require `installationType` in `SignInOptions` and `InstanceSettings`. Keep `InstanceSettingsUpdate` separate. Its schema allows extra fields, so a valid PUT containing a different installation type succeeds and applies only editable fields. Regenerate clients and servers. Preserve authentication rules and the agent's version response.

The sign-in page reads public options. Authenticated startup reads settings. Both use the shared `isDesktop` predicate from `entities/users` on their own response. Deriving mode from the current type avoids retaining a stale mode in browser storage or the session after recovery. Keep the existing registration and sign-in choices. Add no hidden test elements or feature gates.

### 3. Display the full type below the version

Remove `CONTAINER_ARCH` from the final image stage, startup script and browser configuration. Keep target architecture arguments needed by build stages. The 60 CSS pixel sidebar is too narrow for the full type, so the shell provides a footer below navigation and content. Keep the version at 0.75rem and the dot at 0.5rem. Only the label may shrink if necessary.

Reserve the second line while settings load or fail. A successful retry fills it. The release lookup can complete first without moving the dot. Show the label in one line and explain its three parts in a tooltip on hover and keyboard focus. Translate the tooltip in all seven dictionaries while preserving the literal type.

### 4. Report storage types per database

Keep the existing selection order and activity rules. Ask backups for the current storage IDs of the first 200 active databases in one batch using the existing configuration list query. Skip the query when the list is empty. Expose only the assignment IDs across the module boundary.

Have `storages.GetStorageTypes` return a mapping by ID using only the ID and type columns. The collector uses the full mapping both for the sorted instance list and for each database. Apply the instance limit independently so a selected type beyond the first 200 global entries still appears in the database record. This avoids reading provider credentials or running one query per database.

Sort each array by code. Two distinct S3 storages yield `["S3","S3"]`. The array length already gives the count. Missing settings or an empty selection yield `[]`. An unresolved assignment fails collection. Never include selection order, IDs, names or addresses.

### 5. Report two independent flags

Read automatic selection and the existence of a manual destination in a single query in `instancebackups`. Return only the boolean and any error. A missing required configuration row is a read error. The automatic flag alone misses manual backups, while checking destination availability misses enabled installations with no usable destinations. Exclusions and delivery results cannot change enablement. Keep HTTP permissions intact.

Use the system sender's `IsConfigured()` check from instance settings for `isEmailConfigured`. The collector needs only the ability to read this flag. An email notifier has separate settings. Never connect to SMTP during collection.

Serialize empty arrays and both boolean values explicitly. Perform reads after opt-out and identity checks. Any read failure ends the attempt without sending and uses the existing backoff. The API still reports installation type when reporting is disabled.

## Screens

The signed-in shell shows muted text in the lower left corner. The asterisk represents the green update link.

```text
+-------------------+
| v3.78.0           |
| server-x64-docker |
| *                 |
+-------------------+
```

The tooltip describes installation mode, processor architecture and installation method. Without an update the third line disappears. Hide the block on narrow screens and on the sign-in page.

## Risks / Trade-offs

- Older charts appear as Docker until upgraded. The marker describes the declared method and cannot prove an image's origin.
- Each of the first 200 active databases adds an array of codes to the payload.
- An enabled installation may have no available destinations. The flag cannot establish backup success or identify who changed the settings.
- A local receiver verifies outgoing JSON. Delivery alone cannot confirm that another service stores the fields.

## Migration Plan

1. Before release, coordinate acceptance of older reports and the added fields with the external service owner. Verify the sender locally here.
2. Ship the API and frontend together. The chart and future Desktop launcher supply the marker. Verify actual packages during Desktop packaging.
3. Roll back by restoring the previous image with its frontend and chart. No migration or new persistent data is required. Existing settings and identity survive.
