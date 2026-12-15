import shutil
import subprocess
import tarfile
from collections.abc import Callable
from contextlib import ExitStack
from dataclasses import dataclass
from http.client import HTTPException
from pathlib import Path
from tempfile import TemporaryFile
from zipfile import ZipFile

from dependencies.desktop import Archive, get_member
from dependencies.desktop_files import MANIFEST
from windows_clients import get_archive, get_zip_members


@dataclass(frozen=True)
class Inputs:
    target: str
    cache: Path

    def fetch(self, component: str, archive: Archive) -> Path:
        try:
            return get_archive(self.cache, archive.url, archive.sha256)
        except HTTPException as error:
            raise ValueError(
                f"{self.target} {component}: download failed ({type(error).__name__})"
            ) from error
        except (OSError, ValueError) as error:
            raise ValueError(f"{self.target} {component}: {error}") from error


type Select = Callable[[str], Path | None]


def extract_tar(source: tarfile.TarFile, select: Select) -> None:
    for member in source:
        if member.name in (".", "./"):
            continue
        name = get_member(member.name.removeprefix("./"))
        if member.isdir():
            continue
        target = select(name)
        if target is None:
            continue
        if not member.isfile():
            raise ValueError(f"unsafe archive link or special file {name}")
        target.parent.mkdir(parents=True, exist_ok=True)
        stream = source.extractfile(member)
        if stream is None:
            raise ValueError(f"unreadable member {name}")
        with stream, target.open("xb") as output:
            shutil.copyfileobj(stream, output)


def extract_deb(archive: Path, select: Select) -> None:
    with TemporaryFile() as contents:
        subprocess.run(["dpkg-deb", "--fsys-tarfile", archive], stdout=contents, check=True)
        contents.seek(0)
        with tarfile.open(fileobj=contents) as source:
            extract_tar(source, select)


def extract_zip(archive: Path, select: Select) -> None:
    with ZipFile(archive) as source:
        for member in get_zip_members(source):
            path = select(member.filename.split("/", 1)[1])
            if path is not None:
                path.parent.mkdir(parents=True, exist_ok=True)
                with source.open(member) as stream, path.open("xb") as output:
                    shutil.copyfileobj(stream, output)


def publish(staging: Path, output: Path, targets: list[str], *, vendor: Path | None = None) -> None:
    destinations = [(staging, output, "verify/manifest.json")]
    if vendor is not None:
        destinations.append((staging / "vendor", vendor, MANIFEST))
    with ExitStack() as rollback:
        for source, parent, marker in destinations:
            parent.mkdir(exist_ok=True)
            for target in targets:
                destination = parent / target
                if destination.is_symlink() or (
                    destination.exists() and not (destination / marker).is_file()
                ):
                    raise ValueError(f"refusing to replace unrelated directory {destination}")
                if destination.exists():
                    old = source / ("previous-" + target)
                    destination.rename(old)
                    rollback.callback(old.rename, destination)
                staged = source / target
                staged.rename(destination)
                rollback.callback(destination.rename, staged)
        rollback.pop_all()
