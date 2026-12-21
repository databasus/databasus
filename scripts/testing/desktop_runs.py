"""Run both native Desktop checks against one unpacked application."""

import ctypes
import json
import os
import shutil
import subprocess
import sys
import time
from pathlib import Path

from ci.ci_selection import native_platform
from desktop_build import get_build_commands
from desktop_tools import require_file

from testing.test_execution import Execution
from testing.test_selection import ROOT

TARGETS = {"linux/amd64": "linux-x64", "linux/arm64": "linux-arm64", "windows/amd64": "win32-x64"}


def get_application(execution: Execution, directory: Path) -> Path:
    target = TARGETS[native_platform()]
    supplied = os.getenv("DATABASUS_DESKTOP_APP")

    if supplied is None:
        if sys.platform == "win32" or os.getenv("CI") or os.getenv("GITHUB_ACTIONS") == "true":
            raise ValueError("missing DATABASUS_DESKTOP_APP")

        for step, command in get_build_commands(target, directory).items():
            if not execution.run("desktop-build-" + step, command):
                raise ValueError(f"Desktop build failed at {step}")

        return directory / "desktop" / target

    app = Path(supplied)

    if not app.is_absolute():
        raise ValueError("DATABASUS_DESKTOP_APP must be an absolute path")

    app = app.resolve(strict=True)
    check_application(app, target)

    if sys.platform == "win32" and not execution.run(
        "desktop-install",
        ["pnpm", "--dir", "desktop", "install", "--frozen-lockfile", "--ignore-scripts"],
    ):
        raise ValueError("Desktop dependency installation failed")

    return app


def check_application(app: Path, target: str) -> None:
    identity = json.loads((app / "build.json").read_text(encoding="utf-8"))
    revision = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()

    if (
        not isinstance(identity, dict)
        or identity.get("target") != target
        or identity.get("revision") != revision
    ):
        raise ValueError(f"expected Desktop build {target} at {revision}")

    suffix = ".exe" if sys.platform == "win32" else ""
    require_file(app / ("electron" + suffix))
    require_file(app / "resources/app/src/main.cjs")
    require_file(app / "resources" / ("databasus" + suffix))


def check_host() -> None:
    if sys.platform == "win32":
        if ctypes.windll.shell32.IsUserAnAdmin():
            raise ValueError("Desktop tests require a non-elevated session")
        return

    if os.geteuid() == 0:
        raise ValueError("Desktop tests require an ordinary user")

    for tool in ("bwrap", "xvfb-run", "Xvfb", "xauth"):
        if not shutil.which(tool):
            raise ValueError(f"missing {tool} for Desktop")


def get_linux_command(app: Path) -> list[str]:
    # Containerized PostgreSQL can share our UID but deny inspection of its working directory.
    command = ["bwrap", "--unshare-pid", "--unshare-ipc", "--die-with-parent"]
    command.extend(["--dev-bind", "/", "/", "--proc", "/proc"])
    command.extend(["--tmpfs", "/dev/shm"])

    # Host root appears unmapped in the user namespace. Give profiles a trusted parent.
    command.extend(["--tmpfs", "/tmp", "--setenv", "TMPDIR", "/tmp"])
    for path in (ROOT, app):
        if path.is_relative_to("/tmp"):
            command.extend(["--bind", str(path), str(path)])

    command.extend(["--", "xvfb-run", "-a"])

    restriction = Path("/proc/sys/kernel/apparmor_restrict_unprivileged_userns")

    if restriction.exists() and restriction.read_text().strip() == "1":
        profile = ["aa-exec", "-p", "playwright-chromium", "--"]
        subprocess.run([*profile, "true"], check=True, capture_output=True)

        return [*profile, *command]

    return command


def run_desktop(execution: Execution) -> None:
    directory = execution.directory / "desktop"
    started = time.monotonic()
    try:
        directory.mkdir(mode=0o700)
        check_host()
        app = get_application(execution, directory)
        prefix = get_linux_command(app) if sys.platform == "linux" else []
    except (OSError, ValueError, subprocess.SubprocessError) as error:
        execution.fail(f"Desktop preparation failed in {time.monotonic() - started:.2f}s: {error}")
        execution.report("not started: desktop desktop-offline", is_error=True)
    else:
        execution.report(f"Desktop prepared in {time.monotonic() - started:.2f}s: {app}")

        environment = dict.fromkeys(("TMP", "TEMP", "TMPDIR", "LOCALAPPDATA"), str(directory))
        environment["DATABASUS_DESKTOP_APP"] = str(app)
        if sys.platform == "linux" and os.getenv("DATABASUS_DESKTOP_APP"):
            # pnpm otherwise installs packaging tools implicitly before running either script.
            environment["pnpm_config_verify_deps_before_run"] = "false"

        for name, script in (("desktop", "test"), ("desktop-offline", "test:offline")):
            if execution.stopping.is_set():
                execution.report(f"not started: {name}", is_error=True)
                continue

            execution.run(
                name, [*prefix, "pnpm", "--dir", "desktop", script], environment=environment
            )
    finally:
        started = time.monotonic()
        try:
            execution.remove_directory(directory)
        except OSError as error:
            execution.fail(f"Desktop cleanup failed in {time.monotonic() - started:.2f}s: {error}")
        else:
            execution.report(f"Desktop cleanup passed in {time.monotonic() - started:.2f}s")
