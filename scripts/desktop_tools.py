"""Build Desktop tool bundles on Linux."""

import argparse
import os
import shutil
import subprocess
import sys
from contextlib import ExitStack, suppress
from pathlib import Path
from tempfile import TemporaryDirectory

from desktop import linux
from desktop.clients import ROOT, copy_clients, get_requirements

ARCHES = {"x64": "amd64", "arm": "arm64"}
TOOL_DIRECTORIES = {"linux-x64": "x64", "linux-arm64": "arm", "win32-x64": "windows-x64"}
VENDOR = ROOT / "assets/desktop"
READERS = "sqlite-reader-binaries"


def build_reader(path: Path, arch: str) -> None:
    subprocess.run(
        [
            "go",
            "build",
            "-mod=readonly",
            "-trimpath",
            "-ldflags",
            "-s -w",
            "-o",
            path,
            "./cmd/sqlite-reader",
        ],
        cwd=ROOT / "backend",
        env={**os.environ, "CGO_ENABLED": "0", "GOOS": "linux", "GOARCH": arch},
        check=True,
    )


def require_file(path: Path) -> None:
    if not path.is_file():
        raise FileNotFoundError(f"missing Desktop program: {path}")


def check_programs(tools: Path) -> None:
    server = tools / "postgresql/postgresql-17"
    if tools.name == "windows-x64":
        for folder, commands in get_requirements().items():
            for command in commands:
                require_file(tools / folder / command)

        binaries = server / "bin"
        suffix = ".exe"
    else:
        binaries = server / "lib/postgresql/17/bin"
        suffix = ""

    for program in ("initdb", "pg_ctl", "postgres", "pg_resetwal"):
        require_file(binaries / (program + suffix))


def prepare(stage: Path) -> None:
    target = stage.name
    bundle = stage / "bundle"
    tools = bundle / "assets/tools" / target

    shutil.copytree(VENDOR / target / "tools", tools)
    shutil.copytree(stage.parent / READERS, bundle / READERS)

    check_programs(tools)

    if target in ARCHES:
        commands = get_requirements("linux", ARCHES[target])
        copy_clients(ROOT / "assets/tools" / target, commands, tools)
        linux.set_paths(tools)


def publish(staging: Path, directories: tuple[str, ...]) -> None:
    with ExitStack() as rollback:
        for target in directories:
            destination = staging.parent / target
            staged = staging / target
            readers = destination / "bundle" / READERS

            if destination.is_symlink() or (
                destination.exists() and (readers.resolve() != readers or not readers.is_dir())
            ):
                raise ValueError(f"refusing to replace unrelated directory {destination}")

            if destination.exists():
                old = staging / ("previous-" + target)
                destination.rename(old)
                rollback.callback(old.rename, destination)

            staged.rename(destination)
            rollback.callback(destination.rename, staged)

        rollback.pop_all()


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    parser.add_argument("targets", nargs="+", choices=TOOL_DIRECTORIES)
    arguments = parser.parse_args()
    output = arguments.root / "desktop-tools"
    directories = tuple(TOOL_DIRECTORIES[target] for target in arguments.targets)

    try:
        if VENDOR.resolve() != VENDOR or output.resolve() != output:
            raise ValueError("unsafe Desktop assets or output directory")

        output.mkdir(parents=True, exist_ok=True)
        with TemporaryDirectory(dir=output) as work:
            scratch = Path(work)

            for arch in ARCHES.values():
                build_reader(scratch / READERS / f"databasus-sqlite-reader-linux-{arch}", arch)

            for directory in directories:
                prepare(scratch / directory)

            publish(scratch, directories)
    except (OSError, ValueError, LookupError, subprocess.SubprocessError) as error:
        print(f"{', '.join(arguments.targets)}: {error}", file=sys.stderr)
        return 1

    with suppress(OSError):
        for directory in directories:
            os.write(1, os.fsencode(f"Built {output / directory / 'bundle'}\n"))

    return 0


if __name__ == "__main__":
    sys.exit(main())
