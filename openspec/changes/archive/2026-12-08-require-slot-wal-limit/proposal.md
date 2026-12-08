# Proposal

## Why

Every physical backup holds a replication slot on the source. A full or incremental backup creates one for the time it runs, and continuous WAL streaming keeps one permanently. While a slot exists, PostgreSQL keeps every WAL file the slot has not released. If Databasus crashes during a backup, stops for a long time or is removed, the slot stays behind and its WAL grows until the source's disk is full and the database stops. Databasus's own cleanup and slot rebuild cannot help then, because they run only while Databasus runs. Only the source's `max_slot_wal_keep_size` setting bounds this, and today a missing limit is only a notice on the monitoring tab of a streaming database.

## What Changes

- A physical PostgreSQL database is not created, and its name, settings or notifiers are not saved, until its source has a slot WAL limit, which is any `max_slot_wal_keep_size` other than `-1`. This holds for every physical backup type. Every connection test of a physical database fails with a new reason, `NO_SLOT_WAL_LIMIT`, and the create and update operations answer with a new problem code, `slot_wal_limit_missing`, so the interface can explain it in the user's language. Copying a database, moving it to another workspace and saving its backup config do not connect to the source and are not refused.
- **BREAKING** for saved physical databases whose source has no limit: after the upgrade, any change of such a database, even a rename, is refused until the limit is set, and its connection test fails. Its backups, its WAL stream and its scheduled healthcheck keep running, because they do not check the limit.
- Databasus never changes an existing limit. Any value other than `-1` is accepted as it is.
- Databasus proposes a limit sized from the database: a quarter of the total size of the cluster's databases, at least 10 GB, rounded up to whole gigabytes. A full backup needs the WAL written while it runs, and that grows with the size of the database.
- Two new operations, mirroring the limited user ones:
  - checking the slot WAL limit of a source reports whether a limit is set, the proposed limit, whether the connecting user may set it, whether other slots exist, whether another slot already holds more WAL than the proposed limit, and whether the source is a managed PostgreSQL service;
  - setting the slot WAL limit makes Databasus set `max_slot_wal_keep_size` to the proposed limit and reload the configuration, with the connecting user's rights. It records an audit event.
- The connection form opens a dialog that explains the failure to a junior DBA or a developer who has not met replication slots before. It recommends the proposed limit and says why that size. The user picks where PostgreSQL runs: a single server, Patroni, CloudNativePG or a cloud provider. Each choice shows its own commands with the proposed limit, and "Check again" in the dialog reruns the connection test. Only the single server choice offers a button that sets the limit, and only when the connecting user may set it and no other slot would lose its WAL. A warning about replicas appears only when the source has other slots. There is no way to skip the requirement.
- In the creation wizard, the connection test runs with the credentials the user entered, before the replication-only user step replaces them. So the limit is set while the administrator's rights are still available.
- A physical backup that fails because the slot WAL limit dropped its slot says so in its fail message and names `max_slot_wal_keep_size` as the setting to raise. A limit can become too small as the database grows, and the generic message of the backup tool does not point to it.

No API break: the operations are new, and the new failure code extends an enum the frontend already handles by code.

## Capabilities

### New Capabilities

- `physical-backups/slot-wal-limit`: when Databasus requires a server-side limit on the WAL a replication slot may hold, how it proposes, checks and on request sets the limit, what it never changes, and how a backup reports a slot the limit dropped.

### Modified Capabilities

- `frontend-database-connection`: the connection form opens a dialog that explains the missing slot WAL limit, recommends a limit and gives instructions for each platform and, where possible, a button that sets it.
- `frontend-database-screens`: the settings screen of a saved physical database shows a notice when its test or a save meets a missing slot WAL limit, with an action that opens the same dialog.
- `workspace-access`: a member may also check and set the slot WAL limit of the workspace's databases.
- `databases`: checking and setting the slot WAL limit join the operations that only a user who may change databases can run with stored secrets.
- `secret-handling`: checking and setting the slot WAL limit follow the resource address rule for stored secrets.

## Out of scope

- Stopping backups or WAL streams of a saved database without a limit, and checking the limit in the scheduled healthcheck. The existing "no slot WAL limit" notice on the monitoring tab stays unchanged and gets no link to the new instructions.
- Copying a database, moving it to another workspace and saving a backup config. None of them connects to the source, so none is checked.
- Logical backups.
- Changing, raising or lowering an existing limit, warning that an existing limit is smaller than the proposed one, and entering a limit by hand in the interface.
- Sizing the limit from the source's WAL write rate.
- Setting the limit for Patroni, CloudNativePG or cloud providers from Databasus. Those choices show instructions only.
- Detecting Patroni or CloudNativePG automatically.
- Databasus's own slot rebuild threshold and its monitoring.

## Impact

- The change answers to the root `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md`.
- Backend: the physical PostgreSQL engine (`internal/engines/postgresql/physical`) gains reading, proposing and setting the slot WAL limit. The physical provider always requires the limit in its connection test, and the databases module serves the two new operations. The physical backup runner reads its per-backup slot's existing state before dropping it and adds the limit to the fail message of a backup whose slot was dropped.
- API: `backend/api/openapi.yaml` gains two operations, two schemas, the `NO_SLOT_WAL_LIMIT` value of `DatabaseConnectionFailure`, and the `slot_wal_limit_missing` and `slot_wal_limit_not_settable` problem codes. The generated server, client and frontend types are regenerated.
- Frontend: a new dialog in `features/database-connection` holds the explanation, the recommendation, the platform choice and the button. The connection form opens it from its test and its save, and the settings screen (`pages/databases/settings`) opens it from a notice. All seven interface dictionaries gain the copy and the two problem codes.
- Documentation: `docs/postgresql-patroni.md` and `docs/postgresql-cloudnativepg.md` name the parameter in their setup instructions.
