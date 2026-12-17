# Database clients

Local development, CI and Docker use the Linux binaries in this directory. The [Desktop builder](../../scripts/desktop_tools.py) reuses the Linux clients and takes Windows clients from [assets/desktop](../desktop/).

For exact versions, archive URLs and checksums, see [clients.json](../../tools/dependencies/clients.json) for Linux and [windows-clients.txt](../../tools/dependencies/windows-clients.txt) for Windows. The [update procedure](../../docs/how-to-upgrade-deps.md#database-clients) explains how to verify downloads and replace binaries.

## Layout by platform

Paths below are relative to `assets/tools/<arch>/`. Linux uses `x64` for amd64 and `arm` for arm64. Windows x64 uses `windows-x64` and adds `.exe` to command names.

| Directory | Commands |
| --- | --- |
| `postgresql/postgresql-{12,13,14,15,16,17,18,19}/bin/` | `pg_dump`, `pg_restore`, `psql` |
| `postgresql/postgresql-{17,18,19}/bin/` (Docker only) | `pg_basebackup`, `pg_receivewal`, `pg_combinebackup`, `pg_waldump` |
| `mysql/mysql-{5.7,8.0,8.4,9,26}/bin/` | `mysql`, `mysqldump` |
| `mariadb/mariadb-{10.6,12.3,13.0}/bin/` | `mariadb`, `mariadb-dump` |
| `mongodb/bin/` | `mongodump`, `mongorestore` |

At startup, Databasus runs each required client’s version command, even for unused engines. Docker requires all rows above. Desktop omits the physical PostgreSQL tools. Both omit MySQL 5.7 on arm64.

## Compatibility

- **PostgreSQL** uses one client bundle per major. On Linux, `pg_waldump` comes from the matching `postgresql-<major>` server package. The other tools come from `postgresql-client-<major>`.
- **MySQL** uses one bundle for all 9.x servers and another for all 26.x servers. MySQL 5.7 requires x64. Check the archive record for the fourth version component omitted by `--version`. Existing file hashes describe the committed binaries and cannot prove they match the archive contents.
- **MariaDB** uses 10.6 for servers 5.5 and 10.1, which lack `generation_expression`. The 10.6 packages name the two programs `mysql` and `mysqldump`. Install them as `mariadb` and `mariadb-dump`, respectively. Client 12.3 serves 10.2 through 12.x and client 13.0 serves 13.x.
- **MongoDB** lists server versions 4.2 through 9.0 as compatible with the bundled Database Tools, while Databasus accepts all 9.x releases. MongoDB 4.0 requires an older wire protocol.

## Docker runtime libraries

The [runtime image](../../Dockerfile) uses Debian bookworm slim with glibc 2.36.

| library                             | needed by                                    |
|-------------------------------------|----------------------------------------------|
| `libc`, `libm`, `libgcc_s`, `libstdc++` | everything                                |
| `libssl.so.3`, `libcrypto.so.3`     | MySQL 8.0 to 9 and MariaDB clients, `libpq`   |
| `libz.so.1`, `libzstd.so.1`, `liblz4.so.1` | MariaDB clients, `libpq`               |
| `libncurses.so.6`, `libtinfo.so.6`  | MySQL 8.0+ and MariaDB interactive clients    |
| `libncurses.so.5`, `libtinfo.so.5`  | the MySQL 5.7 interactive client only         |
| `libreadline.so.8`                  | `psql` for PostgreSQL 13 and later, plus 12 on arm64            |
| `libedit.so.2`                      | every `mariadb` interactive client, and `psql` for PostgreSQL 12 on x64 |
| `libpq.so.5`                        | PostgreSQL clients. Use a version at least as new as the newest bundled major |
| `libgssapi_krb5.so.2`               | the MongoDB tools                             |

`postgresql-common` supplies `libedit.so.2` as a dependency. MySQL 26 needs OpenSSL 3.2 symbols that bookworm's OpenSSL 3.0 lacks. Its `$ORIGIN/../lib/private` RUNPATH loads `libssl.so.3` and `libcrypto.so.3` from the same vendor archive.

## Desktop runtime requirements

- **Linux x64 and arm64** require the system glibc loader, glibc, libgcc, libstdc++ with `GLIBCXX_3.4.30`, Kerberos GSSAPI, PAM, libsystemd and system time zone data. Debian 12 provides a baseline. Desktop bundles the [remaining libraries](../../tools/dependencies/desktop.json), including ncurses 5 on x64 only.
- **Windows x64** requires system DLLs and the Universal CRT. Desktop places the Visual C++ runtime DLLs beside the SQL commands. [Native Windows tests](../../docs/testing.md#native-windows-tools) install clients separately.

List required clients with `go -C backend run ./tools/desktopclients linux arm64`. Use `linux amd64` for Linux x64 or omit both arguments for Windows x64. The [Desktop build](../../docs/how-to-upgrade-deps.md#desktop-tool-bundles) is for development and testing only.

Under `assets/tools/<target>/postgresql/postgresql-17/`, clients use `bin/`. The server tools (`initdb`, `pg_ctl`, `postgres`, `pg_resetwal`) share it on Windows and use `lib/postgresql/17/bin/` on Linux. Keep data separate and JIT disabled. Only PL/pgSQL and the Snowball dictionary module are included.
