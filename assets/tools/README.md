Pre-built DB client binaries committed to the repo so that local dev,
CI, and the Docker image all read from one place. The Go backend
resolves them at runtime via `runtime.GOOS`+`runtime.GOARCH` →
`assets/tools/<arch-key>/<db>/<db>-<v>/bin/<command>`.

The checklist for adding a version and for refreshing a patch level is the
`client-tool-bundles` skill in `.agents/skills/client-tool-bundles/SKILL.md`.

Databasus checks every listed client at startup, even for engines with no configured databases. Docker requires the full list below. Desktop requires all logical clients and omits the four physical PostgreSQL tools. Linux arm64 omits MySQL 5.7 in both modes. Linux uses the `x64` and `arm` directories. Windows Desktop places clients in `windows-x64` with the `.exe` suffix. The [Desktop builder](../../scripts/desktop/README.md) reads the inventory through `bundles.GetRequirements` and creates a separate directory outside the tracked assets.

## Desktop runtime requirements

- Linux x64 and arm64 need the system glibc loader, glibc, libgcc, libstdc++ with GLIBCXX_3.4.30, Kerberos GSSAPI, PAM, libsystemd and system time zone data. Debian 12 provides a baseline. The glibc version alone does not determine compatibility. The Desktop tool bundle includes the other libraries from [pinned packages](../../tools/dependencies/desktop.json). MongoDB uses system GSSAPI. MySQL 26 keeps its private OpenSSL. Only x64 includes the ncurses 5 libraries for MySQL 5.7.
- Windows x64 needs the Windows system DLLs and Universal CRT. Desktop places the Visual C++ libraries from MariaDB 13.0 beside the SQL commands. The [tracked Desktop files](../desktop/) include the PostgreSQL 17 server, modules and shared data from the same EDB ZIP as the 17 clients. Only the refresh command extracts vendor archives. [Windows archive pins](../../tools/dependencies/windows-clients.txt) track the upstream releases in the tables below, including four-part MySQL versions. Windows test setup installs the clients separately.

## Layout by platform

```
assets/tools/<arch>/
  postgresql/postgresql-{12,13,14,15,16,17,18,19}/bin/
    pg_dump, pg_restore, psql
  postgresql/postgresql-{17,18,19}/bin/
    pg_basebackup, pg_receivewal, pg_combinebackup, pg_waldump
  mysql/mysql-{5.7,8.0,8.4,9,26}/bin/
    mysql, mysqldump
  mysql/mysql-26/lib/private/
    libssl.so.3, libcrypto.so.3
  mariadb/mariadb-{10.6,12.3,13.0}/bin/
    mariadb, mariadb-dump
  mongodb/bin/
    mongodump, mongorestore
```

`<arch>` keys (mapping in `backend/internal/engines/clienttools/bundle_root.go`):

| GOOS / GOARCH     | key   | size    |
|-------------------|-------|---------|
| `linux` / `amd64` | `x64` | ~217 MB |
| `linux` / `arm64` | `arm` | ~195 MB |

A directory name is a release line, not a patch level: `mysql-26` holds one
26.x build and serves every MySQL 26.x server, `mariadb-13.0` one 13.0.x build
and every MariaDB 13.x server. The startup check runs each binary's version
flag and rejects a bundle whose version belongs to a different line, so the
name and the bytes cannot drift apart unnoticed.

Bundled PostgreSQL minors (identical on both arches, Debian bookworm pgdg):

| major | minor | source package                    |
|-------|-------|-----------------------------------|
| 12    | 12.22 | `12.22-3.pgdg12+1` (final, EOL)   |
| 13    | 13.23 | `13.23-1.pgdg12+1` (final, EOL)   |
| 14    | 14.25 | `14.25-1.pgdg12+1` (final, EOL)   |
| 15    | 15.20 | `15.20-1.pgdg12+1`                |
| 16    | 16.16 | `16.16-1.pgdg12+1`                |
| 17    | 17.12 | `17.12-1.pgdg12+1`                |
| 18    | 18.7  | `18.7-1.pgdg12+2`                 |
| 19    | 19.0  | `19.0-2.pgdg12+1`                 |

Majors 12, 13 and 14 are past upstream EOL, so those minors are the last ones
that will ever exist. Keep every binary within one major on the same package build —
a `pg_dump` older than its sibling `pg_basebackup` is how issue #725 (pg_dump
18.1 silently emitting wrong sequence values) survived unnoticed.

Bundled MySQL patches (identical on both arches, upstream glibc2.28 tarballs
from `https://cdn.mysql.com/Downloads/MySQL-<dir>/mysql-<patch>-linux-glibc2.28-{x86_64,aarch64}.tar.xz`,
where `<dir>` is `8.0`, `8.4`, `9.7` or `26.10`. MySQL 5.7 uses the archived
`mysql-5.7.44-linux-glibc2.12-x86_64.tar.gz` from
`https://cdn.mysql.com/archives/mysql-5.7/`):

| bundle       | patch     | notes |
|--------------|-----------|-------|
| `mysql-5.7`  | 5.7.44    | final patch of the line, amd64 only |
| `mysql-8.0`  | 8.0.46    | final patch of the line |
| `mysql-8.4`  | 8.4.13.1  | long-term support line |
| `mysql-9`    | 9.7.4.1   | serves every 9.x server |
| `mysql-26`   | 26.10.0.1 | uses calendar versions, serves every 26.x server and ships its own OpenSSL |

The clients omit the fourth version component in `--version` output.
Use the archive and file hashes in `tools/dependencies/clients.json` to
identify the exact security patch.

Bundled MariaDB patches, unpacked from the vendor's own package repositories
by `tools/refresh-mariadb-bundle.sh`:

| bundle         | patch    | source repository and suite            |
|----------------|----------|----------------------------------------|
| `mariadb-10.6` | 10.6.28  | `repo/10.6/ubuntu`, `ubu2204`          |
| `mariadb-12.3` | 12.3.4   | `repo/12.3/debian`, `deb12` (bookworm) |
| `mariadb-13.0` | 13.0.2   | `repo/13.0/ubuntu`, `ubu2204`          |

MariaDB ships three client tiers, mapped to server versions in
`backend/internal/engines/mariadb/version.go`:

- `10.6` (legacy) serves MariaDB 5.5 and 10.1. It exists because the newer
  clients query `generation_expression`, a column MariaDB added in 10.2.
  In 10.6 the real programs are still named `mysql` and `mysqldump`; the
  refresh script installs them under the `mariadb` names the backend uses.
- `12.3` (modern) serves every line from 10.2 through 12.x.
- `13.0` serves the 13 line, which the 12.3 client predates.

Bundled MongoDB Database Tools, `mongodump` and `mongorestore` copied
unmodified from the vendor's `ubuntu2204` archives listed in
`https://downloads.mongodb.org/tools/db/release.json`:

| arch  | release  | archive                                                                                           | archive sha256                                                     |
|-------|----------|---------------------------------------------------------------------------------------------------|--------------------------------------------------------------------|
| `x64` | 100.20.1 | `https://fastdl.mongodb.org/tools/db/mongodb-database-tools-ubuntu2204-x86_64-100.20.1.tgz`       | `2d56bb351383f7a42ffb866666631da8b7bcd82503b273e0c16d3be201ad12c1` |
| `arm` | 100.20.1 | `https://fastdl.mongodb.org/tools/db/mongodb-database-tools-ubuntu2204-arm64-100.20.1.tgz`        | `02e492384155af7d0623148668bc9eaf228529c32555e33d450b3ec18c8dcdd0` |

One release serves every supported server: the vendor lists 4.2 through 9.0
for 100.20.1, and the backend accepts every release of the 9 line. Take both
architectures from the same build family; `debian12` has no arm64 archive.
MongoDB 4.0 is not supported (wire version 7, requires older mongodump).

Notes:
- MySQL `5.7` is amd64-only — `arm/mysql/mysql-5.7/` is intentionally absent,
  because upstream never built a 5.7 client for aarch64. A MySQL 5.7 server is
  refused at the connection test on an arm64 deployment.

Shared libraries the binaries need from the runtime image
(`debian:bookworm-slim`, glibc 2.36; the MySQL clients target glibc 2.28 or
lower, and the PostgreSQL and MariaDB clients and the MongoDB tools need 2.34):

| library                             | needed by                                    |
|-------------------------------------|----------------------------------------------|
| `libc`, `libm`, `libgcc_s`, `libstdc++` | everything                                |
| `libssl.so.3`, `libcrypto.so.3`     | MySQL 8.0 to 9 and MariaDB clients, `libpq`   |
| `libz.so.1`, `libzstd.so.1`, `liblz4.so.1` | MariaDB clients, `libpq`               |
| `libncurses.so.6`, `libtinfo.so.6`  | MySQL 8.0+ and MariaDB interactive clients    |
| `libncurses.so.5`, `libtinfo.so.5`  | the MySQL 5.7 interactive client only         |
| `libreadline.so.8`                  | `psql` for PostgreSQL 13 and later, plus 12 on arm64            |
| `libedit.so.2`                      | every `mariadb` interactive client, and `psql` for PostgreSQL 12 on x64 |
| `libpq.so.5`                        | the PostgreSQL clients; at least as new as the newest bundled major |
| `libgssapi_krb5.so.2`               | the MongoDB tools                             |

The MySQL 26 clients are the exception for OpenSSL: they call symbols from
OpenSSL 3.2, while bookworm ships 3.0. Their `RUNPATH` is
`$ORIGIN/../lib/private`, so `mysql-26/lib/private/` holds the `libssl.so.3`
and `libcrypto.so.3` (OpenSSL 3.5.9) from the same upstream tarball as the
binaries, and the loader picks them before the image's copies.

`libedit.so.2` is not installed explicitly in the `Dockerfile`: it reaches the
image as a dependency of `postgresql-common`. A change that drops that package
takes the MariaDB interactive client with it.

Exact release versions, vendor build families, archive URLs, SHA256 checksums and committed-file hashes for both
architectures are recorded in `tools/dependencies/clients.json`. The offline
`mise run verify-deps` checks these local files and their executable permissions.
The [upgrade guide](../../docs/how-to-upgrade-deps.md) describes source review
and download verification. These local hashes preserve the existing MySQL
binaries; they do not claim byte equality with the archive members. The MongoDB
tools remain unmodified vendor binaries.

To refresh a tool set, verify its recorded source archive, extract the selected
programs and update the source records with the resulting file hashes.
For PostgreSQL the source
is `postgresql-client-<major>` from `apt.postgresql.org` for `bookworm`; the
PostgreSQL 17, 18 and 19 `pg_waldump` binaries come from the matching
`postgresql-<major>` server package at the same pinned patch level. Both use
`amd64` and `arm64`, matching the `debian:bookworm-slim` runtime base in the
Dockerfile. The exact package URLs, archive hashes and extracted-file hashes
are in `tools/dependencies/clients.json`. Update the tables above in the same commit.
