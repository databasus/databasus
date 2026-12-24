"""Build unpacked Desktop applications on Ubuntu."""

import argparse
import json
import subprocess
import sys
from pathlib import Path
from tempfile import TemporaryDirectory

from desktop_tools import TOOL_DIRECTORIES, require_file

from desktop.clients import ROOT


def get_revision() -> str:
    return subprocess.check_output(
        ["git", "rev-parse", "--verify", "HEAD"], cwd=ROOT, text=True
    ).strip()


def get_build_commands(
    targets: list[str], private_root: Path | None = None, *, tools_parent: Path | None = None
) -> dict[str, list[str]]:
    output = private_root.absolute() if private_root is not None else ROOT / "temp"
    tools = (tools_parent or output) / "desktop-tools"
    commands = {
        "modules": ["go", "-C", "backend", "mod", "tidy", "-diff"],
        "tools": [sys.executable, "scripts/desktop_tools.py", str(tools), *targets],
    }

    install = ["install", "--frozen-lockfile", "--ignore-scripts"]
    ui = ROOT / "frontend/dist" if private_root is None else output / "ui"
    if private_root is None:
        commands["frontend-install"] = ["pnpm", "--dir", "frontend", *install]

    commands["frontend-build"] = ["pnpm", "--dir", "frontend", "build", "--outDir", str(ui)]
    commands["desktop-install"] = ["pnpm", "--dir", "desktop", *install]

    package = {
        "targets": {name: TOOL_DIRECTORIES[name] for name in targets},
        "outputRoot": str(output),
        "toolsRoot": str(tools),
        "uiSource": str(ui),
        "revision": get_revision(),
    }
    commands["package"] = ["node", "desktop/build.js", json.dumps(package)]

    return commands


def check_application(app: Path, target: str, *, revision: str | None = None) -> dict[str, object]:
    identity = json.loads((app / "build.json").read_text(encoding="utf-8"))
    required_identity = {"target": target, "revision": revision or get_revision()}
    if not isinstance(identity, dict) or not required_identity.items() <= identity.items():
        raise ValueError(f"expected Desktop build {target} at {required_identity['revision']}")

    application = app / "resources/app"
    metadata = json.loads((application / "package.json").read_text(encoding="utf-8"))
    if not isinstance(metadata, dict) or not isinstance(metadata.get("main"), str):
        raise ValueError("missing Desktop entry point")

    if metadata.get("version") != identity.get("version"):
        raise ValueError("Desktop version differs from build record")

    suffix = ".exe" if target == "win32-x64" else ""
    require_file(app / ("electron" + suffix))
    require_file(application / metadata["main"])
    require_file(app / "resources" / ("databasus" + suffix))

    return metadata


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__, add_help=False)
    parser.add_argument("target", nargs="?", choices=TOOL_DIRECTORIES)
    arguments = parser.parse_args()

    try:
        targets = [arguments.target] if arguments.target else list(TOOL_DIRECTORIES)
        with TemporaryDirectory(prefix="databasus-tools-") as directory:
            for command in get_build_commands(targets, tools_parent=Path(directory)).values():
                subprocess.run(command, cwd=ROOT, check=True)
    except (OSError, subprocess.CalledProcessError) as error:
        print(error, file=sys.stderr)
        return 1

    return 0


if __name__ == "__main__":
    sys.exit(main())
