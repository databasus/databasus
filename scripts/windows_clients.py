"""Install or verify the pinned Windows Desktop clients without consulting PATH for DLLs."""

import argparse
import hashlib
import json
import shutil
import subprocess
import sys
import urllib.request
from pathlib import Path, PurePosixPath
from tempfile import TemporaryDirectory
from zipfile import ZipFile

ROOT = Path(__file__).resolve().parents[1]
PINS = ROOT / "tools/dependencies/windows-clients.txt"
RUNTIME = ("msvcp140.dll", "vcruntime140.dll", "vcruntime140_1.dll")


def get_requirements() -> dict[str, list[str]]:
    data: object = json.loads(
        subprocess.check_output(["go", "-C", "backend", "run", "./tools/desktopclients"], cwd=ROOT)
    )
    if not isinstance(data, dict) or not data:
        raise ValueError("empty Desktop client inventory")
    result: dict[str, list[str]] = {}
    for folder, commands in data.items():
        if (
            not isinstance(folder, str)
            or not isinstance(commands, list)
            or not all(isinstance(item, str) for item in commands)
        ):
            raise ValueError("invalid Desktop client inventory")
        result[folder] = commands
    return result


def get_archive(cache: Path, url: str, checksum: str) -> Path:
    if not url.startswith("https://"):
        raise ValueError("expected HTTPS archive URL")
    archive = cache / url.rsplit("/", 1)[1]
    if not archive.exists():
        with TemporaryDirectory(dir=cache) as work:
            download = Path(work) / archive.name
            with (
                # The repository pins each URL and SHA-256. The HTTPS check above rejects file URLs.
                # nosemgrep: python.lang.security.audit.dynamic-urllib-use-detected.dynamic-urllib-use-detected
                urllib.request.urlopen(url, timeout=120) as response,
                download.open("xb") as target,
            ):
                shutil.copyfileobj(response, target)
            verify_checksum(download, checksum)
            download.replace(archive)
    else:
        verify_checksum(archive, checksum)
    return archive


def verify_checksum(archive: Path, checksum: str) -> None:
    with archive.open("rb") as source:
        if hashlib.file_digest(source, "sha256").hexdigest() != checksum:
            raise ValueError(f"{archive.name}: SHA-256 mismatch")


def get_folder(archive: Path, requirements: dict[str, list[str]]) -> str:
    engine, version, *_ = archive.name.split("-")
    if engine == "mongodb":
        return "mongodb/bin"
    matches = [
        folder
        for folder in requirements
        if folder.startswith(engine + "/")
        and version.startswith(PurePosixPath(folder).parent.name.removeprefix(engine + "-") + ".")
    ]
    return max(matches, key=len)


def copy_bundle(archive: Path, directory: Path, commands: list[str]) -> None:
    with ZipFile(archive) as source:
        for member in source.infolist():
            if member.is_dir():
                continue
            path = PurePosixPath(member.filename)
            relative = path.parts[1:]
            if any(part in (".", "..") or ":" in part or "\\" in part for part in relative):
                raise ValueError(f"unsafe path in {archive.name}")
            if len(relative) == 2 and relative[0] == "bin":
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
    cache.mkdir(parents=True, exist_ok=True)
    for line in PINS.read_text(encoding="utf-8").splitlines():
        if not line or line.startswith("#"):
            continue
        checksum, url = line.split()
        archive = get_archive(cache, url, checksum)
        folder = get_folder(archive, requirements)
        copy_bundle(archive, target / folder, requirements[folder])
    runtime = target / "mariadb/mariadb-13.0/bin"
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
            with source.open("rb") as original, path.open("rb") as actual:
                if (
                    hashlib.file_digest(original, "sha256").digest()
                    != hashlib.file_digest(actual, "sha256").digest()
                ):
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
