# Before run

> mise loads the settings from `.env.example` in the repo root for the backend, frontend and docker compose. To change a value, put only that key into an optional `.env` next to it.

## API documentation

Open `/api/docs` on the running instance. Scripts can fetch the user contract at `/api/docs/openapi.yaml` or read `/app/openapi.yaml` inside the Docker container.

## Installation mode

**Docker.** The image and `.env.example` set `DATABASUS_INSTALLATION=docker`. For [local development](#run), use `mise run run`. If Desktop starts instead, check `mise env --json | jq .DATABASUS_INSTALLATION` and remove any empty override from `.env`. Outside mise, export `DATABASUS_INSTALLATION=docker` and set `ENV_MODE` and `DATABASE_DSN`. The server listens on port 4005.

**Desktop.** An unset or empty `DATABASUS_INSTALLATION` selects Desktop. The server requires a [launcher](../docs/architecture.md#configuration). Database commands such as `--list-admins` need the profile’s `desktop.json` and a running PostgreSQL database. `--test-storage` only needs a writable directory. Use `--desktop-profile <directory>` to override the default profile at `%LOCALAPPDATA%\Databasus` on Windows or `$XDG_DATA_HOME/databasus` on Linux. If the XDG path is missing or relative, Linux uses `$HOME/.local/share/databasus`.

The launcher writes an owner-only `desktop.json` with distinct ports. For example, `{"backendPort":4105,"postgresPort":5438,"postgresPassword":"replace-me"}` serves the API at `127.0.0.1:4105` and connects to `databasus` as `postgres` at `127.0.0.1:5438`.

Both modes verify every [required client](../assets/tools/README.md) at startup before opening the internal database or migrating it. A missing, unusable or incompatible client stops startup. Console commands can still run.

# Run

Commands run from the repository root, with the tools from `mise.toml` installed.

To run the backend together with the frontend, the dev database, the test fixtures and the WAL backup source:

> mise run run

The backend runs under [air](.air.toml), which rebuilds and restarts it when a Go file is saved; a build that fails leaves the previous backend serving. Once the backend accepts connections, the [seed command](cmd/seed_dev/doc.go) creates the missing dev items and makes the dev account the bootstrap administrator, leaving the previous holder as an ordinary administrator. The seed requires development mode and the same `DATABASE_DSN` as the running backend; authentication and ordinary item creation use the public API, and the privilege assignment uses the local database. To run the seed again against the running app, from `backend/`:

> go run ./cmd/seed_dev

To run every test, as a person:

> mise run test

To run the tests an OpenSpec change's test plan selects:

> mise run test-change <change>

Before commit:

> mise run lint

# Verification agent

To build the agent directly from the repository root:

```sh
CGO_ENABLED=0 go -C backend build -o temp/verification-agent/databasus-verification-agent ./cmd/verification-agent
```

Run `backend/temp/verification-agent/databasus-verification-agent run --help` for connection and resource flags. [Testing](../docs/testing.md#commands) lists the agent's Docker and Podman suites.

# Migrations

The backend applies pending migrations on startup. To create a migration:

> goose -dir backend/migrations create MIGRATION_NAME sql

To apply or roll back migrations on the dev database, from a shell with mise activated (goose reads `GOOSE_DRIVER` and `GOOSE_DBSTRING` from the environment):

> goose -dir backend/migrations up

> goose -dir backend/migrations down
