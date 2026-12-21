"""Build unpacked Desktop applications on Ubuntu."""

import argparse
import json
import subprocess
import sys
from pathlib import Path

from desktop_tools import TOOL_DIRECTORIES

from desktop.clients import ROOT


def get_build_commands(
    target: str | None, private_root: Path | None = None
) -> dict[str, list[str]]:
    targets = list(TOOL_DIRECTORIES) if target is None else [target]
    output = private_root.absolute() if private_root is not None else ROOT / "temp"
    revision = subprocess.check_output(
        ["git", "rev-parse", "--verify", "HEAD"], cwd=ROOT, text=True
    ).strip()

    commands = {
        "modules": ["go", "-C", "backend", "mod", "tidy", "-diff"],
        "tools": [sys.executable, "scripts/desktop_tools.py", str(output), *targets],
    }

    install = ["install", "--frozen-lockfile", "--ignore-scripts"]
    ui = ROOT / "frontend/dist"
    if private_root is None:
        commands["frontend-install"] = ["pnpm", "--dir", "frontend", *install]
    else:
        ui = output / "ui"

    commands["frontend-build"] = ["pnpm", "--dir", "frontend", "build", "--outDir", str(ui)]
    commands["desktop-install"] = ["pnpm", "--dir", "desktop", *install]

    package = {
        "targets": {name: TOOL_DIRECTORIES[name] for name in targets},
        "outputRoot": str(output),
        "uiSource": str(ui),
        "revision": revision,
    }
    commands["package"] = ["node", "desktop/build.js", json.dumps(package)]

    return commands


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__, add_help=False)
    parser.add_argument("target", nargs="?", choices=TOOL_DIRECTORIES)
    arguments = parser.parse_args()

    try:
        for command in get_build_commands(arguments.target).values():
            subprocess.run(command, cwd=ROOT, check=True)
    except (OSError, subprocess.CalledProcessError) as error:
        print(error, file=sys.stderr)
        return 1

    return 0


if __name__ == "__main__":
    sys.exit(main())
