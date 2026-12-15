"""Install or verify the pinned Windows Desktop clients without consulting PATH for DLLs."""

import argparse
import json
import shutil
import stat
import subprocess
import sys
import urllib.request
from http.client import HTTPMessage
from pathlib import Path, PurePosixPath
from tempfile import TemporaryDirectory
from typing import IO
from urllib.error import HTTPError
from zipfile import ZipFile, ZipInfo

from dependencies.client_bundles import check_url, get_file_sha256
from dependencies.desktop import VISUAL_CPP_BIN, get_bundle_name, get_member, get_required_commands

ROOT = Path(__file__).resolve().parents[1]
PINS = ROOT / "tools/dependencies/windows-clients.txt"
RUNTIME = ("msvcp140.dll", "vcruntime140.dll", "vcruntime140_1.dll")


class ArchiveRedirectHandler(urllib.request.HTTPRedirectHandler):
    def redirect_request(
        self,
        req: urllib.request.Request,
        fp: IO[bytes],
        code: int,
        msg: str,
        headers: HTTPMessage,
        newurl: str,
    ) -> urllib.request.Request | None:
        check_url(newurl, "archive redirect")
        return super().redirect_request(req, fp, code, msg, headers, newurl)


def get_requirements(*platform: str) -> dict[str, list[str]]:
    data: object = json.loads(
        subprocess.check_output(
            ["go", "-C", "backend", "run", "./tools/desktopclients", *platform], cwd=ROOT
        )
    )
    return get_required_commands(data, windows=not platform or platform[0] == "windows")


def get_archive(cache: Path, url: str, checksum: str, *, by_hash: bool = False) -> Path:
    check_url(url)
    archive = cache / (checksum if by_hash else get_member(url.rsplit("/", 1)[1]))
    if archive.is_symlink():
        raise ValueError(f"unsafe cache link {archive}")
    if not archive.exists():
        with TemporaryDirectory(dir=cache) as work:
            download = Path(work) / archive.name
            opener = urllib.request.build_opener(ArchiveRedirectHandler())
            try:
                response = opener.open(url, timeout=120)
            except HTTPError as error:
                # urllib can include the raw Location header in errors raised before redirect_request.
                error.close()
                reason = "redirect rejected" if 300 <= error.code < 400 else "download failed"
                raise ValueError(f"{archive.name}: {reason} (HTTP {error.code})") from None
            except ValueError:
                raise ValueError(f"{archive.name}: invalid archive redirect") from None
            with response, download.open("xb") as target:
                check_url(response.geturl())
                shutil.copyfileobj(response, target)
            verify_checksum(download, checksum)
            download.replace(archive)
    else:
        verify_checksum(archive, checksum)
    return archive


def verify_checksum(archive: Path, checksum: str) -> None:
    if get_file_sha256(archive) != checksum:
        raise ValueError(f"{archive.name}: SHA-256 mismatch")


def get_folders(requirements: dict[str, list[str]]) -> dict[str, str]:
    return {PurePosixPath(folder).parent.name: folder for folder in requirements}


def get_zip_members(source: ZipFile) -> list[ZipInfo]:
    entries = []
    seen: set[str] = set()
    for member in source.infolist():
        path = PurePosixPath(get_member(member.filename))
        if stat.S_ISLNK(member.external_attr >> 16):
            raise ValueError(f"unsafe link {path}")
        if member.is_dir():
            continue
        key = "/".join(part.rstrip(" .").casefold() for part in path.parts[1:])
        if not key or key in seen or any(part != part.rstrip(" .") for part in path.parts):
            raise ValueError(f"unsafe or duplicate destination: {path}")
        seen.add(key)
        entries.append(member)
    return entries


def copy_bundle(archive: Path, directory: Path, commands: list[str]) -> None:
    with ZipFile(archive) as source:
        for member in get_zip_members(source):
            path = PurePosixPath(member.filename)
            relative = path.parts[1:]
            if len(relative) == 2 and relative[0] == "bin":
                if path.name.casefold() in RUNTIME:
                    if not directory.match(str(VISUAL_CPP_BIN)):
                        continue
                    relative = ("bin", path.name.casefold())
                if path.name not in commands and not (
                    path.suffix.lower() == ".dll"
                    and "-debug" not in path.name
                    and path.name != "server.dll"
                ):
                    continue
            elif relative[:2] != ("lib", "private"):
                continue
            target = directory.parent.joinpath(*relative)
            target.parent.mkdir(parents=True, exist_ok=True)
            with source.open(member) as stream, target.open("xb") as output:
                shutil.copyfileobj(stream, output)
    for name in commands:
        if not (directory / name).is_file():
            raise ValueError(f"{archive.name}: missing {name}")


def assemble(cache: Path, target: Path) -> None:
    requirements = get_requirements()
    folders = get_folders(requirements)
    cache.mkdir(parents=True, exist_ok=True)
    for line in PINS.read_text(encoding="utf-8").splitlines():
        if not line or line.startswith("#"):
            continue
        checksum, url = line.split()
        archive = get_archive(cache, url, checksum)
        engine, version, *_ = archive.name.split("-")
        folder = folders[get_bundle_name(engine, version, folders)]
        copy_bundle(archive, target / folder, requirements[folder])
    install_runtime(target, requirements)


def install_runtime(target: Path, requirements: dict[str, list[str]]) -> None:
    runtime = target / VISUAL_CPP_BIN
    for folder, commands in requirements.items():
        directory = target / folder
        for command in commands:
            if not (directory / command).is_file():
                raise ValueError(f"missing client {directory / command}")
        if directory != runtime and not folder.startswith("mongodb/"):
            for name in RUNTIME:
                shutil.copyfile(runtime / name, directory / name)


def verify_bundle(reference: Path, installed: Path) -> None:
    for source in reference.rglob("*"):
        if source.is_file():
            path = installed / source.relative_to(reference)
            if not path.is_file() or path.is_symlink():
                raise ValueError(f"missing client dependency: {path}")
            if get_file_sha256(source) != get_file_sha256(path):
                raise ValueError(f"client dependency differs: {path}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--cache", type=Path, default=ROOT / "temp/windows-archives")
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    destination = ROOT / "assets/tools/windows-x64"
    try:
        with TemporaryDirectory(dir=destination.parent) as work:
            staged = Path(work) / destination.name
            assemble(args.cache, staged)
            if not args.check and not destination.exists():
                staged.rename(destination)
            else:
                verify_bundle(staged, destination)
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        print(error, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
