import hashlib
import os
import re
import shutil
import subprocess
import tarfile
from pathlib import Path

from dependencies.client_bundles import ClientArchive, get_file_sha256
from dependencies.desktop import ARCHES, MYSQL_PRIVATE_LIBRARIES, SERVER, Archive, Desktop

from desktop.inputs import Inputs, extract_deb, extract_tar
from desktop.notices import require_notice

SYSTEM = set(
    """ld-linux-x86-64.so.2 ld-linux-aarch64.so.1 libc.so.6 libgcc_s.so.1 libstdc++.so.6 libpthread.so.0 libm.so.6 libdl.so.2 librt.so.1 libresolv.so.2 libgssapi_krb5.so.2 libpam.so.0 libsystemd.so.0""".split()
)
PG_PREFIX = Path("postgresql") / SERVER
SERVER_BIN = PG_PREFIX / "lib/postgresql/17/bin"
SHARE = PG_PREFIX / "share/postgresql/17"
COMMON = (
    "Apache-2.0",
    "Artistic",
    "BSD",
    "CC0-1.0",
    "GFDL-1.2",
    "GFDL-1.3",
    "GPL-1",
    "GPL-2",
    "GPL-3",
    "LGPL-2",
    "LGPL-2.1",
    "LGPL-3",
    "MPL-1.1",
    "MPL-2.0",
)


def server_resource(name: str) -> bool:
    return "/" not in name or name.startswith(
        ("timezonesets/", "tsearch_data/", "extension/plpgsql", "timezone/")
    )


def install_server(archive: Path, tools: Path, licenses: Path) -> None:
    files = {
        f"usr/{path}": tools / PG_PREFIX / path
        for path in (
            "lib/postgresql/17/bin/postgres",
            "lib/postgresql/17/bin/initdb",
            "lib/postgresql/17/bin/pg_ctl",
            "lib/postgresql/17/lib/plpgsql.so",
            "lib/postgresql/17/lib/dict_snowball.so",
        )
    }
    files["usr/share/doc/postgresql-17/copyright"] = licenses / SERVER / "server-copyright"

    def select(name: str) -> Path | None:
        if name.startswith("usr/share/postgresql/17/") and server_resource(
            name.removeprefix("usr/share/postgresql/17/")
        ):
            return tools / PG_PREFIX / name.removeprefix("usr/")
        return files.get(name)

    extract_deb(archive, select)
    require_notice(licenses / SERVER / "server-copyright")


def install_mongo(archive: Path, client: ClientArchive, licenses: Path) -> None:
    with tarfile.open(archive) as source:
        for file in client.files:
            stream = source.extractfile(file.member)
            if stream is None:
                raise ValueError(file.member)
            with stream:
                checksum = hashlib.sha256()
                while chunk := stream.read(1024 * 1024):
                    checksum.update(chunk)
                if checksum.hexdigest() != file.sha256:
                    raise ValueError(f"vendor mismatch: {file.member}")
        prefix = client.url.split("/")[-1].removesuffix(".tgz")
        extract_tar(
            source,
            {
                f"{prefix}/{name}": licenses / "mongodb" / name
                for name in ("LICENSE.md", "THIRD-PARTY-NOTICES")
            }.get,
        )


def install_runtime(inputs: Inputs, desktop: Desktop, tools: Path) -> None:
    licenses = tools.parents[2] / "licenses"
    triplet = "x86_64-linux-gnu" if inputs.target == "x64" else "aarch64-linux-gnu"
    packages = desktop.runtime[inputs.target]
    for name, package in packages.items():
        archive = inputs.fetch(name, package.archive)
        fields = "--showformat=${Package} ${Version} ${Architecture} ${source:Package}"
        metadata = subprocess.check_output(["dpkg-deb", "-W", fields, archive], text=True)
        if metadata.split() != [
            name,
            package.version,
            ARCHES[inputs.target],
            package.source_package,
        ]:
            raise ValueError(
                f"{inputs.target} {name}: package metadata differs from pin: {metadata}"
            )

        files = {
            f"lib/{triplet}/{member}": tools / "lib" / library
            for library, member in package.files.items()
        }
        if name == "base-files":
            files.update(
                {
                    f"share/common-licenses/{license_name}": licenses
                    / "common-licenses"
                    / license_name
                    for license_name in COMMON
                }
            )
        if package.copyright_owner == name:
            files[f"share/doc/{name}/copyright"] = licenses / name / "copyright"
        extract_deb(
            archive, lambda member, selected=files: selected.get(member.removeprefix("usr/"))
        )
        for path in files.values():
            if not path.is_file():
                raise ValueError(f"{name}: missing {path}")
    for name, package in packages.items():
        if package.copyright_owner != name:
            folder = licenses / name
            folder.mkdir()
            shutil.copyfile(licenses / package.copyright_owner / "copyright", folder / "copyright")


def get_needed(binary: Path) -> list[str]:
    output = subprocess.check_output(
        ["readelf", "-d", binary], text=True, env={**os.environ, "LC_ALL": "C"}
    )
    return re.findall(r"\(NEEDED\).*?\[(.*?)\]", output)


def set_paths(tools: Path) -> dict[str, dict[str, str]]:
    common = tools / "lib"
    dependencies: dict[str, dict[str, str]] = {}
    for binary in tools.rglob("*"):
        if not binary.is_file() or (binary.parent.name != "bin" and ".so" not in binary.name):
            continue
        if binary.parent.name == "bin":
            binary.chmod(0o755)
        relative = binary.relative_to(tools).as_posix()
        is_private = relative.startswith("mysql/mysql-26/")
        is_mongo = relative.startswith("mongodb/")
        directory = tools / "mysql/mysql-26/lib/private" if is_private else common
        if not is_mongo and binary.parent != tools / "mysql/mysql-26/lib/private":
            path = os.path.relpath(directory, binary.parent)
            rpath = "$ORIGIN" if path == "." else "$ORIGIN/" + path
            if is_private:
                rpath += ":$ORIGIN/" + os.path.relpath(common, binary.parent)
            subprocess.run(["patchelf", "--set-rpath", rpath, binary], check=True)
        libraries = {}
        for soname in get_needed(binary):
            if soname in SYSTEM:
                continue
            local = directory / soname if soname in MYSQL_PRIVATE_LIBRARIES else common / soname
            if is_mongo or not local.is_file():
                raise ValueError(f"{relative}: missing library {soname}")
            libraries[soname] = local.relative_to(tools).as_posix()
        dependencies[relative] = libraries
    return dependencies


def install_extras(inputs: Inputs, desktop: Desktop, tools: Path) -> None:
    licenses = tools.parents[2] / "licenses"
    for client in desktop.clients:
        if client.architecture != inputs.target:
            continue
        if client.bundle == SERVER and any(
            file.path.endswith("/pg_waldump") for file in client.files
        ):
            install_server(
                inputs.fetch(SERVER, Archive(client.url, client.sha256)), tools, licenses
            )
        if client.bundle == "mongodb":
            install_mongo(
                inputs.fetch("mongodb", Archive(client.url, client.sha256)), client, licenses
            )


def copy_clients(desktop: Desktop, tools: Path, commands: dict[str, list[str]], root: Path) -> None:
    for client in desktop.clients:
        if client.architecture != tools.name:
            continue
        for file in client.files:
            path = Path(file.path).relative_to(Path("assets/tools") / tools.name)
            if path.name not in commands.get(path.parent.as_posix(), []) and path.parent != Path(
                "mysql/mysql-26/lib/private"
            ):
                continue
            target = tools / path
            target.parent.mkdir(parents=True, exist_ok=True)
            source = root / file.path
            if source.is_symlink() or get_file_sha256(source) != file.sha256:
                raise ValueError(f"{source}: SHA256 mismatch")
            with source.open("rb") as stream, target.open("xb") as output:
                shutil.copyfileobj(stream, output)
            if get_file_sha256(target) != file.sha256:
                raise ValueError(f"copy mismatch {target}")
