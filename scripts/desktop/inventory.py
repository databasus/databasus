import os
import struct
from pathlib import Path

from dependencies.client_bundles import get_file_sha256

from desktop.linux import PG_PREFIX, SERVER_BIN, SHARE

INITDB_RESOURCES = (
    "postgres.bki",
    "postgresql.conf.sample",
    "pg_hba.conf.sample",
    "pg_ident.conf.sample",
    "system_constraints.sql",
    "system_functions.sql",
    "system_views.sql",
    "information_schema.sql",
    "snowball_create.sql",
    "sql_features.txt",
    "extension/plpgsql.control",
    "extension/plpgsql--1.0.sql",
    "timezonesets/Default",
    "tsearch_data/danish.stop",
    "tsearch_data/dutch.stop",
    "tsearch_data/english.stop",
    "tsearch_data/finnish.stop",
    "tsearch_data/french.stop",
    "tsearch_data/german.stop",
    "tsearch_data/hungarian.stop",
    "tsearch_data/italian.stop",
    "tsearch_data/nepali.stop",
    "tsearch_data/norwegian.stop",
    "tsearch_data/portuguese.stop",
    "tsearch_data/russian.stop",
    "tsearch_data/spanish.stop",
    "tsearch_data/swedish.stop",
    "tsearch_data/turkish.stop",
)

READERS = {
    f"sqlite-reader-binaries/databasus-sqlite-reader-linux-{arch}": key
    for arch, key in (("amd64", "x64"), ("arm64", "arm"))
}


def check_machine(path: Path, target: str) -> None:
    with path.open("rb") as stream:
        header = stream.read(64)
        if target == "windows-x64":
            if header.startswith(b"MZ") and len(header) == 64:
                stream.seek(struct.unpack_from("<I", header, 60)[0])
                if stream.read(6) == b"PE\0\0d\x86":
                    return
        elif header[:6] == b"\x7fELF\x02\x01" and header[18:20] == (
            b"\xb7\0" if target == "arm" else b">\0"
        ):
            return
    raise ValueError(f"{path}: wrong executable format or architecture for {target}")


def check_inventory(tools: Path, commands: dict[str, list[str]]) -> None:
    windows = tools.name == "windows-x64"
    server = PG_PREFIX / "bin" if windows else SERVER_BIN
    share = PG_PREFIX / "share" if windows else SHARE
    suffix = ".exe" if windows else ""
    programs = {Path(folder) / name for folder, names in commands.items() for name in names}
    programs.update(server / (name + suffix) for name in ("postgres", "pg_ctl", "initdb"))
    for path in programs:
        if not (tools / path).is_file():
            raise ValueError(f"missing command {path}")
    for path in (
        *(share / name for name in INITDB_RESOURCES),
        *((share / "timezone/UTC", share / "timezone/Etc/UTC") if windows else ()),
        *(
            server.parent / "lib" / (name + (".dll" if windows else ".so"))
            for name in ("plpgsql", "dict_snowball")
        ),
    ):
        if not (tools / path).is_file() or not (tools / path).stat().st_size:
            raise ValueError(f"missing PostgreSQL resource {path}")
    for path in tools.rglob("*"):
        if not path.is_file():
            continue
        relative = path.relative_to(tools)
        if relative in programs:
            if not windows and not os.access(path, os.X_OK):
                raise ValueError(f"not executable: {path}")
        elif path.suffix.lower() != ".dll" and ".so" not in path.name:
            if (
                path.parent.name == "bin"
                or path.suffix.lower() == ".exe"
                or os.access(path, os.X_OK)
                or path.name in {"pg_waldump", "pg_basebackup", "pg_combinebackup", "pg_receivewal"}
            ):
                raise ValueError(f"unexpected command {path}")
            continue
        check_machine(path, tools.name)


def get_hashes(root: Path) -> dict[str, str]:
    for reader, target in READERS.items():
        check_machine(root / reader, target)
        if not os.access(root / reader, os.X_OK):
            raise ValueError(f"not executable: {reader}")
    return {
        path.relative_to(root).as_posix(): get_file_sha256(path)
        for path in sorted(root.rglob("*"))
        if path.is_file()
    }
