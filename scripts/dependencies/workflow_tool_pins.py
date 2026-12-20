import re
import tomllib
from pathlib import Path


def verify_workflow_tool_pins(root: Path) -> None:
    configuration = tomllib.loads((root / "mise.toml").read_text())
    tools = configuration["tools"]
    allowed = set(tools)
    task_tools = (task.get("tools", {}) for task in configuration.get("tasks", {}).values())
    for group in (tools, *task_tools):
        allowed.update(f"{name}@{version}" for name, version in group.items())

    for workflow in sorted((root / ".github/workflows").glob("*.y*ml")):
        lines = workflow.read_text().splitlines()
        for number, line in enumerate(lines, 1):
            key, _, value = line.partition(":")
            if key.strip().strip("'\"") != "install_args":
                continue

            location = f"{workflow.name}:{number}"
            arguments = re.fullmatch(r"""(['"]?)([\w:@./+ -]+)\1(?:[ \t]+#.*)?""", value.strip())
            if not arguments or not arguments[2].strip() or has_continuation(lines, number):
                raise ValueError(f"{location}: use a static single-line install_args list")

            for tool in arguments[2].split():
                if tool not in allowed:
                    raise ValueError(f"{location}: {tool}: missing exact mise tool declaration")


def has_continuation(lines: list[str], number: int) -> bool:
    line = lines[number - 1]
    for following in lines[number:]:
        if following.strip() and not following.lstrip().startswith("#"):
            return len(following) - len(following.lstrip()) > len(line) - len(line.lstrip())

    return False
