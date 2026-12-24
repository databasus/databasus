"""Prepare native and installed Desktop checks without concurrent dependency writes."""

import ctypes
import os
import shutil
import subprocess
import sys
import time
from pathlib import Path

from ci.ci_selection import native_platform
from desktop_build import check_application, get_build_commands
from test_plan import DESKTOP_SESSION_GNOME_SUITE, DISTRIBUTIONS

from desktop.release_baseline import (
    discover_release_baseline,
    get_candidate_version,
    read_versions,
    write_baseline,
)
from testing.test_execution import Execution
from testing.test_selection import ROOT

JOURNEY = "scripts/desktop_e2e_linux.py"
GNOME_SESSION = "scripts/desktop_session_gnome.py"
TARGETS = {"linux/amd64": "linux-x64", "linux/arm64": "linux-arm64", "windows/amd64": "win32-x64"}


def get_application(execution: Execution, directory: Path, version: str = "") -> Path:
    target = TARGETS[native_platform()]
    supplied = os.getenv("DATABASUS_DESKTOP_APP")

    if supplied is None:
        if sys.platform == "win32" or os.getenv("CI") or os.getenv("GITHUB_ACTIONS") == "true":
            raise ValueError("missing DATABASUS_DESKTOP_APP")

        for step, command in get_build_commands([target], directory).items():
            if not execution.run(
                "desktop-build-" + step,
                command,
                environment={"VITE_APP_VERSION": version} if version else None,
            ):
                raise ValueError(f"Desktop build failed at {step}")

        return directory / "desktop" / target

    app = Path(supplied)

    if not app.is_absolute():
        raise ValueError("DATABASUS_DESKTOP_APP must be an absolute path")

    app = app.resolve(strict=True)
    metadata = check_application(app, target)
    if version and metadata.get("version") != version:
        raise ValueError(f"expected Desktop version {version}")

    if sys.platform == "win32" and not execution.run(
        "desktop-install",
        ["pnpm", "--dir", "desktop", "install", "--frozen-lockfile", "--ignore-scripts"],
    ):
        raise ValueError("Desktop dependency installation failed")

    return app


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
    bwrap = ["bwrap", "--unshare-pid", "--unshare-ipc", "--die-with-parent"]
    bwrap.extend(["--dev-bind", "/", "/", "--proc", "/proc"])
    bwrap.extend(["--tmpfs", "/dev/shm"])

    # Host root appears unmapped in the user namespace. Give profiles a trusted parent.
    bwrap.extend(["--tmpfs", "/tmp", "--setenv", "TMPDIR", "/tmp"])
    for path in (ROOT, app):
        if path.is_relative_to("/tmp"):
            bwrap.extend(["--bind", str(path), str(path)])

    restriction = Path("/proc/sys/kernel/apparmor_restrict_unprivileged_userns")

    if restriction.exists() and restriction.read_text().strip() == "1":
        profile = ["aa-exec", "-p", "playwright-chromium", "--"]
        subprocess.run([*profile, "true"], check=True, capture_output=True)
        bwrap = [*profile, *bwrap]

    # Container-backed CI runners can deny pivot_root inside bwrap; fall back to Xvfb directly.
    if subprocess.run([*bwrap, "--", "true"], capture_output=True).returncode != 0:
        return ["xvfb-run", "-a"]

    return [*bwrap, "--", "xvfb-run", "-a"]


def run_desktop_suites(execution: Execution, suites: list[str]) -> None:
    methods = sorted({DISTRIBUTIONS[name].method for name in suites if name in DISTRIBUTIONS})
    has_gnome_session = DESKTOP_SESSION_GNOME_SUITE in suites
    app = None
    if (methods or has_gnome_session) and not os.getenv("DATABASUS_DESKTOP_PACKAGES"):
        if os.getenv("CI") or os.getenv("GITHUB_ACTIONS") == "true":
            raise ValueError("missing DATABASUS_DESKTOP_PACKAGES")

        baseline = discover_release_baseline()
        write_baseline(execution.directory, baseline)
        candidate_version = get_candidate_version(baseline.version)
        app = get_application(execution, execution.directory / "candidate", candidate_version)

    if "desktop" in suites:
        run_desktop(execution, "desktop", app)

    if app:
        if methods:
            command = [sys.executable, JOURNEY, "package", str(execution.directory), str(app)]
            if not execution.run(
                "desktop-packages", [*command, TARGETS[native_platform()], *methods]
            ):
                return
        if has_gnome_session and "deb" not in methods:
            command = [sys.executable, GNOME_SESSION, "package", str(execution.directory), str(app)]
            if not execution.run("desktop-package-deb", command):
                return

    for suite in suites:
        if (
            suite in DISTRIBUTIONS or suite == DESKTOP_SESSION_GNOME_SUITE
        ) and not execution.stopping.is_set():
            run_desktop(execution, suite)


def run_desktop(execution: Execution, suite: str, app: Path | None = None) -> None:
    directory = execution.directory / suite
    run_id = f"{execution.run_id}-{suite}"
    started = time.monotonic()
    try:
        directory.mkdir(mode=0o700)

        if suite in DISTRIBUTIONS:
            method = DISTRIBUTIONS[suite].method
            arch = native_platform().split("/")[1]
            root = Path(os.getenv("DATABASUS_DESKTOP_PACKAGES") or execution.directory)
            pair = root.resolve() / f"{method}-{arch}"
            versions = read_versions(pair)
            args = [sys.executable, "-u", JOURNEY, str(directory), str(pair)]

            env = dict(TMPDIR=str(directory), PYTHONPATH=str(ROOT), DATABASUS_TEST_RUN_ID=run_id)

            execution.report(
                f"{suite} {arch} {method} {versions.baseline_version} -> {versions.candidate_version}"
            )
            execution.marker.touch()
            execution.run(suite, ["xvfb-run", "-a", *args], environment=env)
            return

        if suite == DESKTOP_SESSION_GNOME_SUITE:
            root = Path(os.getenv("DATABASUS_DESKTOP_PACKAGES") or execution.directory)
            deb_directory = root.resolve() / "deb-amd64"
            versions = read_versions(deb_directory)
            args = [
                sys.executable,
                "-u",
                GNOME_SESSION,
                str(directory),
                str(deb_directory),
            ]
            env = dict(TMPDIR=str(directory), PYTHONPATH=str(ROOT), DATABASUS_TEST_RUN_ID=run_id)
            execution.report(f"{suite} amd64 deb {versions.candidate_version}")
            execution.marker.touch()
            execution.run(suite, args, environment=env)
            return

        check_host()
        app = app or get_application(execution, directory)
        prefix = get_linux_command(app) if sys.platform == "linux" else []
    except (OSError, ValueError, subprocess.SubprocessError) as error:
        execution.fail(f"Desktop preparation failed in {time.monotonic() - started:.2f}s: {error}")
        names = "desktop desktop-offline" if suite == "desktop" else suite
        execution.report(f"not started: {names}", is_error=True)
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
            if (
                suite in DISTRIBUTIONS or suite == DESKTOP_SESSION_GNOME_SUITE
            ) and not execution.clean_docker(run_id):
                raise ValueError(f"Desktop cleanup failed for {suite}")

            execution.remove_directory(directory)
        except OSError as error:
            raise ValueError(f"Desktop cleanup failed for {suite}: {error}") from error
        else:
            execution.report(f"Desktop cleanup passed in {time.monotonic() - started:.2f}s")
