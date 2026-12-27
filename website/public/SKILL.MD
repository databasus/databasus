---
name: databasus-install
description: Install Databasus, create an account and API token or recover Databasus after losing a server.
---

# Install Databasus

First read [llms.txt](https://databasus.com/llms.txt) to understand what Databasus backs up and how it works. If Databasus is already running, go straight to `http(s)://<instance>:<port>/SKILL.MD`.

## Tone of voice

Reply in the user's language. Assume they may be a junior developer, building with AI or entirely new to tech. Keep it short and skip jargon and details they don't need.

Always take the simplest path. Ask only when necessary. Pair every question with one concrete recommendation and a brief reason so the user can just say “Yes, go ahead.”

- “I'd run Databasus on a server that stays on so backups continue when your computer is off. Do you have one we can use?”
- “Since you don't have a server, I suggest Databasus Desktop. Your computer needs to be awake for backups. Shall I set it up?”
- “Can I use an existing SSH connection to your server? That way you can keep passwords and private keys out of chat.”

## Choose a host

Use server installation by default.

- On a server, use [Docker Compose](https://databasus.com/installation/index.md) and enable Docker at boot.
- If there's no server, recommend Desktop for Windows or Linux. Remind the user to keep the computer awake for scheduled backups. Send the user to [Download Databasus Desktop](https://databasus.com/installation/). Under **For desktops** at the top, a user can choose the operating system and architecture, then click **Download**. If the site is unavailable, download the matching package from [GitHub Releases](https://github.com/databasus/databasus/releases).

## Start Databasus on a server

Save this as `docker-compose.yml`:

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

## Create an account and API token

Replace `alex@example.com` with the user's sign-in email. Run the commands one at a time.

For an existing account, reuse the user's saved token. If the token is lost, run only the `--create-api-token` command with the user's sign-in email.

**Docker:**

```sh
# Create the first account
docker exec databasus databasus --create-user --role=admin --email=alex@example.com

# Immediately issue the account's API token (you will use)
docker exec databasus databasus --create-api-token --email=alex@example.com
```

**Desktop:** Open Databasus and leave it running. Run the commands as the same user.

Windows (PowerShell):

```powershell
# Create the first account
& "$env:ProgramFiles\Databasus\resources\databasus.exe" --create-user --role=admin --email=alex@example.com

# Immediately issue the account's API token
& "$env:ProgramFiles\Databasus\resources\databasus.exe" --create-api-token --email=alex@example.com
```

Linux:

```sh
# Create the first account
/opt/databasus/resources/databasus --create-user --role=admin --email=alex@example.com

# Immediately issue the account's API token (you will use)
/opt/databasus/resources/databasus --create-api-token --email=alex@example.com
```

## Connect to Databasus

Give the user their sign-in URL, email and generated password. Recommend changing the password after sign-in.

Save the token in the user's credential manager for this account and server URL or Desktop profile. Tell the user where you saved it and reuse it for future requests. Suggest revoking it in their profile only when they no longer need it.

Use the actual host and port in these links (Server defaults to `4005`):

- Sign in: `http(s)://<instance>:<port>/`
- Agent instructions: `http(s)://<instance>:<port>/SKILL.MD`
- Interactive API docs: `http(s)://<instance>:<port>/api/docs`
- OpenAPI: `http(s)://<instance>:<port>/api/docs/openapi.yaml`
- API: `http(s)://<instance>:<port>/api/v1`

Read the instance's `SKILL.MD` first. For API calls such as `GET /api/v1/workspaces`, send `Authorization: Bearer <token>` over HTTP(S) or loсalhost.

For Desktop, use `http://127.0.0.1:<backendPort>` as the base URL. Read only `backendPort` from the running user's `desktop.json` after each launch. Never print the file: it contains a database password.

- Windows: `%LOCALAPPDATA%\Databasus\desktop.json`
- Linux: `$XDG_DATA_HOME/databasus/desktop.json` if `XDG_DATA_HOME` is absolute, otherwise `$HOME/.local/share/databasus/desktop.json`.

## If the user asks to recover Databasus

1. Start Databasus as above, using the exact version that made the `.dbbackup`, including the patch (`databasus/databasus:v<version>`). If you don't know version, Databasus will say the version in the error during restore (it is safe).
2. On a fresh instance, create the user's account and issue a token as above.
3. Before setting up any backups, open **Recover Databasus** in `http(s)://<instance>:<port>/SKILL.MD`. Follow that release's API instructions to upload the `.dbbackup` and the original master key saved separately.
