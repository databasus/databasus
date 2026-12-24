"""Stage the installed Windows E2E kit with release baseline and candidate NSIS installers."""

import shutil
import tomllib
from zipfile import ZipFile

from desktop_package import get_upgrade
from release.artifact_download import download_verified_artifact

from desktop.clients import ROOT
from desktop.release_baseline import (
    download_release_asset,
    get_asset_name,
    write_versions,
)


def main() -> None:
    output = ROOT / "temp/desktop"
    kit = output / "windows-e2e"
    if kit.exists():
        shutil.rmtree(kit)

    baseline, versions = get_upgrade(output, "win32-x64")
    candidate_installer = output / get_asset_name(
        "win32-x64", "windows", versions.candidate_version
    )
    if not candidate_installer.is_file():
        raise ValueError(f"missing Windows candidate installer: {candidate_installer}")

    driver = kit / "driver"
    driver.mkdir(parents=True)
    download_release_asset(baseline, "win32-x64", "windows", kit)
    shutil.copy(candidate_installer, kit)
    write_versions(kit, versions)
    shutil.copy(ROOT / "scripts/desktop_e2e_windows.ps1", kit)
    for script in ("installed.mjs", "workspace.mjs", "local-s3.mjs", "orders.sql"):
        shutil.copy(ROOT / "desktop/tests" / script, driver)

    modules = ROOT / "frontend/node_modules/.pnpm"
    playwright = next(modules.glob("playwright-core@*/node_modules/playwright-core"))
    shutil.copytree(playwright, driver / "playwright-core")

    node = tomllib.loads((ROOT / "mise.lock").read_text())["tools"]["node"][0]
    runtime = node["platforms.windows-x64"]
    archive = output / "node.zip"
    download_verified_artifact(runtime["url"], archive, runtime["checksum"].removeprefix("sha256:"))
    with ZipFile(archive) as package:
        (kit / "node.exe").write_bytes(package.read(f"node-v{node['version']}-win-x64/node.exe"))


if __name__ == "__main__":
    main()
