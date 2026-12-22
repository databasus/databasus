"""Stage the installed Windows test alongside its existing NSIS package."""

import shutil
import tomllib
from zipfile import ZipFile

from release.artifact_download import download_verified_artifact

from desktop.clients import ROOT

output = ROOT / "temp/desktop"
kit = output / "windows-e2e"
if kit.exists():
    shutil.rmtree(kit)

driver = kit / "driver"
driver.mkdir(parents=True)
shutil.copy(output / "Databasus-0.0.2-x64.exe", kit)
shutil.copy(ROOT / "scripts/desktop_e2e_windows.ps1", kit)
for script in ("installed.mjs", "windows.mjs", "workspace.mjs", "backend-cluster.js"):
    shutil.copy(ROOT / "desktop/tests" / script, driver)

modules = ROOT / "frontend/node_modules/.pnpm"
playwright = next(modules.glob("playwright-core@*/node_modules/playwright-core"))
shutil.copytree(playwright, driver / "playwright-core")
app = output / "win32-x64/resources/app"
for folder in ("src", "node_modules"):
    shutil.copytree(app / folder, kit / folder)

node = tomllib.loads((ROOT / "mise.lock").read_text())["tools"]["node"][0]
runtime = node["platforms.windows-x64"]
archive = output / "node.zip"
download_verified_artifact(runtime["url"], archive, runtime["checksum"].removeprefix("sha256:"))
with ZipFile(archive) as package:
    (kit / "node.exe").write_bytes(package.read(f"node-v{node['version']}-win-x64/node.exe"))
