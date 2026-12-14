import json
import subprocess
import sys
from pathlib import Path
from typing import TypedDict
from unittest.mock import patch

import pytest
import supervisor
from compose_project import COMPOSE_FILE, ComposeProject
from owned_process import ProcessTree


class Mount(TypedDict):
    target: str
    read_only: bool


class Service(TypedDict):
    command: list[str]
    user: str
    volumes: list[Mount]
    ports: list[object]


def get_services() -> dict[str, Service]:
    completed = subprocess.run(
        ["docker", "compose", "--file", str(COMPOSE_FILE), "config", "--format", "json"],
        env=ComposeProject("ports-check", "image", "password").get_environment(),
        capture_output=True,
        text=True,
        check=True,
    )
    return json.loads(completed.stdout)["services"]


def test_only_the_browser_publishes_a_port() -> None:
    services = get_services()

    publishing_services = sorted(name for name, service in services.items() if service.get("ports"))

    assert publishing_services == ["browser"]
    browser = services["browser"]
    assert browser["user"] == "pwuser"
    assert browser["command"][:3] == ["node", "/playwright-driver/package/cli.js", "run-server"]
    (driver,) = [mount for mount in browser["volumes"] if mount["target"] == "/playwright-driver"]
    assert driver["read_only"]


@pytest.mark.parametrize(
    "diagnostic",
    [
        'exec: "node": executable file not found in $PATH',
        "Cannot find module '/playwright-driver/package/cli.js'",
    ],
)
def test_failed_browser_start_stops_before_scenarios(
    diagnostic: str, monkeypatch: pytest.MonkeyPatch, capsys: pytest.CaptureFixture[str]
) -> None:
    monkeypatch.setenv("DATABASUS_IMAGE", "candidate:test")
    commands: list[list[str]] = []

    def launch(
        command: list[str], cwd: Path, environment: dict[str, str], *, merge_output: bool
    ) -> ProcessTree:
        commands.append(command)
        script = "pass"
        if "up" in command:
            script = "import sys;sys.exit(" + repr(diagnostic) + ")"
        return ProcessTree(
            [sys.executable, "-c", script], cwd, environment, merge_output=merge_output
        )

    with (
        patch.object(supervisor, "ProcessTree", side_effect=launch),
        patch.object(supervisor, "_ignore_signals"),
        patch.object(supervisor, "write_supervisor_record"),
        patch.object(supervisor, "remove_run_directory"),
        patch.object(supervisor, "sweep_dead_runs"),
        patch.object(supervisor, "list_remaining_resources", return_value=[]),
        patch.object(supervisor, "get_container_log_output", return_value=""),
        patch.object(supervisor, "get_archived_image_id", return_value="fixture"),
        patch.object(
            subprocess, "run", return_value=subprocess.CompletedProcess([], 0, "linux/amd64", "")
        ),
    ):
        status = supervisor.Supervisor().run()
    output = capsys.readouterr().out
    assert status != 0
    assert "E2E start-up failed" in output
    assert diagnostic in output
    assert [command[6] for command in commands if command[:2] == ["docker", "compose"]] == [
        "up",
        "down",
    ]
    assert all("pytest" not in command for command in commands)
