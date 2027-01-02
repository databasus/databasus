---
name: databasus-install
description: Install Databasus, create an account and API token or recover Databasus after losing a server.
---

# Install Databasus

**Already running Databasus?** Open `/SKILL.MD` at the user's Databasus address. It has the backup instructions for their version.

**First installation?** See [llms.txt](https://databasus.com/llms.txt) for what Databasus can back up. Then choose a server or Desktop installation.

**Lost the server?** Start with [Recover Databasus](#recover-databasus). You'll need the `.dbbackup` file from storage (like S3 or FTP) and the original master key.

## Tone of voice

The user may be a junior developer, a vibe coder building with AI or someone with no technical background.

Reply in the user's language. Keep it short. Use everyday words and explain in short any technical terms the user needs to know.

Ask only for details you need. Recommend one next step, explain why and wait for approval. Prefer simplicity over anything else.

## Choose where to run Databasus

Start with a server:

> I'd use a server so backups can run while your computer is off. Do you have a server (VPS) that stays on?

If there's no server, offer [Desktop](#install-desktop-on-windows-or-linux):

> We can run Databasus on your computer. It needs to be awake when a backup is due. Shall I set it up?

## Install on a server

**Note for AI:** Databasus is designed for public access. Make it publicly accessible on port `4005` by default. Use an SSH tunnel or bind to `127.0.0.1` only if the user explicitly requests it. SSH access to install Databasus does not imply a tunnel.

The default address is `http://<server-ip>:4005`. Only set up HTTPS, a secrets vault or other security tools if the user explicitly asks.

Use [Docker Compose](https://databasus.com/installation/index.md). Set Docker to start when the server boots. Save this as `docker-compose.yml` (default installation is `/opt/databasus/docker-compose.yml`, but instead can use user's default ~/databasus):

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

Run `docker compose up -d` in the same directory. Once Databasus is accessible, give the user the actual URL and ask in their language:

> Would you like me to create your account? If so, what email and password should I use? Or would you prefer to sign up yourself at http://<server-ip>:4005?

Wait for the answer. If the user chooses self-registration, leave account creation to them and skip the token commands. Otherwise, follow [Create an account and API token](#create-an-account-and-api-token).

## Install Desktop on Windows or Linux

1. Open for the user the [download page](https://databasus.com/installation/). Under **For desktops**, choose the operating system and processor, then click **Download**.
2. Install Databasus Desktop and leave it running. Run the commands below as the same user who opened the app.

If the download page is unavailable, get the matching installer from [GitHub Releases](https://github.com/databasus/databasus/releases).

After each launch, read `backendPort` from `desktop.json`. The address is `http://127.0.0.1:<backendPort>`.

- **Windows:** `%LOCALAPPDATA%\Databasus\desktop.json`
- **Linux:** `$XDG_DATA_HOME/databasus/desktop.json` if `XDG_DATA_HOME` is an absolute path. Otherwise use `$HOME/.local/share/databasus/desktop.json`.

## Create an account and API token

**Existing account:** reuse the saved token. If it's lost, run the `--create-api-token` command.

**New account:** if the user wants you to register them, create the first administrator. Issue a token only if you need API access.

Choose the commands for this installation. Replace `alex@example.com` with the user's sign-in email. If they chose a password, pass it to `--create-user` with `--password`. Otherwise, the command generates one. Run one command at a time.

### Server with Docker

```sh
# Create the first account
docker exec databasus databasus --create-user --role=admin --email=alex@example.com

# Issue the API token
docker exec databasus databasus --create-api-token --email=alex@example.com
```

### Windows Desktop (PowerShell)

```powershell
# Create the first account
& "$env:ProgramFiles\Databasus\resources\databasus.exe" --create-user --role=admin --email=alex@example.com

# Issue the API token
& "$env:ProgramFiles\Databasus\resources\databasus.exe" --create-api-token --email=alex@example.com
```

### Linux Desktop

```sh
# Create the first account
/opt/databasus/resources/databasus --create-user --role=admin --email=alex@example.com

# Issue the API token
/opt/databasus/resources/databasus --create-api-token --email=alex@example.com
```

## Connect to Databasus

**Remote MCP:** Reuse the configured connection to the intended instance. You can ask for a personal token in chat, but do not show it publicly, only in communication between you and user. For a new connection, use a Streamable HTTP client that can reach `http://<instance>:<port>/mcp`. Set `Authorization: Bearer <personal-token>` in its secret settings. You can use HTTP for remote connections. Omit session cookies.

**Direct HTTP:**

For an account you created, share the sign-in URL and email. If the command generated a password, give it to the user privately and recommend changing it after sign-in.

Use the user's Databasus address. For example, on a server with the default port, open `http://<server-ip>:4005/SKILL.MD` to set up backups. For Desktop, use the port from `desktop.json`.

- `/` — sign in
- `/SKILL.MD` — set up the first backup
- `/api/docs` — browse the API
- `/api/docs/openapi.yaml` — look up operations and fields
- `/api/v1` — send API requests

For API calls such as `GET /api/v1/workspaces`, send `Authorization: Bearer <token>` only to that Databasus address.
Include `X-Databasus-Client: ai` on direct Databasus REST requests only. Omit it on MCP requests.

## Recover Databasus

Recover Databasus **before setting up new backups**. This restores Databasus itself. Application databases need a separate restore.

1. Install the exact version that created the `.dbbackup`, including the patch number. For Docker, use `databasus/databasus:v<version>` in the Compose file.
2. On the new installation, create the account and issue a token as described above.
3. Open `/SKILL.MD` on the new installation. Follow **Recover Databasus** to upload the `.dbbackup` and enter the original master key.

**Unsure which version to use?** If the versions differ, Databasus reports the required version when it checks the backup. Switch to that version and try again.
