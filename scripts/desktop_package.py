"""Package a completed Desktop application on Ubuntu."""

import json
import re
import shutil
import subprocess
import sys
from pathlib import Path
from tempfile import TemporaryDirectory

from desktop_build import check_application
from desktop_nsis import compile_installer

from desktop.clients import ROOT


def package(
    app: Path, *, destination: Path, revision: str | None = None, target: str = "linux-x64"
) -> Path:
    metadata = check_application(app, target, revision=revision)
    version = metadata.get("version")
    if not isinstance(version, str) or not re.fullmatch(r"[0-9]+[.][0-9]+[.][0-9]+", version):
        raise ValueError("expected Desktop version X.Y.Z")

    is_windows = target == "win32-x64"
    with TemporaryDirectory(dir=destination) as directory:
        root = Path(directory) / "package"
        installed = root / ("app" if is_windows else "opt/databasus")
        shutil.copytree(app, installed)
        launcher = installed / ("electron.exe" if is_windows else "electron")
        launcher.rename(installed / ("Databasus.exe" if is_windows else "databasus-desktop"))
        (installed / "resources/app/package.json").write_text(
            json.dumps({**metadata, "installationMethod": "windows" if is_windows else "deb"})
        )

        if is_windows:
            installer = compile_installer(installed, version)
            return installer.replace(destination / f"Databasus-{version}-x64.exe")

        (root / "DEBIAN").mkdir()
        (root / "DEBIAN/control").write_text(f"""Package: databasus-desktop
Version: {version}
Architecture: amd64
Maintainer: Databasus <support@databasus.com>
Depends: libc6, libgcc-s1, libstdc++6 (>= 12), libgssapi-krb5-2, libpam0g, libsystemd0, tzdata, util-linux,
 libgtk-3-0, libnss3, libasound2, libgbm1, libx11-xcb1, libcups2, libxkbcommon0, libudev1, libnotify4, fonts-dejavu-core
Description: Databasus Desktop database backup and recovery
""")
        menu = root / "usr/share/applications/databasus.desktop"
        menu.parent.mkdir(parents=True)
        menu.write_text("""[Desktop Entry]
Type=Application
Name=Databasus
Exec=/opt/databasus/databasus-desktop
Icon=/opt/databasus/resources/icon.png
Categories=Utility;
""")

        deb = destination / f"databasus-desktop_{version}_amd64.deb"
        temporary = root.with_suffix(".deb")
        subprocess.run(
            ["dpkg-deb", "--root-owner-group", "-Zzstd", "-z1", "--build", root, temporary],
            check=True,
        )
        return temporary.replace(deb)


if __name__ == "__main__":
    output = ROOT / "temp/desktop"
    target = sys.argv[1]
    print(package(output / target, destination=output, target=target))
