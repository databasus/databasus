# Desktop tool bundles

Prepare the bundles from the checkout root on Ubuntu with the project's pinned Go and Python, binutils (`readelf` and `objdump`), `dpkg-deb` and `patchelf` (tested with 0.18.0). Allow space for several gigabytes of archives. Only the SQLite readers and the verification command are compiled. The builder never runs a package installer or builds an external database tool.

```sh
mise run verify-deps
python3 scripts/desktop_tools.py all
```

Replace `all` with `x64`, `arm` or `windows-x64` for one target. The defaults are `--cache temp/desktop-cache` and `--out temp/desktop-tools`. Each cache key is the SHA256 in the [dependency records](../../tools/dependencies/). Remove a corrupted entry before downloading again. Keep the cache private and outside every published target directory. A missing input requires access to the named vendor. In particular, both Linux builds use the release license texts from the MySQL and MariaDB ZIPs. Windows uses the matching PGDG copyright files for EDB 12 and 13.

The builder stages every requested target before replacing any output. A preparation failure leaves all previous targets in place. If a replacement fails, the builder restores all previous directories. Once every replacement succeeds, a failure writing the completion message has no effect on the bundles or exit status. This covers errors handled by the process. Keep a separate backup for power loss during publication.

## What to copy

Each target has two directories. Copy the contents of `bundle/` beside the backend executable, preserving relative paths and executable bits. Keep `verify/` separately under the tester's control. It contains the Go client checker, the relocation script and the reference SHA256 values and library paths. To check a release, prepare the reference independently from the same checkout and tool versions in another output directory. Never create it by hashing the installation under test.

- `assets/tools/<target>/` contains the logical client tool bundles. The inventory comes from `go -C backend run ./tools/desktopclients linux arm64` or the corresponding OS and architecture. Without arguments the command lists Windows x64.
- Under `postgresql/postgresql-17/`, Windows uses `bin`, `lib` and `share`. Linux keeps the PGDG suffixes `lib/postgresql/17/bin`, `lib/postgresql/17/lib` and `share/postgresql/17` so the server can locate resources after a move. Run `initdb`, `pg_ctl` and `postgres` from the server bin directory. The logical clients, including `psql`, always use the top-level `bin` of their major. Use a separate data directory. Disable JIT for this internal cluster. Only PL/pgSQL and the Snowball dictionary module are included.
- Linux programs resolve the shared `<target>/lib` through relative ELF RUNPATH entries. MySQL 26 searches its own `lib/private` first. MongoDB stays byte-identical to the vendor distribution. Windows uses application-local DLLs. See [system prerequisites](../../assets/tools/README.md#desktop-runtime-requirements).
- `sqlite-reader-binaries/` has both Linux architectures for SSH, even on Windows.
- `licenses/` contains vendor and Go notices and `SOURCES.txt`. Review the [upgrade procedure](../../docs/how-to-upgrade-deps.md#desktop-tool-bundles) before distributing a new version.

## Relocation check

Use an ordinary user on the target with Python 3.9 or newer for the check. Keep the checkout and cache inaccessible, disconnect the network and use a fresh path with spaces. The test only needs loopback. Run from an unrelated directory. For example, copy the candidate to `/tmp/relocated tools` and the trusted reference to `/tmp/check`.

```sh
python3 /tmp/check/relocate.py "/tmp/relocated tools"
```

On Windows use local NTFS directories and x64 Python. The verifier traces DLL load events for each executable during `--version` and compares resolved paths with the local DLLs and the import graph in the reference.

```powershell
python C:\check\relocate.py "C:\relocated tools"
```

The check compares every file with the reference before executing anything. It checks Linux loader paths, runs the backend's version checks and compares both MongoDB tool versions with their independently numbered release. It initializes PostgreSQL with SCRAM authentication, executes a PL/pgSQL block, restarts the server and checks the saved row. Expect 42 clients on either x64 target and 40 on arm64. The readers are checked as files because their eventual execution host is the remote Linux server.
