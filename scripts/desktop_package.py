"""Package a completed Desktop application on Ubuntu."""

import json
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path
from tempfile import TemporaryDirectory

from desktop_build import check_application
from desktop_nsis import compile_installer
from desktop_tools import ARCHES, TOOL_DIRECTORIES

from desktop.clients import ROOT

LINUX_METHODS = {"linux-x64": ("deb", "rpm", "pacman"), "linux-arm64": ("deb", "rpm")}


def package(
    app: Path, *, destination: Path, revision: str | None = None, target: str, method: str
) -> Path:
    is_windows = target == "win32-x64"
    methods = ("windows",) if is_windows else LINUX_METHODS.get(target, ())
    if method not in methods:
        raise ValueError(f"unsupported {method} target {target}")

    metadata = check_application(app, target, revision=revision)
    version = metadata.get("version")
    if not isinstance(version, str) or not re.fullmatch(r"[0-9]+[.][0-9]+[.][0-9]+", version):
        raise ValueError("expected Desktop version X.Y.Z")

    with TemporaryDirectory(dir=destination) as directory:
        root = Path(directory) / "package"
        installed = root / ("app" if is_windows else "opt/databasus")
        shutil.copytree(app, installed)
        launcher = installed / ("electron.exe" if is_windows else "electron")
        launcher.rename(installed / ("Databasus.exe" if is_windows else "databasus-desktop"))
        (installed / "resources/app/package.json").write_text(
            json.dumps({**metadata, "installationMethod": method})
        )

        if is_windows:
            installer = compile_installer(installed, version)
            return installer.replace(destination / f"Databasus-{version}-x64.exe")

        (Path(directory) / "desktop").symlink_to(ROOT / "desktop")
        arch = ARCHES[TOOL_DIRECTORIES[target]]
        packager, suffix = ("archlinux", "pkg.tar.zst") if method == "pacman" else (method, method)
        path = Path(directory) / f"databasus-desktop_{version}_{arch}.{suffix}"
        config = ROOT / "scripts/desktop/nfpm.yaml"
        subprocess.run(
            ["nfpm", "package", "-f", config, "-p", packager, "-t", path],
            cwd=directory,
            env={**os.environ, "PACKAGE_ARCH": arch, "PACKAGE_VERSION": version},
            check=True,
        )
        return path.replace(destination / path.name)


if __name__ == "__main__":
    output = ROOT / "temp/desktop"
    if sys.argv[1:2] == ["release"]:
        if len(sys.argv) != 3:
            raise SystemExit("usage: desktop_package.py release <destination>")
        destination = Path(sys.argv[2])
        if destination.exists():
            shutil.rmtree(destination)
        destination.mkdir(parents=True)
        for target, methods in (("win32-x64", ("windows",)), *LINUX_METHODS.items()):
            for method in methods:
                print(
                    package(output / target, destination=destination, target=target, method=method)
                )
    else:
        method, target = (sys.argv[1], "linux-x64") if len(sys.argv) == 2 else sys.argv[1:]
        print(package(output / target, destination=output, target=target, method=method))
