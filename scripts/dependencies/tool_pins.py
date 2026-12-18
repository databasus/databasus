import re
import tomllib
from pathlib import Path

from read_mise_bootstrap import get_bootstrap

PLATFORMS = ("linux-x64", "linux-arm64")
DIGEST = r"sha256:[a-f0-9]{64}"


def verify_tool_pins(root: Path) -> None:
    get_bootstrap(root)

    configuration = tomllib.loads((root / "mise.toml").read_text())
    locks = tomllib.loads((root / "mise.lock").read_text())["tools"]
    tools = configuration["tools"]
    if "pnpm" not in tools or configuration.get("tool_alias", {}).get("pnpm") != "github:pnpm/pnpm":
        raise ValueError("pnpm requires the github:pnpm/pnpm backend alias")

    declarations = list(tools.items())
    for task in configuration.get("tasks", {}).values():
        declarations.extend(task.get("tools", {}).items())

    for name, version in declarations:
        if not isinstance(version, str) or not re.fullmatch(r"v?\d+\.\d+\.\d+", version):
            raise ValueError(f"{name}: development tool requires an exact version")

        records = [record for record in locks.get(name, []) if record.get("version") == version]
        if len(records) != 1:
            raise ValueError(f"{name}@{version}: missing native tool lock")

        record = records[0]
        backend_alias = configuration.get("tool_alias", {}).get(name)
        if isinstance(backend_alias, str) and record.get("backend") != backend_alias:
            raise ValueError(f"{name}@{version}: configured alias and locked backend disagree")

        sidecar = record.get("aube") or record.get("uv")
        if sidecar is not None:
            directory = root / sidecar["path"]
            manifest, lock = (
                ("package.json", "aube-lock.yaml")
                if "aube" in record
                else ("pyproject.toml", "uv.lock")
            )
            if not directory.resolve().is_relative_to((root / ".mise/locks").resolve()) or not all(
                (directory / name).is_file() for name in (manifest, lock)
            ):
                raise ValueError(f"{name}@{version}: missing native lock sidecar")
        else:
            for platform in PLATFORMS:
                platform_record = record.get("platforms." + platform, {})
                if not re.fullmatch(DIGEST, platform_record.get("checksum", "")):
                    raise ValueError(f"{name}@{version}: missing {platform} checksum")
                if not isinstance(platform_record.get("url"), str) or not platform_record["url"]:
                    raise ValueError(f"{name}@{version}: missing {platform} download URL")
