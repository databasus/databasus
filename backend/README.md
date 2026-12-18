# Before run

> mise loads the settings from `.env.example` in the repo root for the backend, frontend and docker compose. To change a value, put only that key into an optional `.env` next to it.

## Installation mode

The Docker image and the repository’s `.env.example` set `DATABASUS_INSTALLATION=docker`. mise loads the example first and applies only local overrides from `.env`. Check `mise env --json | jq .DATABASUS_INSTALLATION` if the wrong mode starts. Remove any empty override from the local file. Outside mise, export `DATABASUS_INSTALLATION=docker` before starting the server or a console command. Supply `ENV_MODE` and `DATABASE_DSN` as usual. The server listens on `:4005`.

With the selector unset or empty, `databasus` opens Desktop. The launcher must first start PostgreSQL 17 on loopback with the `databasus` database and prepare a private profile. Windows uses `%LOCALAPPDATA%\Databasus`. Linux uses `$XDG_DATA_HOME/databasus` or `$HOME/.local/share/databasus` if the XDG path is missing or relative. Use `--desktop-profile <directory>` for a separate installation. The same choice applies to `--list-admins` and other commands. Only `--test-storage` needs just a writable directory.

The launcher writes `desktop.json` with owner-only access. For example, `{"backendPort":4105,"postgresPort":5438,"postgresPassword":"replace-me"}` starts the API on `127.0.0.1:4105` and connects as `postgres` on `127.0.0.1:5438`. The two ports must be different. The backend keeps its files in `databasus-data` under the profile. It resolves `ui/build`, `assets/tools` and `sqlite-reader-binaries` beside the executable.

To disable anonymous reports, put `IS_DISABLE_ANONYMOUS_TELEMETRY=true` in `.env` next to `desktop.json` and restart Databasus. On Linux, use a regular file owned by the profile owner with a single link and no group or other write access. The launcher accepts `0644` inside the private profile and refuses unsafe paths before startup. A process-level opt-out also takes effect. Desktop ignores all other settings in that file. If the backend cannot read or parse the profile’s `.env`, or if either source supplies an invalid telemetry value, it logs a warning and continues with reporting disabled. Docker rejects invalid settings at startup.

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
