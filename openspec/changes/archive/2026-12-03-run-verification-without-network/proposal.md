# Proposal

## Why

The container the agent restores a backup into is attached to a dedicated bridge network with outbound access, and it publishes the PostgreSQL port to the host. A restore runs code from the backup with superuser rights. That code can therefore reach the agent's host, its local network and the cloud metadata endpoint (`169.254.169.254`), which in some clouds hands out the VM's credentials. The verification itself needs no network. The network exists only because the agent connects to the database through the published port.

This change has to land before verification of physical backups, so that feature builds on a container without a network from the start.

## What Changes

- The restore container is created without a network: it has only loopback. No port is published to the host.
- Every access of the agent to the restored database goes through commands inside the container, as `pg_restore`, writing the dump and measuring disk usage already do. This covers waiting for readiness, creating the owner roles from the dump, the TimescaleDB steps before and after the restore, collecting statistics and checking whether the database is alive after a failed step.
- **BREAKING** for the agent: the agent no longer creates or removes job networks. Network creation, port publishing, and network cleanup before a retry and at agent startup are removed. The new version does not remove networks left by crashed jobs of earlier agent versions. The command `docker network prune --filter label=databasus.verification.agent_id`, given in this change's commit message, removes them. There is no transition layer.
- The message about an unreachable database after the readiness timeout carries the output of the last check inside the container instead of a network connection error.
- The `TestVerifyBackup` scenarios no longer depend on Docker's address pools and run in parallel. The description of that dependency is removed from `docs/testing.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `verification-container-resources`: a new requirement isolates the restore container from the network. The requirements about Podman and about an unreachable container speak of a check inside the container instead of a network and a published port.
- `verification-container-cleanup`: cleanup before an attempt and at startup covers only containers, because the agent no longer creates networks.

## Impact

- Agent: `backend/internal/agent/container` (container creation, the Docker engine, leftover cleanup), `backend/internal/agent/verifier`, `backend/internal/agent/restore` (owner roles, TimescaleDB), `backend/internal/agent/runner`, `backend/internal/agent/dbconn`, and the new packages `backend/internal/agent/containerexec` and `backend/internal/agent/psql`.
- The server, the `agent.yaml` contract, the database schema and the frontend do not change.
- Agent tests: unit tests of the container, verifier and runner, the end-to-end scenarios in `backend/internal/agent/e2e`, the rootful Podman subset and the upgrade test.
- Documentation: `docs/testing.md` (address pools and sequential scenarios), and the "Verification agent" section of `docs/architecture.md` gains the network isolation rule.
- The change answers to the root `AGENTS.md` and to `backend/AGENTS.md`, including its "Verification agent" section.

## Out of scope

- Verification of physical backups. It comes as a separate change on top of this one.
- gVisor, microVMs and other container runtimes.
- Other container restrictions: a read-only filesystem, a separate volume for PGDATA, `no-new-privileges`.
- Changing the set of checks and the statistics the agent sends to the server.
- MySQL, MariaDB and MongoDB: the agent verifies only PostgreSQL.
