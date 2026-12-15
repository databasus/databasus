"""Resolve Desktop inputs from the shared client pins and the Linux runtime records."""

import json
import re
from collections.abc import Callable, Iterable
from dataclasses import dataclass
from pathlib import Path, PurePosixPath

from dependencies.client_bundles import (
    ClientArchive,
    check_url,
    get_client_archives,
    get_sha256,
    get_string,
    unique_fields,
)
from dependencies.desktop_files import verify_files

ARCHES = {"x64": "amd64", "arm": "arm64"}
SERVER = "postgresql-17"
VISUAL_CPP_PROVIDER = "mariadb-13.0"
VISUAL_CPP_BIN = Path("mariadb") / VISUAL_CPP_PROVIDER / "bin"
MYSQL_PRIVATE_LIBRARIES = ("libssl.so.3", "libcrypto.so.3")


@dataclass(frozen=True)
class Archive:
    url: str
    sha256: str


@dataclass(frozen=True)
class License(Archive):
    version: str


@dataclass(frozen=True)
class Runtime:
    archive: Archive
    files: dict[str, str]
    copyright_owner: str
    source_package: str
    source: str
    version: str


@dataclass(frozen=True)
class Desktop:
    clients: tuple[ClientArchive, ...]
    windows: dict[str, Archive]
    releases: dict[str, str]
    windows_notices: dict[str, License]
    runtime: dict[str, dict[str, Runtime]]
    openssl3: dict[str, License]


def get_member(name: str) -> str:
    if (
        not name
        or PurePosixPath(name).is_absolute()
        or ".." in name.split("/")
        or "\\" in name
        or ":" in name
        or name == "."
    ):
        raise ValueError(f"unsafe archive member {name}")
    return name


def get_bundle_name(engine: str, version: str, bundles: Iterable[str]) -> str:
    for bundle in bundles:
        family, _, line = bundle.partition("-")
        if family == engine and (engine == "mongodb" or version.startswith(line + ".")):
            return bundle
    raise ValueError(f"unexpected Windows client {engine} {version}")


def get_windows(
    root: Path, releases: dict[str, str], record_hash: Callable[[str, Archive], None]
) -> dict[str, Archive]:
    archives: dict[str, Archive] = {}
    for number, line in enumerate(
        (root / "tools/dependencies/windows-clients.txt").read_text().splitlines(), 1
    ):
        if not line or line.startswith("#"):
            continue
        sha, url = line.split()
        label = f"windows-clients.txt line {number}"
        check_url(url, f"{label} URL")
        archive = Archive(url, get_sha256({"sha256": sha}, component=label))
        record_hash(label, archive)
        filename = url.split("/")[-1]
        match = re.fullmatch(
            r"(postgresql)-(\d+\.\d+)-\d+-windows-x64-binaries\.zip|(mariadb|mysql)-(\d+\.\d+\.\d+(?:\.\d+)?)-winx64\.zip|(mongodb)-database-tools-windows-x86_64-(\d+\.\d+\.\d+)\.zip",
            filename,
        )
        if not match:
            raise ValueError(f"unexpected Windows client archive {filename}")
        engine, version = [part for part in match.groups() if part]
        key = get_bundle_name(engine, version, releases.keys())
        if key in archives:
            raise ValueError(f"duplicate Windows archive {filename}")
        if releases[key] != version:
            raise ValueError(f"{key}: Windows x64 {version} conflicts with Linux {releases[key]}")
        archives[key] = archive
    if missing := releases.keys() - archives.keys():
        raise ValueError(f"Windows x64 missing {sorted(missing)}")
    return archives


def get_runtime(records: object) -> dict[str, dict[str, Runtime]]:
    if not isinstance(records, dict) or not {"base-files", "libpq5"} <= records.keys():
        raise ValueError("Linux runtime requires base-files and libpq5")
    runtime: dict[str, dict[str, Runtime]] = {key: {} for key in ARCHES}
    for package, record in records.items():
        if not isinstance(record, dict) or not re.fullmatch(r"[a-z0-9][a-z0-9.+-]*", package):
            raise ValueError(f"invalid runtime package {package}")
        name = get_string(record, "source", component=package)
        version = get_string(record, "version", component=package)
        if not re.fullmatch(r"[a-z0-9][a-z0-9.+-]*", name) or not re.fullmatch(
            r"(?:\d+:)?\d[\w.+~-]*", version
        ):
            raise ValueError(f"{package}: invalid source or version")
        repository = record.get("repository", "debian")
        fields = {"repository", "source", "version", "files", "sha256"}
        if repository not in ("debian", "security") or record.keys() - fields:
            raise ValueError(f"{package}: unexpected repository or runtime field")

        if package == "libpq5":
            if name != "postgresql-" + version.partition(".")[0] or "repository" in record:
                raise ValueError("libpq5 requires its matching PostgreSQL source from PGDG")
            directory = source = f"https://apt.postgresql.org/pub/repos/apt/pool/main/p/{name}/"
        else:
            prefix = name[:4] if name.startswith("lib") else name[0]
            pool = "debian-security/pool/updates" if repository == "security" else "debian/pool"
            directory = f"https://deb.debian.org/{pool}/main/{prefix}/{name}/"
            source_version = re.sub(r"\+b[0-9]+$", "", version)
            source = f"https://snapshot.debian.org/package/{name}/{source_version}/"

        members = record.get("files")
        if not isinstance(members, list) or not members and package != "base-files":
            raise ValueError(f"{package}: missing libraries")
        files: dict[str, str] = {}
        for member in members:
            match = (
                re.fullmatch(r"(lib[\w.+-]+\.so\.\d+)(?:\.\d+)*", member)
                if isinstance(member, str)
                else None
            )
            if not match or match[1] in files:
                raise ValueError(f"{package}: invalid or duplicate library")
            files[match[1]] = member

        hashes = record.get("sha256")
        arches = {"amd64"} if package in {"libncurses5", "libtinfo5"} else set(ARCHES.values())
        if not isinstance(hashes, dict) or set(hashes) != arches:
            raise ValueError(f"{package}: expected Linux {sorted(arches)}")
        owner = package.replace("libncurses", "libtinfo")
        for key, arch in ARCHES.items():
            if arch in arches:
                url = f"{directory}{package}_{version.split(':')[-1]}_{arch}.deb"
                archive = Archive(url, get_sha256(hashes, arch, component=package))
                runtime[key][package] = Runtime(archive, files, owner, name, source, version)

    for packages in runtime.values():
        for package, pin in packages.items():
            if (
                pin.copyright_owner not in packages
                or pin.source != packages[pin.copyright_owner].source
            ):
                raise ValueError(
                    f"{package} and {pin.copyright_owner} require matching copyright sources"
                )
    return runtime


def get_upstream_version(client: ClientArchive) -> str:
    engine, _, line = client.bundle.partition("-")
    if engine == "postgresql" and client.build_family == "pgdg-debian12":
        pattern = r"(\d+\.\d+)-\d+\.pgdg12\+\d+"
    elif engine == "mariadb" and client.build_family in {"debian12", "ubuntu2204"}:
        distribution = "deb12" if client.build_family == "debian12" else "ubu2204"
        pattern = rf"1:(\d+\.\d+\.\d+)\+maria~{distribution}"
    elif engine == "mysql":
        pattern = r"(\d+\.\d+\.\d+(?:\.\d+)?)"
    elif engine == "mongodb":
        pattern = r"(\d+\.\d+\.\d+)"
    else:
        raise ValueError(f"{client.bundle}: unsupported build family {client.build_family}")
    match = re.fullmatch(pattern, client.version)
    if not match or (line and not match[1].startswith(line + ".")):
        raise ValueError(f"unexpected Linux version for {client.bundle}: {client.version}")
    return match[1]


def get_required_commands(inventory: object, *, windows: bool = False) -> dict[str, list[str]]:
    if not isinstance(inventory, dict) or not inventory:
        raise ValueError("missing Desktop command inventory")
    commands: dict[str, list[str]] = {}
    pattern = r"[a-z_-]+[.]exe" if windows else r"[a-z_-]+"
    for folder, names in inventory.items():
        if (
            not isinstance(folder, str)
            or not re.fullmatch(r"(?:mongodb|([a-z]+)/\1-[0-9.]+)/bin", folder)
            or not isinstance(names, list)
            or not names
            or not all(isinstance(name, str) and re.fullmatch(pattern, name) for name in names)
            or len(set(names)) != len(names)
        ):
            raise ValueError(f"invalid Desktop commands for {folder}")
        commands[folder] = names
    return commands


def get_license(name: str, record: object) -> License:
    if not isinstance(record, dict):
        raise ValueError(f"{name}: missing license pin")
    version = get_string(record, "version", component=name)
    if name == "visual-cpp":
        url = get_string(record, "url", component=name)
        check_url(url, "Visual C++ runtime terms URL")
        if not re.fullmatch(
            r"https://visualstudio\.microsoft\.com/wp-content/uploads/\d{4}/\d{2}/Visual-C-Runtime-2015-2022-License-[0-9-]+\.docx",
            url,
        ):
            raise ValueError("unexpected Visual C++ license")
        pattern = r"\d+\.\d+\.\d+\.\d+"
    else:
        pattern, path = {
            "openssl-1.1.1": (r"OpenSSL_1_1_1[a-z]+", f"openssl/openssl/{version}/LICENSE"),
            "winpthreads": (
                r"v\d+\.\d+\.\d+",
                f"mingw-w64/mingw-w64/{version}/mingw-w64-libraries/winpthreads/COPYING",
            ),
        }[name]
        url = "https://raw.githubusercontent.com/" + path
    if not re.fullmatch(pattern, version):
        raise ValueError(f"{name}: unexpected license version")
    return License(url, get_sha256(record, component=name), version)


def get_desktop(root: Path) -> Desktop:
    record = json.loads(
        (root / "tools/dependencies/desktop.json").read_text(), object_pairs_hook=unique_fields
    )
    clients = get_client_archives(root)
    releases: dict[str, str] = {}
    builds: dict[str, ClientArchive] = {}
    executables: set[str] = set()
    libraries: set[str] = set()
    by_url: dict[str, tuple[str, str]] = {}
    versions: dict[str, tuple[str, str]] = {}

    def record_hash(label: str, archive: Archive) -> None:
        digest, first = by_url.setdefault(archive.url, (archive.sha256, label))
        if digest != archive.sha256:
            raise ValueError(
                f"conflicting SHA256 for {first} and {label}: {archive.url.rsplit('/', 1)[-1]}"
            )

    for number, client in enumerate(clients, 1):
        label = f"clients.json #{number} {client.bundle} Linux {client.architecture}"
        check_url(client.url, label + " url")
        record_hash(label, Archive(client.url, client.sha256))
        version, first_label = versions.setdefault(client.url, (client.version, label))
        if version != client.version:
            raise ValueError(
                f"{client.url.rsplit('/', 1)[-1]}: {first_label} {version} conflicts with {label} {client.version}"
            )

    for client in clients:
        first = builds.setdefault(client.bundle, client)
        if (first.version, first.build_family) != (client.version, client.build_family):
            raise ValueError(
                f"{client.bundle}: Linux {first.architecture} {first.version} ({first.build_family}) "
                f"conflicts with Linux {client.architecture} {client.version} ({client.build_family})"
            )
        if client.architecture == "arm" and client.bundle == "mysql-5.7":
            raise ValueError("mysql-5.7: unsupported on Linux arm64")
        releases[client.bundle] = get_upstream_version(client)
        filename = client.url.rsplit("/", 1)[-1]
        version = client.version.split(":")[-1]
        arch = ARCHES[client.architecture]
        if client.bundle.startswith("mysql-"):
            cpu = "x86_64" if arch == "amd64" else "aarch64"
            suffix = f"-{version}-{client.build_family}-{cpu}.tar"
            endings = (suffix + ".xz", suffix + ".gz")
        elif client.bundle == "mongodb":
            cpu = "x86_64" if arch == "amd64" else "arm64"
            endings = (f"-{client.build_family}-{cpu}-{version}.tgz",)
        else:
            endings = (f"_{version}_{arch}.deb",)
        if client.bundle.startswith("postgresql-"):
            package = (
                client.bundle
                if any(file.path.endswith("/pg_waldump") for file in client.files)
                else client.bundle.replace("postgresql-", "postgresql-client-")
            )
            if filename != package + endings[0]:
                raise ValueError(
                    f"{client.bundle} Linux {arch}: expected {package}{endings[0]}, found {filename}"
                )
        elif not filename.endswith(endings):
            raise ValueError(
                f"{client.bundle} Linux {arch}: archive {filename} does not match {version} for {arch}"
            )
        for file in client.files:
            if file.mode == 0o755:
                executables.add(file.path)
            else:
                libraries.add(file.path)
    commands = get_required_commands(record.get("commands"))
    for folder, names in commands.items():
        directory = PurePosixPath(folder).parent
        bundle = directory.name
        for key, arch in ARCHES.items():
            if key == "arm" and bundle == "mysql-5.7":
                continue
            for command in names:
                path = f"assets/tools/{key}/{folder}/{command}"
                if path not in executables:
                    raise ValueError(f"{bundle} Linux {arch}: missing logical command {path}")
            if bundle == "mysql-26":
                for library in MYSQL_PRIVATE_LIBRARIES:
                    path = f"assets/tools/{key}/{directory}/lib/private/{library}"
                    if path not in libraries:
                        raise ValueError(f"{bundle} Linux {arch}: missing private library {path}")
    for key, arch in ARCHES.items():
        if f"assets/tools/{key}/postgresql/{SERVER}/bin/pg_waldump" not in executables:
            raise ValueError(f"{SERVER}: missing Linux server for {arch}")
    if extra := releases.keys() - {PurePosixPath(folder).parent.name for folder in commands}:
        raise ValueError(f"Desktop command inventory is missing {sorted(extra)}")
    runtime = get_runtime(record["runtime"])
    newest = max(
        (key for key in releases if key.startswith("postgresql-")),
        key=lambda key: int(key.split("-")[1]),
    )
    for packages in runtime.values():
        if packages["libpq5"].version.split("-")[0] != releases[newest]:
            raise ValueError("libpq5 and newest PostgreSQL release disagree")
    windows = get_windows(root, releases, record_hash)
    notices = {
        name: get_license(name, record["windows_notices"][name])
        for name in ("openssl-1.1.1", "winpthreads", "visual-cpp")
    }
    for name, archive in notices.items():
        record_hash(f"Windows {name}", archive)
    for target, packages in runtime.items():
        for name, package in packages.items():
            record_hash(f"Linux {target} {name}", package.archive)
    pins = record["openssl3"]
    if not isinstance(pins, dict) or not pins:
        raise ValueError("missing OpenSSL 3 licenses")
    openssl3 = {}
    for version in pins:
        if not re.fullmatch(r"3\.\d+\.\d+", version):
            raise ValueError("unexpected OpenSSL 3 license version")
        url = f"https://raw.githubusercontent.com/openssl/openssl/openssl-{version}/LICENSE.txt"
        openssl3[version] = License(url, get_sha256(pins, version, component="OpenSSL"), version)
        record_hash(f"OpenSSL {version}", openssl3[version])
    return Desktop(clients, windows, releases, notices, runtime, openssl3)


def verify_desktop(root: Path) -> None:
    get_desktop(root)
    for target in (*ARCHES, "windows-x64"):
        verify_files(root, root / "assets/desktop" / target)
