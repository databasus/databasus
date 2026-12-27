---
name: databasus-backups
description: Set up Databasus backups, follow the first run, check backup history and find recovery points on this release.
---

# Back up a database with Databasus

For an existing account, reuse the user's saved token. If the token is lost, run only the `--create-api-token` command with the user's sign-in email.

## Tone of voice

Reply in the user's language. Assume they may be a junior developer, building with AI or entirely new to tech. Keep it short and skip jargon and details they don't need.

Always take the simplest path. Ask only when necessary. Pair every question with one concrete recommendation and a brief reason so the user can just say “Yes, go ahead.” Wait for approval and report what actually happened.

- “I suggest backing up your app's database daily to the S3 bucket you already connected. That way you won't need to set up storage again. Shall I go ahead?”
- “The first backup is running. I'll let you know when it finishes.”
- “S3 blocked the upload. I suggest giving Databasus permission to write to this bucket. Shall I show you how?”

## If you need to install Databasus

Ask first about an always-on VPS or remote server. Without one, share the [Desktop download page](https://databasus.com/installation/). Under **For desktops** at the top, choose the operating system and architecture, then click **Download**. If the site is unavailable, download the matching package from [GitHub Releases](https://github.com/databasus/databasus/releases). On Desktop, offer only logical PostgreSQL backups and keep the computer awake for scheduled runs.

On a server, enable Docker at boot and save this as `docker-compose.yml`:

```yaml
services:
  databasus:
    container_name: databasus
    image: databasus/databasus:latest
    ports:
      - "4005:4005"
    volumes:
      - ./databasus-data:/databasus-data
    restart: unless-stopped
```

Run `docker compose up -d` in the same directory. As soon as Databasus is ready, create the user's account.

Replace `alex@example.com` with the user's sign-in email. Run the commands one at a time.

```sh
# Create the first account
docker exec databasus databasus --create-user --role=admin --email=alex@example.com

# Immediately issue the account's API token (you will use it)
docker exec databasus databasus --create-api-token --email=alex@example.com
```

On Desktop, leave the app running and use the same flags with the bundled executable. Use `http://127.0.0.1:<backendPort>` as the base URL. After each launch, read only `backendPort` from the running user's `desktop.json`. Never print the file. See the [Windows and Linux examples and paths](https://databasus.com/SKILL.MD).

## Connect to Databasus

Give the user their sign-in URL, email and generated password. Recommend changing the password after sign-in.

Save the token in the user's credential manager for this account and server URL or Desktop profile. Tell the user where you saved it and reuse it for future requests. Suggest revoking it in their profile only when they no longer need it.

Use `http(s)://<instance>:<port>` as the base URL (Server defaults to `4005`). Sign in at `/`, read `http(s)://<instance>:<port>/SKILL.MD` and open `/api/docs` for interactive documentation. The contract is at `/api/docs/openapi.yaml` and API calls start with `/api/v1`.

## Agree on a plan

For PostgreSQL to S3, try: “I suggest daily encrypted logical backups to S3 with GFS retention. We'll keep 7 daily, 4 weekly, 12 monthly and 1 yearly backup. I'll create a separate read-only account so the backup user can't change your data. Let's continue?”

On Server you can mention physical backups, but choose them only on request. They cover the cluster and need replication access. A second cloud provider is optional if the user wants protection against losing one provider.

Wait for approval. Explain the effect and get explicit permission before creating a database user, disabling backups, deleting copies, changing settings that could remove copies or restoring to production. For shorter retention, say which history would be lost. Check `getBackupConfigStorageRemovalImpact` before removing a destination.

## Run the first backup

Use this instance's `/api/docs/openapi.yaml` for paths, required fields and errors. In each example, replace `http://127.0.0.1:4005` with the trusted HTTPS or loopback URL. Send the token only to that instance without session cookies.

The `curl` examples use `<token>` for illustration only. Set the real Bearer token from the user's credential manager through your HTTP client's header API. Never put it in command arguments.

```sh
curl -fsS -H 'Authorization: Bearer <token>' 'http://127.0.0.1:4005/api/v1/workspaces'
```

1. Pick the intended workspace. If the list is empty, call `createWorkspace` with `{"name":"Backups"}`. Use the selected or returned `id` as `workspaceId` for both storage and database. Reuse matching entries from `listDatabases` and `listStorages`, or add the requested storage with `createStorage`.
2. For logical backups, use `checkLimitedUser` if privileges are unclear and, with approval, connect using the read-only credentials returned by `createLimitedUser`.
3. Use `createDatabase` for a new connection (`POSTGRES_LOGICAL` for logical PostgreSQL). It tests the connection before saving.
4. Read `getBackupConfig` and save `updateBackupConfig` with backups enabled and the chosen storage in the same workspace. For the proposed plan, use `ENCRYPTED`, `LOGICAL` and a `DAILY` schedule. Set the retention `policy` to `GFS` with `gfsHours: 0`, `gfsDays: 7`, `gfsWeeks: 4`, `gfsMonths: 12` and `gfsYears: 1`. Preserve unrelated settings and existing destinations.
5. Leave notifications, health checks, copy audits and test restores for explicit requests. For physical backups use `startPhysicalBackup` and watch for the new run in `listPhysicalBackups` until it finishes. For logical backups, replace `<database-id>` with the database UUID and start the job:

```sh
curl -fsS -H 'Authorization: Bearer <token>' --json '{"databaseId":"<database-id>"}' 'http://127.0.0.1:4005/api/v1/logical-backups'
```

HTTP 202 means the job started. Replace `<backup-id>` with the returned `id`. Repeat this request every few seconds while `status` is `IN_PROGRESS`:

```sh
curl -fsS -H 'Authorization: Bearer <token>' 'http://127.0.0.1:4005/api/v1/logical-backups/<backup-id>'
```

Report success only on `COMPLETED`. Explain failures and cancellations without exposing secrets. If polling fails, report the outcome as unknown.

## Remind the user to save the master key

“Sign in to Databasus and save your master key somewhere off the server. You'll need it to restore Databasus from a backup.”

## Recover Databasus

Only recover Databasus when requested. Run the exact Databasus version that made the backup. Application databases are restored separately.

1. Send `POST /api/v1/instance-recoveries` over HTTPS or loopback with Bearer authentication. Use `multipart/form-data`: upload the `.dbbackup` file as `archive` and paste the full original key exactly as saved into your HTTP client's `masterKey` text field. Keep the real key out of command arguments. This only prepares the recovery.

   This `curl` example only illustrates the form fields. Leave `<token>` and `<master-key>` as placeholders in the shell.

   ```sh
   curl -fsS -H 'Authorization: Bearer <token>' -F 'archive=@backup.dbbackup' --form-string 'masterKey=<master-key>' 'http://127.0.0.1:4005/api/v1/instance-recoveries'
   ```

2. Use the returned `id` in `GET /api/v1/instance-recoveries/{id}`. Wait for `READY`. On `FAILED`, report `failure` and stop.
3. Show the user the snapshot date and time (`snapshotAt`) and Databasus version (`sourceRelease`). Explain that recovery replaces accounts, settings, the master key and backup catalog. All sessions end and schedules resume immediately. Personal API tokens from the snapshot work again, even those deleted afterward. Newer tokens stop working. Then get explicit confirmation and make sure the old instance cannot restart elsewhere.
4. If two-factor sign-in is required, `POST /api/v1/instance-recoveries/{id}/confirmations` and obtain the requested code. With the same token, `POST /api/v1/instance-recoveries/{id}/apply` with `{"isReplacementConfirmed":true}` and include `code` when required.
5. HTTP 202 means accepted. Once the instance is back, use the user's token from the restored snapshot and check the same recovery ID for `COMPLETED`. The token created on a fresh instance no longer works.

## If asked later

- Missed runs: compare the `getBackupConfig` schedule with `listLogicalBackups` or `listPhysicalBackups`. Allow for schedule changes and missing history.
- Recovery points: check available completed backups and, for continuous PostgreSQL recovery, the WAL ranges in `getWalStreamStatistics`.
- Last recorded restore: page through `listRestores` for each logical backup and find the latest `COMPLETED` restore. A completed backup shows the copy finished. `listVerifications` shows test restores. Neither proves a real restore took place.
