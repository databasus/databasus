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
TARGETS = ("windows-x64", *ARCHES)
VENDOR = ROOT / "assets/desktop"
OUTPUT = ROOT / "temp/desktop-tools"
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


def prepare(stage: Path) -> None:
    target = stage.name
    bundle = stage / "bundle"
    tools = bundle / "assets/tools" / target

    shutil.copytree(VENDOR / target / "tools", tools)
    shutil.copytree(stage.parent / READERS, bundle / READERS)

    if target in ARCHES:
        commands = get_requirements("linux", ARCHES[target])
        copy_clients(ROOT / "assets/tools" / target, commands, tools)
        linux.set_paths(tools)


def publish(staging: Path) -> None:
    with ExitStack() as rollback:
        for target in TARGETS:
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
    argparse.ArgumentParser(description=__doc__).parse_args()

    try:
        if VENDOR.resolve() != VENDOR or OUTPUT.resolve() != OUTPUT:
            raise ValueError("unsafe Desktop assets or output directory")

        OUTPUT.mkdir(parents=True, exist_ok=True)
        with TemporaryDirectory(dir=OUTPUT) as work:
            scratch = Path(work)

            for arch in ARCHES.values():
                build_reader(scratch / READERS / f"databasus-sqlite-reader-linux-{arch}", arch)

            for target in TARGETS:
                prepare(scratch / target)

            publish(scratch)
    except (OSError, ValueError, LookupError, subprocess.SubprocessError) as error:
        print(error, file=sys.stderr)
        return 1

    with suppress(OSError):
        for target in TARGETS:
            os.write(1, os.fsencode(f"Built {OUTPUT / target / 'bundle'}\n"))

    return 0


if __name__ == "__main__":
    sys.exit(main())
