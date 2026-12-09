# Design

## Context

See `proposal.md` for the motivation and `specs/physical-backups/slot-wal-limit/spec.md` for the behavior.

Every physical backup type holds a replication slot on the source:

- A full or incremental backup creates a permanent per-backup slot before `pg_basebackup` starts and drops it when the backup ends (`backend/internal/modules/backups/internal/physical/backuping/backup_slot.go:33`). `pg_basebackup` runs with `--wal-method=fetch` (`backend/internal/engines/postgresql/physical/base_backup.go:195`), so the slot is what keeps the WAL the backup fetches at its end.
- Continuous WAL streaming keeps a permanent slot for `pg_receivewal` (`backend/internal/engines/postgresql/physical/wal_receiver.go:153`).

The preconditions of a physical source are checked in one place, `TestReplicationConnection` (`backend/internal/engines/postgresql/physical/replication_readiness.go:34`), driven by `ReplicationCheck` (`replication_readiness.go:17`). The physical provider fills that struct from the backup type (`backend/internal/modules/databases/internal/providers/postgresqlphysical/connected_database.go:43`). The same `ConnectedDatabase.TestConnection` (`backend/internal/modules/databases/internal/providers/provider.go:68`) runs for a test of a saved database and a test of unsaved settings (`backend/internal/modules/databases/internal/connection/service.go:39`, `:52`), and before a create or an update is saved (`backend/internal/modules/databases/internal/userdatabase/service.go:460`).

The limited user operations are the model for the two new ones: `POST /limited-user-checks` and `POST /limited-users` in `backend/api/openapi.yaml:2540`, served by `backend/internal/modules/databases/internal/limiteduser/service.go`. They resolve the settings target with the stored secrets under the resource address rule, connect, call the provider and record an audit event.

A classified physical connection failure is rendered by `ConnectionTestFeedback` (`frontend/src/features/database-connection/ui/ConnectionTestFeedback.tsx:60`) from the steps in `postgresqlConnectionErrorContent.ts` (`frontend/src/entities/databases/model/postgresql/postgresqlConnectionErrorContent.ts:137` shows the `summarize_wal` case). In the creation wizard, the connection step runs before the replication-only user step (`frontend/src/pages/databases/create-wizard/ui/CreateDatabaseComponent.tsx:274`).

Constraints come from the root `AGENTS.md` (naming, units of code, comments, documentation consistency), `backend/AGENTS.md` (engines without Gin or GORM, no type switches outside a family's registry, `Deps`, errors in `errors.go`, audit in the service, logging) and `frontend/AGENTS.md` (Mantine controls, `BrowserClipboard`, dictionaries, feature-sliced layers). The HTTP operations follow the api-design skill.

## Goals / Non-Goals

**Goals:**

- One check of the limit, reused by the test, the creation and the form, so a user meets the refusal at the same moment as the other preconditions.
- One owner of the proposed value: the backend computes it, and the button, the commands and the copy show that value.
- The limit can be set at the connection step, while the credentials the user entered are still in the form.

**Non-Goals:**

- A new wizard step. The dialog opens from the connection test, at the step that already exists.
- Measuring free disk space or the WAL write rate of the source.
- Any change to the existing monitoring notice.

## Decisions

### A dialog opened by the connection test, not a wizard step

The engine check refuses with `NO_SLOT_WAL_LIMIT` in the same place as `summarize_wal` and `pg_switch_wal`. A connection form that meets this refusal, in a test or a save, opens the slot WAL limit dialog by itself. In the creation wizard this happens at the connection step, which runs before the replication-only user step, while the entered credentials still have their rights. The edit form of a saved database opens the same dialog, because it runs the same test with the stored secrets at the saved address.

The explanation, the recommended limit with its reason, the platform choice, the commands and the set button take more room than a failure card under a form, and a reader new to replication slots should see them in one focused place. So they live in a dialog rather than in the form's test feedback. The failure card keeps one sentence and "How to set the limit", so a closed dialog can be opened again.

Rejected:
- The explanation inline in the connection test feedback. It pushes the form's fields and buttons far down, mixes the instructions with the form, and on a narrow screen the reader loses the place where to act.
- A separate wizard step between the connection step and the replication-only user step. The connection test would then have to skip the check while the creation enforces it, so the test would approve settings that the creation refuses. That breaks the rule that a test approves what the save accepts.

### The physical provider always requires the limit

The physical provider sets `ReplicationCheck.IsSlotWalLimitRequired` to `true` in `TestConnection` (`connected_database.go:43`) for every backup type. Every caller of `TestConnection` already runs it before a save or as a test: the test of a saved database, the test of unsaved settings, the create and the update. So all of them enforce the limit, and `TestConnection` keeps its signature. The scheduled healthcheck calls `ProbeLiveness`, which does not run these preconditions (`openspec/specs/physical-backups/source-healthcheck/spec.md`), so running backups and their health status are not affected.

A test reports the refusal as `reason: NO_SLOT_WAL_LIMIT` in `DatabaseTestResult`, which the frontend turns into translated text. A create or an update gets the refusal through `connectAndDetect` and `ToConnectionError` (`userdatabase/service.go:460`). Today that becomes `400 database_connection_failed` with the error's English text as `detail`, and the frontend renders "Could not connect to the database: {detail}", which is false here: the server was reached. So the physical provider wraps a `ConnectionTestError` with `ConnErrNoSlotWalLimit` in a new `providers.ErrSlotWalLimitMissing`, and `ToConnectionError` maps that sentinel to a new problem code, `slot_wal_limit_missing` (`400`). The databases module then knows the case without knowing the engine's error type. Its `detail` keeps an English sentence for scripts and logs, and the frontend chooses its text by the code. The other physical refusals keep `database_connection_failed`.

The status stays `400`, unlike the `409` of a refused set. A create or an update carries the connection settings in its body, and every other source precondition that rejects those settings, such as `summarize_wal` off or a too old server, already answers `400 database_connection_failed`. The settings in the request are what is refused, so a `409` here would split one family of refusals across two statuses. A refused set is different: its settings pass every check, and only the source's state forbids the action.

The settings screen (`frontend/src/pages/databases/settings/ui/DatabaseConfigComponent.tsx`) handles both signals with one notice component. Its connection test reads `reason`, and the name and notifiers saves read the problem code. Each shows the notice where it reports a failure today: the test and the name save in the screen's action failure place, the notifiers save inside `EditDatabaseNotifiersSection` instead of its red alert. The notice says backups keep running and the server must limit the changes it keeps for Databasus before the database can be changed, the same words as the existing monitoring notice "No limit on kept changes". For an editor, its action "How to set the limit", the same label the connection form uses, opens the same slot WAL limit dialog over the settings screen, with the saved database as its settings target, so its check and its set use the stored secrets at the saved address. The open section stays open with its values. The dialog's "Check again" and a successful set rerun the screen's own connection test. When it passes, the dialog and the notice close, and the editor repeats the refused save. When it fails for another reason, the dialog closes and the screen's translated connection failure replaces the notice. Closing the dialog leaves the notice and its action in place. A save of the connection section that is refused with `slot_wal_limit_missing` stays inside `DatabaseConnectionForm`, which opens the dialog as for a failed test. A viewer may neither edit nor set the limit, so a viewer's test shows a calm hint without the warning color and without the action: "Backups keep running. An editor must limit the changes this server keeps for Databasus before the database can be changed."

Rejected:
- Showing the server's English text on the settings screen. It stays English in every language, shows SQL to a reader who may not know it, says the database "could not be reached" and names a fixed value instead of the proposed one.
- Reporting a refused save as `database_connection_failed` with a reason field. `Problem` has no such field today, and adding one to every database error is wider than this case.
- Requiring the limit only for new databases, through a flag that callers pass. The user chose to check every save, and a flag would let a saved database switch to WAL streaming without a limit.
- Checking in the scheduled healthcheck. It would mark running databases unhealthy and compete with backups for connections, while their backups work.

### The engine reads the limit with the other replication settings

`readReplicationSettings` (`replication_readiness.go`) adds `max_slot_wal_keep_size` to its query. `pg_settings` shows the value to any role, so a replication-only user can pass the check. `checkReplicationSettings` refuses with `ConnErrNoSlotWalLimit` after the `summarize_wal` check and before the `pg_switch_wal` check.

Rejected: a separate query or connection. The settings query already runs on the inspection connection.

### The proposed limit is a quarter of the cluster's size, at least 10 GB

A new engine file, `slot_wal_limit.go`, computes the proposed limit from `sum(pg_database_size(oid))` over `pg_database` rows with `datallowconn` and `has_database_privilege(oid, 'CONNECT')`. The filter avoids a permission error on databases the user may not connect to. The limit is a quarter of that sum, rounded up to whole gigabytes of 1024 MB, and at least 10 GB. The sizing is a pure function of the total size. The check and the set take the limit to compare against and to write as an argument, so engine tests can pass a limit of a few megabytes instead of writing gigabytes of WAL.

Why a quarter: the WAL a full backup needs is the write rate multiplied by the backup's duration, and the duration grows with the size. A source writing 5 MB/s, backed up at 20 MB/s, writes about a quarter of its size during one full backup.

Rejected:
- A fixed 10 GB. A 1 TB database writing 5 MB/s writes about 90 GB during a 5-hour full backup, so its backups would fail.
- An input field. The user, a junior DBA or a developer, has no basis for a number.
- Sizing from `pg_stat_wal`. The user chose the database size. Its rate depends on when the statistics were last reset.

### The check and the set are two operations modeled on the limited user ones

- `POST /slot-wal-limit-checks` (`checkSlotWalLimit`, tag `databases`) takes `DatabaseSettingsTarget` and answers `200` with `SlotWalLimitCheck`:
  - `isLimitSet`;
  - `limitBytes`, present only when a limit is set;
  - `proposedLimitBytes`;
  - `canSetLimit`;
  - `hasOtherSlots`;
  - `isOtherSlotAboveProposedLimit`;
  - `isManagedService`, named after the glossary's "managed PostgreSQL service".
- `POST /slot-wal-limits` (`setSlotWalLimit`) takes `DatabaseSettingsTarget` and answers `201` with `SlotWalLimit { limitBytes }`.
- Both answer `400 invalid_request`, `403` and `404` like the limited user operations, and `400 database_connection_failed` when the source cannot be reached. Setting also answers `409 slot_wal_limit_not_settable`, a new problem code.
- The service lives in a new package, `backend/internal/modules/databases/internal/slotwallimit`, built like `limiteduser`. It resolves the target, connects, calls the provider and records the audit event inside the service.

`canSetLimit` is `has_parameter_privilege(current_user, 'max_slot_wal_keep_size', 'ALTER SYSTEM')`, `has_function_privilege(current_user, 'pg_reload_conf()', 'EXECUTE')` and `NOT pg_is_in_recovery()`. `pg_reload_conf()` is superuser-only unless granted, and without it the new value would not apply. The privilege function exists from PostgreSQL 15, and physical backups need 17. A standby is excluded because its setting does not protect the primary, and because `pg_current_wal_lsn()`, which measures other slots, is unavailable during recovery. So on a standby the check still succeeds and reports `hasOtherSlots`, but it skips the measurement and reports `isOtherSlotAboveProposedLimit` as `false`. The button stays hidden there anyway, because `canSetLimit` is `false`. `isManagedService` is true when one of the platform roles `detectPlatform` (`backend/internal/engines/postgresql/physical/replication_user.go:200`) looks for exists: `rds_replication`, `azure_pg_admin` or `cloudsqlsuperuser`. It does not reuse that function's fallback, which calls every source managed when the connecting user is not a superuser, because a non-superuser granted these two rights on a self-managed server must still see the regular PostgreSQL choice and the button. The check reuses the existing `isRolePresent` (`replication_user.go:223`) for these lookups. "Other slots" are every row of `pg_replication_slots` whose name is not the database's own replication or per-backup slot. A slot holds more than the proposed limit when its `wal_status` is not `lost` and `pg_wal_lsn_diff(pg_current_wal_lsn(), restart_lsn)` exceeds it.

Setting reruns the check on the same connection and computes the proposed limit from the size it reads there, then runs `ALTER SYSTEM SET max_slot_wal_keep_size = '<n>MB'` and `SELECT pg_reload_conf()`. `<n>` is an integer number of megabytes, so the value needs no escaping, and PostgreSQL shows a whole number of gigabytes as `GB`. The reload is asynchronous, so the engine then rereads the setting until it shows the new value, for up to 5 seconds. Reading the current limit comes first: a limit that is already set is returned with `201` and without a change or an audit event, before any refusal condition is evaluated. A failing `ALTER SYSTEM`, such as on a source started with `allow_alter_system = off` as CloudNativePG does by default, is refused like the other conditions. The engine reports whether it wrote the value, and only a written value counts as a change with an audit event, so a limit that someone else set between the check and the set is returned without one. When the reload does not apply the written value within the 5 seconds, for example because the server was started with `-c max_slot_wal_keep_size`, which outranks `postgresql.auto.conf`, the set runs `ALTER SYSTEM RESET max_slot_wal_keep_size` and `pg_reload_conf()` and refuses. Without the reset the written value would take effect at a later reload, with no audit event of a set. The reset runs even when the request was cancelled. An engine test starts a source with `-c max_slot_wal_keep_size=-1` and checks the refusal, that `SHOW` still reports `-1` and that `postgresql.auto.conf` holds no entry for the setting.

Rejected:
- A `PUT` on a resource. There is no Databasus resource to replace, and the limited user operations already set the pattern of a `POST` per action.
- A `400` for the refusals. The request is valid; the source's state forbids the action, which is what `409` means in the api-design table.

### Only physical PostgreSQL implements the slot WAL limit

`providers.Provider` gains no new method. Instead, `providers.SlotWalLimiter` is an optional interface, named after its role like `providers.FileScanner`, that the physical provider implements. The `slotwallimit` service asserts it before connecting. Any other provider gets `400 invalid_request` without a connection, so the operations reach no SSH host and no server for SQLite, Files or logical types.

Rejected: methods on every `ConnectedDatabase`. Six providers would get stubs, and the logical ones would open their tunnel before refusing.

### A backup whose slot was lost says so

`WithBackupSlot` already holds an `Inspection` as `conn` (`backup_slot.go:39`), and `Inspection.GetSlot` (`backend/internal/engines/postgresql/physical/slot.go:29`) already returns `WalStatus`. So before the final drop it calls `conn.GetSlot(ctx, slotName)` and reports whether the slot is `lost`. The only engine addition is the `SlotWalStatusLost` constant. `fn` records the backup's result rather than returning it, so the executor that owns the result adds the explanation: when the backup failed and the slot is `lost`, it prefixes the fail message with `errBackupSlotLost`. The message gains one sentence: the source removed WAL the backup needed because `max_slot_wal_keep_size` is smaller than the WAL written during the backup, and the setting must exceed what the source writes during one full backup. The tool's exit status and output stay in the message.

Rejected: matching `requested WAL segment ... has already been removed` in the tool's output. The text depends on the PostgreSQL version and language, and it does not prove that the limit removed the segment.

### The frontend owns one dialog for `NO_SLOT_WAL_LIMIT`

A new component, `SlotWalLimitDialog` in `frontend/src/features/database-connection/ui`, built on the shared `Dialog` of `@/shared/ui`, holds the whole explanation. It takes the settings target and a callback, `onCheckAgain`, that reruns the owner's connection test and reports its result. Two owners use it. `DatabaseConnectionForm` opens it by itself when its test fails with `NO_SLOT_WAL_LIMIT` or its save is refused with `slot_wal_limit_missing`, and `ConnectionTestFeedback` then holds only the sentence with "How to set the limit" that reopens it. The settings screen opens it from its notice. The feature exports it through its public API, as the settings page already imports the connection form.

When it opens, the dialog calls `checkSlotWalLimit` with the settings target. Until the check answers, it shows only the paragraph about why the limit is needed and one status line: a loader, the translated reason of a failed check, or "This server now has a limit" when the check finds one. No limit value is ever made up in the frontend. After the check, it shows the recommendation with its reason (a quarter of the size of the databases, at least 10 GB) and its cost, the replica message that applies, a radio group labelled "Where does PostgreSQL run?" whose four choices are cards with a radio indicator on the left, one per row in body text: "Regular PostgreSQL", "Patroni", "CloudNativePG (CNPG)" and "Cloud provider (Amazon RDS, Google Cloud SQL, Azure, Aiven)", and the selected platform's instructions. Cards show every choice at once, which a junior reader compares more easily than the options of a closed dropdown, and one card per row leaves room for the provider examples on a 320 px wide dialog in every language. The examples name three US clouds and one EU provider, verbatim in every language.

The dialog's footer holds "Close" and "Check again". On the regular PostgreSQL choice when allowed, "Set N GB limit" sits right under the sentence that Databasus will run the commands, followed by a divider labelled "or" and the manual commands. The set button is the only primary action while it shows; otherwise "Check again" is primary. "Check again" and a successful set call `onCheckAgain`. While that test runs, "Check again" shows a loader, and both it and the set button are disabled, so a second click sends nothing. The dialog keeps the last check's content and the selected platform meanwhile. A passing test closes the dialog. A test that still fails with `NO_SLOT_WAL_LIMIT` keeps the dialog open with the same content and one line, "The server still has no limit.", below the instructions and above the footer; the check runs again in the background and replaces the content when it answers, without a loader. Any other failure closes the dialog, and the owner shows that failure as it does today. Only the first check of an opened dialog shows the pending state.

A `409 slot_wal_limit_not_settable` answer sets a flag in the dialog that hides the button until the dialog closes, whatever a later check reports. Without it, a source that refuses `ALTER SYSTEM` would bring the button back, because `has_parameter_privilege` still reports the right. Any other failed set shows its translated reason through `translateApiError` and leaves the button available. `renderCopyableCommand` and its `BrowserClipboard` copy handler are closures inside `ConnectionTestFeedback` (`ConnectionTestFeedback.tsx:35`, `:42`) today. They move into their own component in the feature, `CopyableCommand`, which `ConnectionTestFeedback` and the dialog both render, so copying works the same way in both. `databaseApi` in `entities/databases` gains `checkSlotWalLimit` and `setSlotWalLimit`. Sizes are formatted from `proposedLimitBytes` as `<n>GB` in commands and through the locale's number formatting in prose.

Rejected:
- Adding the platform choice to `postgresqlConnectionErrorContent`. Its entries are static lists of steps, while this one depends on the check, a choice and a pending request.
- Fetching the check only after a click inside the dialog. The preselection, the button and the replica warning depend on it.
- Relying on the form's own "Test connection" button. The dialog covers the form, so the next action must be inside the dialog.
- A `SegmentedControl` for the platform. Four labels do not fit 320 px in Russian or French.

### Test sources get a limit by default

Every physical test source and the browser suite source start with a limit of 10 GB. Otherwise every existing test that creates a physical database would fail. Where the value goes decides whether tests can still change it at runtime, because a `-c` command-line option overrides `ALTER SYSTEM`:

- `postgres_physical.go` and `testdata/pg_upgrade/configure-cluster.sh` append it to `postgresql.auto.conf`, the way `postgres_physical.go:482` already appends `summarize_wal` for a standby with `echo`. `physicalPostgresCmd` does not pass it with `-c`. So `ALTER SYSTEM RESET`, the existing `ALTER SYSTEM SET max_slot_wal_keep_size='0'` in `walstreaming/source_identity_rebuild_test.go:122` and the small limit of the lost-slot backup test still take effect. A standby inherits the file through `pg_basebackup`.
- `patroni.go` puts it into the cluster's `postgresql.parameters`, which become `postgresql.conf`, so `ALTER SYSTEM` still overrides it where a test needs it.
- `cnpg_cluster.go` puts it into the Cluster's `spec.postgresql.parameters`. CloudNativePG turns `ALTER SYSTEM` off by default, and the fixture keeps it off, so a CloudNativePG test cannot change the limit at runtime and patches the Cluster's parameters instead. No current CloudNativePG test needs to.
- `e2e/browser/compose.yaml` and the upgrade suite's source (`backend/e2e/upgrade/source_database_test.go:46`) pass `-c max_slot_wal_keep_size=10GB` like their other settings, because none of their tests changes it. `postgres_physical.go` gains an option that starts a source without a limit, for the refusal tests. A test that needs a source without a limit after creation, such as the monitoring notice test, resets the setting after the database is created and does not save the database again, because a save would be refused. The dev source in `docker-compose.yml` already has `1GB`.

Rejected: setting the limit through the new operation in every test. It would make unrelated tests depend on this feature.

## Screens

The dialog opens over the connection form or the settings screen. It is judged against the product-design skill: one primary action per state, one message per state, plain words, technical terms explained in place, the replica message only when it applies, no skip.

While the check is pending:

```
+----------------------------------------------------------------+
| Limit the changes the server keeps for Databasus           [x] |
|                                                                |
| Databasus reads your database's changes through a replication  |
| slot. It works like a queue: PostgreSQL keeps every change on  |
| disk as WAL files until Databasus reads it. If Databasus stops |
| for a long time, the queue keeps growing until the disk is     |
| full, and the database stops.                                  |
|                                                                |
| (loader) Checking the server...                                |
|                                                                |
|                                       [Close]  [Check again]   |
+----------------------------------------------------------------+
```

When the check failed, the loader line becomes one sentence and nothing else is added: "Databasus could not check the server. Fix the cause, then use Check again: {reason}" The reason comes last, because a translated reason may end with its own period. When the check reports that a limit is already set, because someone set it by hand after the test, the loader line becomes "This server now has a limit. Use Check again."

After the check:

```
+----------------------------------------------------------------+
| Limit the changes the server keeps for Databasus           [x] |
|                                                                |
| (the same paragraph as above)                                  |
|                                                                |
| We recommend a limit of 25 GB: a quarter of the size of your   |
| databases, at least 10 GB. If more piles up, PostgreSQL        |
| deletes the oldest files instead of filling the disk. The      |
| backup that needed them fails, and the next one starts from a  |
| full backup.                                                   |
|                                                                |
| ! This limit applies to every replication slot on this server. |
|   A replica that falls more than 25 GB behind loses its        |
|   connection and has to be rebuilt.    (only with other slots) |
|                                                                |
| Where does PostgreSQL run?                                     |
| +------------------------------------------------------------+ |
| | (*) Regular PostgreSQL                                     | |
| +------------------------------------------------------------+ |
| +------------------------------------------------------------+ |
| | ( ) Patroni                                                | |
| +------------------------------------------------------------+ |
| +------------------------------------------------------------+ |
| | ( ) CloudNativePG (CNPG)                                   | |
| +------------------------------------------------------------+ |
| +------------------------------------------------------------+ |
| | ( ) Cloud provider (Amazon RDS, Google Cloud SQL, Azure,   | |
| |     Aiven)                                                 | |
| +------------------------------------------------------------+ |
|                                                                |
| [selected platform's instructions]                             |
|                                                                |
|                                       [Close]  [Check again]   |
|                     (outline while the set button shows)       |
+----------------------------------------------------------------+
```

When another slot holds more than the proposed limit, the replica message is this one sentence instead: "A replica on this server is already more than 25 GB behind, and this limit would cut it off. Check the replica first." The regular PostgreSQL choice then shows the superuser commands without the button.

While "Check again" runs, the dialog keeps what it showed, and "Check again" and the set button are disabled. After it finds the limit still missing:

```
+----------------------------------------------------------------+
| Limit the changes the server keeps for Databasus           [x] |
|                                                                |
| (the same paragraph, recommendation and replica message)       |
|                                                                |
| Where does PostgreSQL run?  (the same cards, Patroni selected) |
|                                                                |
| [the selected platform's instructions, unchanged]              |
|                                                                |
| ! The server still has no limit.                               |
|                                                                |
|                                       [Close]  [Check again]   |
+----------------------------------------------------------------+
```

The check reruns in the background and updates the recommendation and the button when it answers, without a loader.

The instructions of each choice. Every choice except the one with the button ends with "then use Check again":

```
Regular PostgreSQL, the user may set the limit:
  Databasus will run these commands on the server.
  No restart is needed.
  primary: [Set 25 GB limit]   "Check again" is outline
  ---------------------- or ----------------------
  Run these commands manually as a superuser, then use Check again.
    ALTER SYSTEM SET max_slot_wal_keep_size = '25GB';
    SELECT pg_reload_conf();

Regular PostgreSQL, the user may not set the limit, or a replica is
more than 25 GB behind:
  Run these commands as a superuser, then use Check again.
    ALTER SYSTEM SET max_slot_wal_keep_size = '25GB';
    SELECT pg_reload_conf();
  primary: [Check again]

Regular PostgreSQL, after a refused set:
  Databasus could not set the limit. Run these commands as a
  superuser, then use Check again.
    ALTER SYSTEM SET max_slot_wal_keep_size = '25GB';
    SELECT pg_reload_conf();
  primary: [Check again]

Patroni:
  Run this on any Patroni node, then use Check again.
  Patroni applies the setting to every node, so it stays after a
  switchover.
    patronictl edit-config -p 'max_slot_wal_keep_size=25GB'

CloudNativePG:
  Add the parameter to your Cluster resource and apply it, then
  use Check again. CloudNativePG applies it to every instance.
    spec:
      postgresql:
        parameters:
          max_slot_wal_keep_size: "25GB"

Cloud provider:
  Set max_slot_wal_keep_size to 25GB in your provider's server
  parameters, for example in the parameter group on Amazon RDS,
  then use Check again.
```

The refused set's sentence is the dictionary text of the problem code `slot_wal_limit_not_settable`, so it is the only message in that state. Any other failed set shows its translated reason above the unchanged instructions.

The connection form after the dialog is closed. Saving and continuing stay unavailable:

```
+----------------------------------------------------------------+
| ! The server has no limit on the changes it keeps for          |
|   Databasus.                       [How to set the limit]      |
+----------------------------------------------------------------+
```

The settings screen of a saved physical database, after its own test reported `NO_SLOT_WAL_LIMIT` or a name or notifiers save was refused with `slot_wal_limit_missing`. The notice takes the place of the red action failure, in the warning color, because the user must act before the database can be changed:

```
+----------------------------------------------------------------+
| ! Backups keep running, but this server must limit the changes |
|   it keeps for Databasus before the database can be changed.   |
|                                        [How to set the limit]  |
+----------------------------------------------------------------+
```

"How to set the limit" opens the dialog above for the saved database. Closing the dialog leaves the notice. A viewer sees a calm grey hint instead: "Backups keep running. An editor must limit the changes this server keeps for Databasus before the database can be changed." A refused name save keeps the name section open with the entered name, under the notice. A refused notifiers save shows the same notice inside the notifiers section, in place of its red alert, with the chosen notifiers kept. When the dialog's test passes, the dialog and the notice close, and the editor saves again.

## Risks / Trade-offs

- [A small database with heavy writes needs more WAL during a full backup than a quarter of its size] → the backup fails with a fail message that names `max_slot_wal_keep_size`, and the user raises it.
- [The database grows, and the limit set once becomes too small] → the same fail message.
- [The proposed limit exceeds the source's free disk space, so it does not protect the disk] → not detectable over SQL. The limit still caps growth at a known size.
- [A user picks "Regular PostgreSQL" on a Patroni node and sets the limit with the button] → the limit applies to that node only and is lost after a switchover. The Patroni choice and its sentence about switchovers make the difference visible. The monitoring notice still shows a missing limit later.
- [Another slot grows past the proposed limit between the check and the set] → setting reruns the check on its own connection immediately before `ALTER SYSTEM`. The window that remains is a single round trip.
- [`ALTER SYSTEM` is disabled on the source, as CloudNativePG does by default] → `has_parameter_privilege` still says the user may set it, `ALTER SYSTEM` fails, and the answer is `409 slot_wal_limit_not_settable`. The dialog hides the button until it closes and shows the commands, and the user can choose CloudNativePG.
- [After the upgrade, users with saved physical databases without a limit cannot change them, even to rename one] → their backups keep running, and the settings screen opens the same dialog with the instructions and the button as the wizard.
- [Tests that change `max_slot_wal_keep_size` disturb other tests] → they change only sources that the test started for itself, never the shared test PostgreSQL server.

## Migration Plan

No data migration. After the upgrade, a saved physical database whose source has no limit keeps its backups and WAL stream, but its connection test fails and any change of it is refused until the limit is set. Its editor gets the same dialog from the settings screen. Rolling back removes the check and the operations. A limit that Databasus set stays on the source, which is harmless.
