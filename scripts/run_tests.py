"""Run an OpenSpec selection, an individual group or the platform's full local test set."""

import argparse
import io
import os
import re
import signal
import subprocess
import sys
import tempfile
import time
import uuid
from concurrent.futures import Future, ThreadPoolExecutor, wait
from pathlib import Path

from ci.ci_selection import get_job_selection, native_platform, prepare_job
from test_plan import DESKTOP_SESSION_GNOME_SUITE, DISTRIBUTIONS, TestPlanError, read_plan
from testing.backend_runs import run_backend
from testing.desktop_runs import run_desktop_suites
from testing.frontend_runs import run_frontend
from testing.test_execution import Execution, machine_lock
from testing.test_selection import (
    ROOT,
    Selection,
    parse_lifecycle_shard,
    select_group,
    select_local,
)


def run_interface(execution: Execution, selection: Selection) -> None:
    if not execution.run(
        "frontend-install", ["pnpm", "--dir", "frontend", "install", "--frozen-lockfile"]
    ):
        if "desktop" in selection.suites:
            execution.report("not started: desktop desktop-offline", is_error=True)

        for suite in execution.required_output:
            execution.report(f"not started: {suite}", is_error=True)

        return

    with ThreadPoolExecutor() as pool:
        pending = []
        if {"desktop", DESKTOP_SESSION_GNOME_SUITE, *DISTRIBUTIONS}.intersection(selection.suites):
            pending.append(pool.submit(run_desktop_suites, execution, selection.suites))

        if "browser-ui" in selection.suites:
            command = ["pnpm", "--dir", "frontend", "test:browser", "--project=ui"]
            if selection.group.startswith("browser-ui-"):
                command.append(
                    "--shard=" + selection.group.removeprefix("browser-ui-").replace("-of-", "/")
                )
            pending.append(pool.submit(execution.run, "browser-ui", command))

        if "frontend" in selection.suites:
            run_frontend(execution, selection.frontend)

        for task in pending:
            task.result()


def prepare_image(execution: Execution) -> str:
    if image := os.environ.get("DATABASUS_IMAGE"):
        execution.report("  image-build skipped")
        return image
    if os.environ.get("CI"):
        execution.fail("missing DATABASUS_IMAGE for CI")
        return ""
    tag = "databasus-test-run:" + execution.run_id
    execution.built_image = tag
    execution.marker.touch()
    if not execution.run(
        "image-build",
        ["docker", "build", "--iidfile", str(execution.image_id_file), "--tag", tag, str(ROOT)],
    ):
        return ""
    return tag


def run_scripts(execution: Execution) -> None:
    if execution.run("script-dependencies", ["uv", "sync", "--locked", "--project", "e2e/browser"]):
        execution.run(
            "scripts",
            [sys.executable, "-m", "unittest", "discover", "-s", "scripts", "-p", "*_test.py"],
        )


def build_selected_image(execution: Execution, names: list[str]) -> str:
    image = ""
    if any(name in {"upgrade", "e2e-browser"} or name.startswith("filesystem-") for name in names):
        image = prepare_image(execution)
        if not image:
            missing = [name for name in ("upgrade", "e2e-browser") if name in names]
            missing.extend(name for name in names if name.startswith("filesystem-"))
            execution.report("not started: " + " ".join(missing), is_error=True)
    return image


def run_upgrade(execution: Execution, image_task: Future[str]) -> None:
    if image := image_task.result():
        execution.run(
            "upgrade",
            ["mise", "run", "backend:test-upgrade"],
            environment={"DATABASUS_IMAGE": image},
        )


def wait_for_result[T](task: Future[T]) -> T:
    # Python runs signal handlers on the main thread even when a worker receives the signal.
    while not task.done():
        wait([task], timeout=0.1)

    return task.result()


def run_suites(execution: Execution, selection: Selection) -> None:
    names = selection.suites
    independent = {
        "agent-test": ["mise", "run", "agent:test"],
        "agent-e2e-podman": ["mise", "run", "agent:e2e-podman"],
        "review-hooks": [
            "pnpm",
            "--dir",
            ".opencode/plugins/review-gate",
            "test",
        ],
        "e2e-unit": ["mise", "run", "e2e:unit"],
    }
    lifecycle = ["mise", "run", "e2e:lifecycle"]
    # Each live browser project needs its own nested Docker daemon and PostgreSQL image.
    browser_limit = 2 if selection.platform == "windows/amd64" else 8
    with ThreadPoolExecutor() as pool, ThreadPoolExecutor(max_workers=browser_limit) as browsers:
        pending = []
        if selection.backend:
            pending.append(pool.submit(run_backend, execution, selection))
        if {
            "frontend",
            "browser-ui",
            "desktop",
            DESKTOP_SESSION_GNOME_SUITE,
            *DISTRIBUTIONS,
        }.intersection(names):
            pending.append(pool.submit(run_interface, execution, selection))
        for name, arguments in independent.items():
            if name in names:
                pending.append(pool.submit(execution.run, name, arguments))
        if "scripts" in names:
            pending.append(pool.submit(run_scripts, execution))
        has_lifecycle = "lifecycle" in names
        if (
            os.environ.get("CI")
            and any(
                name.startswith("lifecycle") and name != "lifecycle-interruption-checks"
                for name in names
            )
            and not os.getenv("DATABASUS_IMAGE")
        ):
            execution.fail("missing DATABASUS_IMAGE for lifecycle checks in CI")
            has_lifecycle = False
            names = [
                name
                for name in names
                if not name.startswith("lifecycle-") or name == "lifecycle-interruption-checks"
            ]
        crashed = (
            pool.submit(
                execution.run, "lifecycle-crashed-runs", [*lifecycle, "--only-crashed-run-probes"]
            )
            if has_lifecycle
            else None
        )
        image_task = pool.submit(build_selected_image, execution, names)
        if "upgrade" in names:
            pending.append(pool.submit(run_upgrade, execution, image_task))
        if crashed:
            wait_for_result(crashed)
        if "lifecycle-interruption-checks" in names:
            execution.run(
                "lifecycle-interruption-checks",
                [
                    "uv",
                    "run",
                    "--locked",
                    "--project",
                    "e2e/browser",
                    "pytest",
                    "e2e/browser/lifecycle_interruption",
                ],
                environment={"PYTHONDONTWRITEBYTECODE": "1", "UV_PYTHON_PREFERENCE": "only-system"},
            )
        if has_lifecycle:
            for index in range(1, 8):
                pending.append(
                    browsers.submit(
                        execution.run,
                        f"lifecycle-{index}-of-7",
                        [*lifecycle, "--without-crashed-run-probes", "--shard", f"{index}/7"],
                    )
                )
        image = wait_for_result(image_task)
        if "e2e-browser" in names and image:
            pending.append(
                browsers.submit(
                    execution.run,
                    "e2e-browser",
                    ["mise", "run", "e2e:browser"],
                    environment={"DATABASUS_IMAGE": image},
                )
            )
        for name in names:
            if name in {"lifecycle-failures", "lifecycle-interruption", "lifecycle-isolation"}:
                lifecycle_command = [*lifecycle, name.removeprefix("lifecycle-")]
                label = name
                if (lifecycle_shard := parse_lifecycle_shard(selection.group)) is not None:
                    shard_group, shard_index, shard_count = lifecycle_shard
                    if name == f"lifecycle-{shard_group}":
                        label = selection.group
                        lifecycle_command.extend(["--shard", f"{shard_index}/{shard_count}"])
                execution.run(label, lifecycle_command)
            if name.startswith("filesystem-") and image:
                execution.marker.touch()
                execution.storage_environment = {
                    "CASE_GROUP": name.removeprefix("filesystem-"),
                    "CASE": "",
                    "DATABASUS_IMAGE": image,
                    "DATABASUS_STORAGE_RUN_ID": execution.run_id,
                    "DATABASUS_STORAGE_ROOT": "/tmp/databasus-storage-test." + execution.run_id,
                }
                execution.run(
                    name,
                    ["mise", "run", "test-filesystem"],
                    environment=execution.storage_environment,
                )
        for future in pending:
            wait_for_result(future)


def report_revision(execution: Execution) -> str:
    revision = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
    dirty = bool(subprocess.check_output(["git", "status", "--porcelain"], cwd=ROOT))
    execution.report(
        f"platform {native_platform()} revision {revision} local changes {dirty} run {execution.run_id}"
    )
    return revision


def run(execution: Execution, change: str | None, group: str | None) -> int:
    started = time.monotonic()
    try:
        revision = report_revision(execution)
        if group and os.getenv("GITHUB_ACTIONS") == "true":
            selection = get_job_selection(group, revision)
        else:
            selection = select_group(group) if group is not None else select_local(change)
        if selection.platform != native_platform():
            raise ValueError(
                f"Go target {selection.platform} differs from native platform {native_platform()}"
            )
        for exclusion in selection.exclusions:
            execution.report("excluded " + exclusion)
        for error in selection.errors:
            execution.fail(error)
        if selection.is_empty_plan:
            execution.report("empty plan (none)")
        elif not selection.backend and not selection.suites:
            if selection.exclusions:
                execution.report("no applicable tests on this platform, executed 0 tests")
                if os.getenv("CI") and group:
                    execution.fail(f"required CI group excluded: {group}")
            elif not selection.errors:
                execution.fail("selection matched no tests")
        else:
            for suite in DISTRIBUTIONS.keys() & set(selection.suites):
                execution.required_output[suite] = {"Verified upgraded", "Verified recovered"}
            if DESKTOP_SESSION_GNOME_SUITE in selection.suites:
                execution.required_output[DESKTOP_SESSION_GNOME_SUITE] = {"Verified gnome-session"}

            run_suites(execution, selection)
            for suite, missing in execution.required_output.items():
                if missing:
                    execution.fail(f"{suite}: incomplete recovery")
    except (OSError, ValueError, TestPlanError, subprocess.SubprocessError) as error:
        execution.fail(f"preparation failed: {error}")
    finally:
        execution.clean_up()
    if execution.stopping.is_set():
        execution.fail("run interrupted")
    execution.report(f"total {time.monotonic() - started:.2f}s, {len(execution.failures)} failures")
    execution.report(f"total: {round(time.monotonic() - started)}s")
    return execution.interrupt_status or int(bool(execution.failures))


def main() -> int:
    if isinstance(sys.stdout, io.TextIOWrapper):
        sys.stdout.reconfigure(errors="backslashreplace")

    parser = argparse.ArgumentParser(description=__doc__)
    source = parser.add_mutually_exclusive_group()
    source.add_argument("--change")
    source.add_argument("--prepare-job", nargs="+")
    source.add_argument("--group")
    source.add_argument("--mise-group", action="store_true")
    source.add_argument("--mise-change", action="store_true")
    arguments = parser.parse_args()
    if arguments.prepare_job:
        if path_value := os.getenv("DURATIONS_FILE"):
            Path(path_value).write_text("", encoding="utf-8")
        try:
            revision = subprocess.check_output(
                ["git", "rev-parse", "HEAD"], cwd=ROOT, text=True
            ).strip()
            prepare_job(arguments.prepare_job, revision)
        except (ValueError, OSError, subprocess.SubprocessError) as error:
            print(f"CI selection failed: {error}", file=sys.stderr)
            return 1
        return 0
    if arguments.mise_change:
        arguments.change = os.environ["usage_change"]
    group = os.environ["usage_group"] if arguments.mise_group else arguments.group
    run_id = uuid.uuid4().hex
    path = ROOT / "temp" / f"test-{run_id}.log"
    path.parent.mkdir(exist_ok=True)
    print(f"log: {path}", flush=True)
    with tempfile.TemporaryDirectory() as work, path.open("x", encoding="utf-8") as log:
        execution = Execution(Path(work), log, run_id)
        if arguments.change is not None:
            try:
                if not re.fullmatch("[a-z0-9][a-z0-9-]*", arguments.change):
                    raise TestPlanError(f"no OpenSpec change is named `{arguments.change}`")
                if not read_plan(ROOT / "openspec/changes" / arguments.change):
                    report_revision(execution)
                    execution.report(f"the test plan of {arguments.change} selects no tests (none)")
                    execution.report("total 0.00s, 0 failures")
                    return 0
            except TestPlanError as error:
                report_revision(execution)
                execution.fail(f"{error}, no test ran")
                execution.report("total 0.00s, 1 failures")
                return 1
        for interrupt in (signal.SIGINT, signal.SIGTERM):
            signal.signal(interrupt, execution.interrupt)
        if sys.platform == "win32":
            signal.signal(signal.SIGBREAK, execution.interrupt)
        with machine_lock():
            return run(execution, arguments.change, group)


if __name__ == "__main__":
    sys.exit(main())
