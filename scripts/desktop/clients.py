import json
import re
import shutil
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def get_required_commands(inventory: object, *, windows: bool = False) -> dict[str, list[str]]:
    if not isinstance(inventory, dict) or not inventory:
        raise ValueError("missing Desktop command inventory")

    commands: dict[str, list[str]] = {}
    pattern = r"[a-z_-]+[.]exe" if windows else r"[a-z_-]+"

    for folder, names in inventory.items():
        if (
            not isinstance(folder, str)
            or not re.fullmatch(r"(?:mongodb|([a-z]+)/\1-[0-9.]+)/bin", folder)
            or not isinstance(names, list)
            or not names
            or not all(isinstance(name, str) and re.fullmatch(pattern, name) for name in names)
            or len(set(names)) != len(names)
        ):
            raise ValueError(f"invalid Desktop commands for {folder}")

        commands[folder] = names

    return commands


def get_requirements(*platform: str) -> dict[str, list[str]]:
    data: object = json.loads(
        subprocess.check_output(
            ["go", "-C", "backend", "run", "./tools/desktopclients", *platform], cwd=ROOT
        )
    )

    return get_required_commands(data, windows=not platform or platform[0] == "windows")


def copy_clients(source: Path, requirements: dict[str, list[str]], target: Path) -> None:
    for folder, commands in requirements.items():
        binaries = source / folder
        destination = target / folder
        destination.mkdir(parents=True)

        for program in commands:
            shutil.copyfile(binaries / program, destination / program)

        if commands[0].endswith(".exe"):
            for library in binaries.glob("*.dll", case_sensitive=False):
                shutil.copyfile(library, destination / library.name)

        private = binaries.parent / "lib/private"
        if private.is_dir():
            shutil.copytree(private, destination.parent / "lib/private")
