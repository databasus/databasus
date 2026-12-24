"""Package a completed Desktop application on Ubuntu."""

import json
import os
import shutil
import subprocess
import sys
from pathlib import Path
from tempfile import TemporaryDirectory

from desktop_build import check_application, get_revision
from desktop_nsis import compile_installer
from desktop_tools import ARCHES, TOOL_DIRECTORIES

from desktop.clients import ROOT
from desktop.release_baseline import (
    PackageVersions,
    ReleaseBaseline,
    get_asset_name,
    get_candidate_version,
    load_or_discover_baseline,
)


def get_upgrade(
    output: Path, target: str, app: Path | None = None
) -> tuple[ReleaseBaseline, PackageVersions]:
    baseline = load_or_discover_baseline(output)
    revision = get_revision()
    if revision == baseline.revision:
        raise ValueError("the candidate must differ from the baseline release")

    metadata = check_application(app or output / target, target, revision=revision)
    version = get_candidate_version(baseline.version, release=str(metadata["version"]))
    return baseline, PackageVersions(baseline.version, baseline.revision, version, revision)


def package(
    app: Path, *, destination: Path, revision: str | None = None, target: str, method: str
) -> Path:
    metadata = check_application(app, target, revision=revision)
    version = metadata.get("version")
    if not isinstance(version, str):
        raise ValueError("expected Desktop version X.Y.Z")
    filename = get_asset_name(target, method, version)
    is_windows = target == "win32-x64"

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
            return installer.replace(destination / filename)

        (Path(directory) / "desktop").symlink_to(ROOT / "desktop")
        arch = ARCHES[TOOL_DIRECTORIES[target]]
        packager = "archlinux" if method == "pacman" else method
        path = Path(directory) / filename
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
    method, target = (sys.argv[1], "linux-x64") if len(sys.argv) == 2 else sys.argv[1:]
    print(package(output / target, destination=output, target=target, method=method))
