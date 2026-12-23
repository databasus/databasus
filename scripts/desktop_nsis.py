"""Compile the offline Windows installer and its removal instructions."""

import subprocess
from pathlib import Path, PureWindowsPath

from desktop_tools import check_programs

from desktop.clients import ROOT


def compile_installer(app: Path, version: str) -> Path:
    check_programs(app / "resources/assets/tools/windows-x64")

    folders, files = [], []
    for path in sorted(app.rglob("*")):
        name = str(PureWindowsPath(path.relative_to(app))).replace("$", "$$")
        entries = folders if path.is_dir() else files
        entries.append(rf'"$INSTDIR\{name}"')

    launcher = r'"$INSTDIR\Databasus.exe"'
    files.remove(launcher)
    instructions = [
        *(f"!insertmacro CheckPath {folder}" for folder in folders),
        "ClearErrors",
        f"Delete {launcher}",
        "IfErrors failed",
        *(f"Delete {file}" for file in files),
        "IfErrors failed",
        *(f"RMDir {folder}" for folder in reversed(folders)),
    ]
    (app.parent / "remove.nsh").write_text("\n".join(instructions))

    command = ["makensis", "-WX", "-NOCD", f"-DVERSION={version}", ROOT / "desktop/setup.nsi"]
    subprocess.run(command, cwd=app.parent, check=True)

    return app.parent / "Databasus-x64.exe"
