---
name: databasus-backups
description: Set up and manage Databasus backups, storage and notifications. Check history, download backups, verify restores or recover data.
---

# Back up a database with Databasus

**“Add a database” means [set up scheduled backups](#run-the-first-backup).** Unless the user explicitly asks for a connection only, connect the database, attach a storage destination and configure the backup schedule. Continue after `createDatabase` until you’ve saved the agreed settings with `updateBackupConfig`.

Already running Databasus? [Connect to it](#connect-to-databasus) and reuse the user's API token. Otherwise, [install Databasus](#install-databasus-if-needed).

- [Set up the first backup](#run-the-first-backup)
- [Change a connection, schedule or destination](#change-backup-settings)
- [Find, download or restore a database backup](#find-download-or-restore-a-database-backup)
- [Recover Databasus itself](#recover-databasus)

## Tone of voice

The user may be a junior developer, a vibe coder building with AI or someone with no technical background.

Reply in the user's language. Keep it short. Use everyday words and explain any technical terms the user needs to know.

Ask only for details you need. Recommend one next step, explain why and wait for approval.

- **Progress:** “The first backup is running. I'll let you know when it finishes.”
- **Problem:** “S3 blocked the upload. Shall I show you how to give Databasus permission to save files there?”

Explain the effect and wait for a clear yes before creating a database user, disabling backups, restoring to a live database or making any change that could delete backups.

If backups could be lost, say which ones: “This will delete backups older than 30 days. Go ahead?”

## Install Databasus if needed

Ask if the user has a server that stays on. If they do, use Docker Compose so backups can run while their computer is off. Otherwise, use [Desktop](#desktop).

### Server

Databasus is designed for public access over the internet via HTTP. By default, use the server's public IP address: `http://<server-ip>:4005`. HTTP sends passwords and API tokens without encryption.

Accept passwords the user provides in chat. Only set up HTTPS, a secrets vault or other security tools if the user explicitly asks.

Set Docker to start when the server boots. Save this as `docker-compose.yml`:

```yaml
services:
    databasus:
        container_name: databasus
        image: databasus/databasus:latest
        environment:
            DATABASUS_INSTALLATION_SOURCE: ai
        ports:
            - "4005:4005"
        volumes:
            - ./databasus-data:/databasus-data
        restart: unless-stopped
```

Run `docker compose up -d` in the same directory. Once Databasus is ready, create the first account and immediately issue its API token.

Use the user's sign-in email in place of `alex@example.com`. Run one command at a time.

```sh
# Create the first account
docker exec databasus databasus --create-user --role=admin --email=alex@example.com

# Issue the API token
docker exec databasus databasus --create-api-token --email=alex@example.com
```

### Desktop

1. On the [download page](https://databasus.com/installation/), choose the matching version under **For desktops**. If the site is down, use [GitHub Releases](https://github.com/databasus/databasus/releases).
2. Install and open the app. Leave it running while you use the [Windows or Linux commands](https://databasus.com/SKILL.MD) to create the account and issue a token.
3. After each launch, read `backendPort` from the current user's `desktop.json`. The address is `http://127.0.0.1:<backendPort>`.

For PostgreSQL on Desktop, offer only logical backups. The computer must be awake when a backup is due.

## Connect to Databasus

Reuse an authenticated MCP connection to the intended instance if available. Otherwise, use a personal Databasus API token for that origin.

### Find or request a personal token

Before making authenticated requests, check the current user's token file on the machine running the agent:

- Linux and macOS: `~/.databasus/tokens`
- Windows: `%USERPROFILE%\.databasus\tokens`

Use the entry for the requested origin only. Never send a token to a different origin. If the user just supplied a token for this instance, use it in place of the saved one.

If there is no token or the server rejects it with `401`, ask the user to create one and paste it into this chat. Send a clickable link to `<origin>/profile?get-token` using the user's actual Databasus address. For example, for `http://localhost:5173`:

> [Create an API token](http://localhost:5173/profile?get-token), then copy it and paste it here. I'll save it locally for next time.

When the user supplies a personal token, save it in the file above. Keep one line per origin in the following format, replacing only the matching line:

```text
http://localhost:5173 - <token>
https://backups.example.com - <token>
```

Never store database passwords here. After saving, tell the user in chat which origin and file you saved it to. If you cannot save it privately, use it for this session only

### Remote MCP

Use a Streamable HTTP client that can reach `<origin>/mcp`. Set `Authorization: Bearer <personal-token>` in its secret settings, without session cookies.

The client inherits all the user's current permissions, including admin access. It can create other non-expiring tokens that remain valid after the connection token is revoked. This is expected by design.

Use `search_api` with `query` or `tag`, then `describe_operation` with `operationId` for the exact fields. Skip lookup when you already know the operation. Use `api_read` for GET and `api_write` for POST, PUT or DELETE. Always send `operationId` as a string. Add `path` and `query` objects as needed, and `body` for JSON writes. Use arrays for repeated query parameters. Check `status` and any `body`. An empty 202 means accepted. Check progress before reporting completion.

Resolve `download` links only against the connected instance. Give the user tokenized links without opening them: each works once. The public recovery script link is reusable. For uploads, omit `body` and follow the returned HTTP multipart instructions. Keep files and master keys out of tool arguments.

### Direct HTTP

**New account:** show the sign-in URL, email and generated password directly in chat. Recommend changing the password after sign-in.

Use the user's Databasus address. Add the path for the task:

- `/` — sign in
- `/SKILL.MD` — read the instructions for this version
- `/api/docs` — browse the API
- `/api/docs/openapi.yaml` — [look up operations and fields](#find-an-operation-and-its-fields)
- `/api/v1` — send API requests

The `curl` examples show the request format. Use the user's address in place of `http://127.0.0.1:4005`. Leave `<token>` as a placeholder in shell commands.

Set the Bearer token in your HTTP client's `Authorization` header. Send it only to the user's Databasus address, without session cookies.

Include `X-Databasus-Client: ai` on direct Databasus REST requests only. Omit it on MCP requests.

## Run the first backup

### 1. Agree on a plan

For PostgreSQL to S3, suggest daily encrypted logical backups with GFS retention. A logical backup saves the data and structure of one database.

> I'd back up your database to S3 every day and encrypt each copy. We'll keep 7 daily backups, 4 weekly, 12 monthly and 1 yearly. May I set this up and create a read-only account for backups?

Wait for approval. A second cloud provider is optional if the user wants another copy elsewhere.

On Server, choose physical PostgreSQL backups only on request. They cover the whole cluster and need replication access.

Set up notifications, health checks, copy audits and test restores only on request.

### 2. Choose a workspace and storage

Call `listWorkspaces`:

```sh
curl -fsS -H 'Authorization: Bearer <token>' -H 'X-Databasus-Client: ai' 'http://127.0.0.1:4005/api/v1/workspaces'
```

1. Choose the user's workspace. If the list is empty, call `createWorkspace` with `{"name":"Backups"}`.
2. Use its `id` as `workspaceId` for both `listDatabases` and `listStorages`. Reuse any matches.
3. For new storage, call `testStorageSettings`. If `isConnected` is true, call `createStorage`.

### 3. Connect the database

**Already connected?** Read `getBackupConfig`. If anything needs changing, go to step 4 and update only what the user approved. Otherwise, go to step 5.

**New connection:**

1. Call `testDatabaseSettings`. Continue if `isConnected` is true. For PostgreSQL, use `POSTGRES_LOGICAL` or `POSTGRES_PHYSICAL` as agreed.
2. Call `checkLimitedUser` unless the source is SQLite or Files. If `isAdvisable` is true, offer a read-only user for logical backups or a replication-only user for physical backups.
3. If the user agrees, call `createLimitedUser`. Use the returned username and password in the next step. The password appears only once.
4. Call `createDatabase` with `workspaceId`, `name`, `settings` and `notifierIds`. Use `[]` for no notifications. Keep the returned `id` as `databaseId`.

### 4. Save the backup settings

Call `updateBackupConfig` with `databaseId` and a `BackupConfigInput`. For a new connection, skip `getBackupConfig`. If saving fails, retry with the same ID.

**Physical PostgreSQL:** use `PhysicalBackupSettings` for the chosen backup type.

**Logical backups:** this example runs at midnight UTC. For a new connection, replace `<storage-id>` with the storage ID. For an existing one, preserve other settings and destinations.

`GFS` keeps daily, weekly, monthly and yearly copies. The API requires `period` and `count` even though GFS ignores them.

```json
{
    "isBackupsEnabled": true,
    "storages": [{ "storageId": "<storage-id>" }],
    "encryption": "ENCRYPTED",
    "settings": {
        "type": "LOGICAL",
        "schedule": { "type": "DAILY", "timeOfDay": "00:00" },
        "retention": {
            "policy": "GFS",
            "period": "THREE_MONTHS",
            "count": 100,
            "gfsHours": 0,
            "gfsDays": 7,
            "gfsWeeks": 4,
            "gfsMonths": 12,
            "gfsYears": 1
        },
        "isRetryIfFailed": true,
        "maxFailedTriesCount": 3,
        "notificationTriggers": ["BACKUP_FAILED"]
    }
}
```

### 5. Follow the first run

**Logical backups:** call `startLogicalBackup` with the database ID:

```sh
curl -fsS -H 'Authorization: Bearer <token>' -H 'X-Databasus-Client: ai' \
  --json '{"databaseId":"<database-id>"}' \
  'http://127.0.0.1:4005/api/v1/logical-backups'
```

- `202`: the backup started. Use the returned `id` as `<backup-id>`.
- `409 already_running`: Databasus may have started it automatically. Find the active backup's `id` with `listLogicalBackups`.

While `status` is `IN_PROGRESS`, call `getLogicalBackup` every few seconds:

```sh
curl -fsS -H 'Authorization: Bearer <token>' -H 'X-Databasus-Client: ai' \
  'http://127.0.0.1:4005/api/v1/logical-backups/<backup-id>'
```

**Physical PostgreSQL:** Databasus schedules the first full backup. Follow it in `listPhysicalBackups`.

For a manual run, call `startPhysicalBackup` with `databaseId` and `kind: AUTO`. An empty `202` response means the request was accepted. Sending it again can queue another backup.

**Report success only on `COMPLETED`.** Explain any failure or cancellation. If you lose track of the run, say that the outcome is unknown.

Remind the user to save the master key:

> Sign in to Databasus and save your master key somewhere off the server. You'll need it to restore Databasus from a backup.

## Find an operation and its fields

Use `/api/docs/openapi.yaml` from the running version. For example, to add S3 storage:

1. Search for `operationId: createStorage`. Check the HTTP method, path, parameters, `requestBody` and possible errors.
2. Follow `$ref` to `StorageCreate` in `components.schemas`. Its `settings` field links to `StorageSettings`.
3. Find `S3` in `discriminator.mapping`. It points to `S3StorageSettings`.
4. Read `required`, field descriptions, allowed values and defaults.

Use the same steps for `DatabaseSettings`, `NotifierSettings` and `BackupSettings`.

Some credentials are needed only when you create storage or change its address. Check the descriptions even if `required` omits them.

- **S3:** send `s3AccessKey` and `s3SecretKey`. Omit `s3Endpoint` for AWS.
- **FTP and NAS:** send `password`. The usual ports are `21` for FTP and `445` for NAS.
- **SFTP:** send the credentials selected in `authMethods`. The usual port is `22`.
- **Azure Blob:** `authMethod` determines whether to send `connectionString` or both `accountName` and `accountKey`.

**Lists:** if a response includes `nextCursor`, pass it as `after` to get the next page.

## Change backup settings

Read the current settings first. A `PUT` replaces the editable fields, so include the values you want to keep. Use the request fields listed in OpenAPI.

### Connections and notifications

| What to change       | Find            | Read          | Test                   | Save             |
| -------------------- | --------------- | ------------- | ---------------------- | ---------------- |
| Database connection  | `listDatabases` | `getDatabase` | `testDatabaseSettings` | `updateDatabase` |
| Storage              | `listStorages`  | `getStorage`  | `testStorageSettings`  | `updateStorage`  |
| Notification channel | `listNotifiers` | `getNotifier` | `testNotifierSettings` | `updateNotifier` |

To reuse saved credentials at the same address, leave them out and include the resource ID when testing. If the address changes, check which credentials you need to send again.

- **Database or storage:** save only if `isConnected` is true.
- **Notification channel:** testing sends a real message. Check `isDelivered` before saving. For a new channel, use `testNotifierSettings` → `createNotifier`.
- **Attach a channel:** add its ID to `notifierIds` with `updateDatabase`. Use `settings.notificationTriggers` in `updateBackupConfig` to choose when to send messages.

### Schedule, retention, encryption and destinations

Use `getBackupConfig` → `updateBackupConfig` with `BackupConfigInput`. For each destination, send only `storageId`. The first destination is the primary one.

**Before removing any destinations:**

1. Call `getBackupConfigStorageRemovalImpact` once for all destinations you plan to remove. Repeat the `storageId` query parameter for each one.
2. Explain which backups and recovery times would be lost. Wait for a clear yes before saving.

Clearing the whole list keeps existing copies. Saving a new list later can delete copies at locations left off that list.

**Moving from A to B?** Save both destinations first. Check B's `storages[].sync` in `getBackupConfig` until there are no pending or failing copies. Then follow the removal steps for A.

These counts exclude PostgreSQL's write-ahead log (WAL) and timeline history files.

## Find, download or restore a database backup

### Check history or stop a run

Use `listLogicalBackups` or `listPhysicalBackups` with `databaseId`.

- **Missed backup:** compare the history with the schedule in `getBackupConfig`. The schedule may have changed, or older backups may have expired.
- **Copies by destination:** check `copies` in `getLogicalBackup`.
- **Stop a running backup:** use `cancelLogicalBackup` or `cancelPhysicalBackup`.

### Download a logical backup

1. Choose a `COMPLETED` backup. Call `createDownloadToken` with its `backupId`.
2. Call `downloadLogicalBackup` with the same ID and the returned `token`. The token works once and expires in 5 minutes.

The downloaded file is decrypted. For SQLite and Files, use this file for recovery.

### Restore a logical backup

1. Confirm which completed backup to use and where to restore it. The target must use the same database engine.
2. Call `startRestore` with `backupId` and `target`.
3. Use the returned `id` with `getRestore` while the status is `IN_PROGRESS`. Check for `COMPLETED` before reporting success.

For the last successful restore, check every page of `listRestores` for each backup and find the latest `COMPLETED` entry.

### Recover a physical PostgreSQL backup

1. Choose a backup, a specific time or the latest available point. For recovery to a specific time, check the available ranges in `getWalStreamStatistics`.
2. Call `createPhysicalRestoreToken` → `downloadPhysicalRestoreSet`. The token works once and expires in 15 minutes.
3. Download the script with `getRecoveryScript`. Run it with the archive path and an output directory.

### Test whether a backup can be restored

- **Run a test:** call `startVerification` with `backupId` or `walSegmentId`. Check `getVerification` while the status is `PENDING` or `RUNNING`.
- **See past tests:** use `listVerifications`.
- **Schedule tests:** use `getVerificationConfig` → `updateVerificationConfig`.

A completed backup means the copy finished. A successful test means the backup worked in a test environment. Neither tells you whether anyone restored the live database.

## Recover Databasus

Use this only when the user asks to recover Databasus itself. Restore application databases separately.

### 1. Prepare the recovery

Run the exact Databasus version that made the backup. Send `POST /api/v1/instance-recoveries` with Bearer authentication and `multipart/form-data`:

- `archive`: upload the `.dbbackup` file.
- `masterKey`: enter the full original key in your HTTP client's form field.

Leave `<token>` and `<master-key>` as placeholders in the example. Keep both values out of command arguments.

```sh
curl -fsS -H 'Authorization: Bearer <token>' -H 'X-Databasus-Client: ai' \
  -F 'archive=@backup.dbbackup' --form-string 'masterKey=<master-key>' \
  'http://127.0.0.1:4005/api/v1/instance-recoveries'
```

This step only prepares the recovery. Use the returned `id` in `GET /api/v1/instance-recoveries/{id}`. Wait for `READY`. On `FAILED`, report `failure` and stop.

### 2. Confirm what will change

Show the backup date and time (`snapshotAt`) and Databasus version (`sourceRelease`). Explain what happens when you apply the backup:

- The saved accounts, settings, master key and backup catalog replace the current ones.
- Everyone is signed out. Scheduled jobs resume immediately.
- API tokens from the backup work again, even if someone deleted them later. Tokens created after the backup stop working.

Wait for explicit approval. Make sure the old instance cannot restart elsewhere.

### 3. Apply and check the result

1. If two-factor sign-in is required, send `POST /api/v1/instance-recoveries/{id}/confirmations` and obtain the requested code.
2. With the same token, send `POST /api/v1/instance-recoveries/{id}/apply` with `{"isReplacementConfirmed":true}`. Include `code` if required.
3. `202` means Databasus accepted the request. Once it's back, use a token from the restored backup to check the same recovery ID for `COMPLETED`.
