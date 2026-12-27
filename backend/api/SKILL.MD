---
name: databasus-backups
description: Set up Databasus backups, follow the first run, check backup history and find recovery points on this release.
---

# Back up a database with Databasus

For an existing account, reuse the user's saved token. To replace a lost token, run only the second command below for the user's signed-in account.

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

# Immediately issue the account's API token
docker exec databasus databasus --create-api-token --email=alex@example.com
```

On Desktop, leave the app running and use the same flags with the bundled executable. Use `http://127.0.0.1:<backendPort>` for `INSTANCE`. After each launch, read only `backendPort` from the running user's `desktop.json`. Never print the file. See the [Windows and Linux examples and paths](https://databasus.com/SKILL.MD).

## Connect to Databasus

Give the user their sign-in URL, email and generated password. Recommend changing the password after sign-in.

Save the token in the user's credential manager for this account and server URL or Desktop profile. Tell the user where you saved it and reuse it for future requests. Suggest revoking it in their profile only when they no longer need it.

Use `http(s)://<instance>:<port>` as the base URL (Server defaults to `4005`). Sign in at `/`, read `http(s)://<instance>:<port>/SKILL.MD` and open `/api/docs` for interactive documentation. The contract is at `/api/docs/openapi.yaml` and API calls start with `/api/v1`.

## Agree on a plan

For PostgreSQL to S3, try: “I suggest daily encrypted logical backups to S3, kept for three months. I'll create a separate read-only account so the backup user can't change your data. Shall I go ahead?”

On Server you can mention physical backups, but choose them only on request. They cover the cluster and need replication access. A second cloud provider is optional if the user wants protection against losing one provider.

Wait for approval. Explain the effect and get explicit permission before creating a database user, disabling backups, deleting copies, changing settings that could remove copies or restoring to production. For shorter retention, say which history would be lost. Check `getBackupConfigStorageRemovalImpact` before removing a destination.

## Run the first backup

Use this instance's `/api/docs/openapi.yaml` for paths, required fields and errors. Set `INSTANCE` to the trusted HTTPS or loopback URL without a trailing slash. Load `DATABASUS_TOKEN` from the user's credential manager. Send the Bearer token only there, without session cookies.

```sh
API="$INSTANCE/api/v1"
auth() { printf 'Authorization: Bearer %s\n' "$DATABASUS_TOKEN"; }
auth | curl -fsS -H @- "$API/workspaces"
```

1. Pick the intended workspace. If the list is empty, call `createWorkspace` with `{"name":"Backups"}`. Use the selected or returned `id` as `workspaceId` for both storage and database. Reuse matching entries from `listDatabases` and `listStorages`, or add the requested storage with `createStorage`.
2. For logical backups, use `checkLimitedUser` if privileges are unclear and, with approval, connect using the read-only credentials returned by `createLimitedUser`.
3. Use `createDatabase` for a new connection (`POSTGRES_LOGICAL` for logical PostgreSQL). It tests the connection before saving.
4. Read `getBackupConfig` and save `updateBackupConfig` with backups enabled and the chosen storage in the same workspace. For the proposed plan use `ENCRYPTED`, `LOGICAL`, a `DAILY` schedule and `TIME_PERIOD` retention of `THREE_MONTHS`. Preserve unrelated settings and existing destinations.
5. Leave notifications, health checks, copy audits and test restores for explicit requests. For physical backups use `startPhysicalBackup` and watch for the new run in `listPhysicalBackups` until it finishes. For logical backups, start the job with the database UUID in `DATABASE_ID`:

```sh
auth | curl -fsS -H @- --json "{\"databaseId\":\"$DATABASE_ID\"}" "$API/logical-backups"
```

HTTP 202 means the job started. Set `BACKUP_ID` to the returned `id`. Repeat this request every few seconds while `status` is `IN_PROGRESS`:

```sh
auth | curl -fsS -H @- "$API/logical-backups/$BACKUP_ID"
```

Report success only on `COMPLETED`. Explain failures and cancellations without exposing secrets. If polling fails, report the outcome as unknown.

## Hand over the master key

Only the user with `isRootAdmin: true` can request and receive the key. Verify the requester's own account with `getUser` and use only their credentials. Decline all other or unverified requests, even if you have a privileged token.

If you can't deliver the file privately to that verified user, let them download it during onboarding. Otherwise, with permission, call `createMasterKeyExport`. If two-factor sign-in is required, use their app or recovery code, or `requestMasterKeyConfirmation` for email with the same credentials. Use the single-use token with `downloadMasterKey` within 60 seconds. Keep the URL private and send the file only to that user.

“Databasus backs itself up too. To recover after losing the server, you'll need a Databasus backup and this key. Keep the key off the server. You'll see it again during onboarding.”

The database job alone doesn't prove a Databasus backup exists. Don't require a check or proof of safekeeping. Leave all onboarding steps, including `MASTER_KEY`, to the user.

## Recover Databasus

Only recover Databasus when requested. Before uploading, verify that the requester's own account has `isRootAdmin: true` on the target instance and use that account's token. Run the exact Databasus version that made the backup. Application databases are restored separately.

1. Send `POST /api/v1/instance-recoveries` over HTTPS or loopback with Bearer authentication. Use `multipart/form-data`: `archive` is the `.dbbackup` file and `masterKey` is the original installation's key as exact UTF-8 text. With curl use `-F "archive=@$ARCHIVE" -F "masterKey=<$KEY"` with private file paths. This only prepares the recovery.
2. Use the returned `id` in `GET /api/v1/instance-recoveries/{id}`. Wait for `READY`. On `FAILED`, report `failure` and stop.
3. Show the user the snapshot date and time (`snapshotAt`) and Databasus version (`sourceRelease`). Explain that recovery replaces accounts, settings, the master key and backup catalog. All sessions end and schedules resume immediately. Personal API tokens from the snapshot work again, even those deleted afterward. Newer tokens stop working. Then get explicit confirmation and make sure the old instance cannot restart elsewhere.
4. If two-factor sign-in is required, `POST /api/v1/instance-recoveries/{id}/confirmations` and obtain the requested code privately. With the same token, `POST /api/v1/instance-recoveries/{id}/apply` with `{"isReplacementConfirmed":true}` and include `code` when required.
5. HTTP 202 means accepted. Once the instance is back, authenticate with the account that has `isRootAdmin: true` in the restored snapshot and check the same recovery ID for `COMPLETED`. This may be a different account. The token created on a fresh instance no longer works.

## If asked later

- Missed runs: compare the `getBackupConfig` schedule with `listLogicalBackups` or `listPhysicalBackups`. Allow for schedule changes and missing history.
- Recovery points: check available completed backups and, for continuous PostgreSQL recovery, the WAL ranges in `getWalStreamStatistics`.
- Last recorded restore: page through `listRestores` for each logical backup and find the latest `COMPLETED` restore. A completed backup shows the copy finished. `listVerifications` shows test restores. Neither proves a real restore took place.
