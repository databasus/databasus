import os
import subprocess
from pathlib import Path


def set_paths(tools: Path) -> None:
    common = tools / "lib"

    for binary in tools.rglob("*"):
        if not binary.is_file() or (binary.parent.name != "bin" and ".so" not in binary.name):
            continue

        if binary.parent.name == "bin":
            binary.chmod(0o755)

        if binary.is_relative_to(tools / "mongodb") or binary.parent.name == "private":
            continue

        path = os.path.relpath(common, binary.parent)
        rpath = "$ORIGIN" if path == "." else "$ORIGIN/" + path

        if binary.parent.name == "bin" and (binary.parent.parent / "lib/private").is_dir():
            rpath = "$ORIGIN/../lib/private:" + rpath

        subprocess.run(["patchelf", "--set-rpath", rpath, binary], check=True)
