"""Prepare a Desktop tool bundle and separate relocation checks on Linux."""

import argparse
import json
import os
import shutil
import subprocess
import sys
from contextlib import suppress
from pathlib import Path
from tempfile import TemporaryDirectory
from zipfile import BadZipFile

import windows_clients
from dependencies.client_bundles import verify_client_bundles
from dependencies.desktop import ARCHES, Desktop, get_desktop
from dependencies.desktop_files import record_files, verify_files
from desktop import linux, windows
from desktop.inputs import Inputs, publish
from desktop.inventory import READERS, check_inventory, get_hashes
from desktop.notices import install_notices, install_reader_notices

ROOT = Path(__file__).resolve().parents[1]
VENDOR = ROOT / "assets/desktop"
PLATFORMS = {
    "x64": ("linux", "amd64"),
    "arm": ("linux", "arm64"),
    "windows-x64": ("windows", "amd64"),
}


def build_go(package: str, path: Path, platform: tuple[str, str]) -> None:
    system, arch = platform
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
            "./" + package,
        ],
        cwd=ROOT / "backend",
        env={**os.environ, "CGO_ENABLED": "0", "GOOS": system, "GOARCH": arch},
        check=True,
    )


def stage_vendor(desktop: Desktop, tools: Path, destination: Path) -> None:
    shared = {
        file.path
        for client in desktop.clients
        if client.architecture == tools.name
        for file in client.files
    }
    bundle = tools.parents[2]
    shutil.copytree(bundle / "licenses", destination / "licenses")
    for source in tools.rglob("*"):
        if source.is_file() and source.relative_to(bundle).as_posix() not in shared:
            path = destination / "tools" / source.relative_to(tools)
            path.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(source, path)
            if tools.name in ARCHES and path.parent.name == "bin":
                path.chmod(0o755)
    record_files(ROOT, destination)


def prepare(desktop: Desktop, stage: Path, readers: Path, *, refresh_cache: Path | None) -> None:
    target = stage.name
    platform = PLATFORMS[target]
    commands = windows_clients.get_requirements(*platform)
    root = stage / "bundle"
    tools = root / "assets/tools" / target
    is_windows = target == "windows-x64"
    if refresh_cache is not None:
        if not is_windows:
            linux.copy_clients(desktop, tools, commands, ROOT)
        inputs = Inputs(target, refresh_cache)
        if is_windows:
            libraries = windows.install(inputs, desktop, tools, commands)
        else:
            linux.install_extras(inputs, desktop, tools)
            linux.install_runtime(inputs, desktop, tools)
        install_notices(inputs, desktop, root / "licenses")
        stage_vendor(desktop, tools, stage.parent / "vendor" / target)
    else:
        source = VENDOR / target
        verify_files(ROOT, source)
        shutil.copytree(source / "tools", tools)
        shutil.copytree(source / "licenses", root / "licenses")
        if is_windows:
            libraries = windows.check_imports(tools)
        else:
            linux.copy_clients(desktop, tools, commands, ROOT)
    if not is_windows:
        libraries = linux.set_paths(tools)
    check_inventory(tools, commands)
    shutil.copytree(readers, root, dirs_exist_ok=True)
    hashes = get_hashes(root)
    for reader in READERS:
        windows_clients.verify_checksum(readers / reader, hashes[reader])
    verification = stage / "verify"
    verification.mkdir()
    build_go(
        "tools/desktopclients",
        verification / ("clients.exe" if target == "windows-x64" else "clients"),
        platform,
    )
    shutil.copyfile(ROOT / "scripts/desktop/relocate.py", verification / "relocate.py")
    manifest = {
        "target": target,
        "commands": commands,
        "files": hashes,
        "libraries": libraries,
        "mongo": desktop.releases["mongodb"],
    }
    (verification / "manifest.json").write_text(
        json.dumps(manifest, sort_keys=True, indent=2) + "\n"
    )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("target", choices=[*PLATFORMS, "all"])
    parser.add_argument("--out", type=Path, default=ROOT / "temp/desktop-tools")
    parser.add_argument(
        "--refresh",
        action="store_true",
        help="replace tracked Desktop inputs from pinned vendor archives",
    )
    parser.add_argument("--cache", type=Path, help="archive cache for --refresh")
    args = parser.parse_args()
    if args.cache and not args.refresh:
        parser.error("--cache requires --refresh")
    targets = list(PLATFORMS) if args.target == "all" else [args.target]
    try:
        desktop = get_desktop(ROOT)
        verify_client_bundles(ROOT)
        output = args.out.resolve()
        cache = None
        if VENDOR.is_symlink() or (ROOT / "assets").is_symlink():
            raise ValueError("unsafe Desktop assets directory")
        if args.refresh:
            cache = (args.cache or ROOT / "temp/desktop-cache").resolve()
            for target in PLATFORMS:
                if cache.is_relative_to((output / target).resolve()):
                    raise ValueError(f"cache inside published target {target}: {cache}")
        for path in (output, cache):
            if path is None:
                continue
            if path.is_relative_to(ROOT / "assets"):
                raise ValueError(f"protected assets directory: {path}")
            path.mkdir(parents=True, exist_ok=True)
        with TemporaryDirectory(dir=output) as work:
            scratch = Path(work)
            readers = scratch / "readers"
            for reader, key in READERS.items():
                build_go("cmd/sqlite-reader", readers / reader, ("linux", ARCHES[key]))
            install_reader_notices(ROOT / "backend", readers / "licenses/sqlite-reader")
            for target in targets:
                prepare(desktop, scratch / target, readers, refresh_cache=cache)
            publish(scratch, output, targets, vendor=VENDOR if args.refresh else None)
    except (OSError, ValueError, LookupError, subprocess.SubprocessError, BadZipFile) as error:
        print(f"{args.target}: {error}", file=sys.stderr)
        return 1
    with suppress(OSError):
        for target in targets:
            os.write(
                1, os.fsencode(f"Prepared {output / target}. Target execution still required.\n")
            )
    return 0


if __name__ == "__main__":
    sys.exit(main())
