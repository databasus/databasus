"""Resolve a job's required suites before it receives service credentials or candidate images."""

import json
import os
import platform
from dataclasses import asdict
from pathlib import Path

from testing.test_selection import (
    ROOT,
    Selection,
    get_strings,
    load_backend,
    parse_lifecycle_shard,
    select_groups,
)


def native_platform() -> str:
    machine = platform.machine().lower()
    arch = {"x86_64": "amd64", "aarch64": "arm64"}.get(machine, machine)
    return platform.system().lower() + "/" + arch


def get_identity(revision: str) -> dict[str, str]:
    return {
        "job": os.environ["GITHUB_JOB"],
        "revision": revision,
        "platform": native_platform(),
    }


def get_path() -> Path:
    return Path(os.environ["RUNNER_TEMP"]) / "databasus-ci-tests.json"


def prepare_job(groups: list[str], revision: str) -> None:
    required = os.getenv("REQUIRED_TESTS", "").split()
    identity = get_identity(revision)
    plans = {}
    for group, selection in select_groups(groups, required).items():
        if selection.platform != identity["platform"]:
            raise ValueError("Go target differs from the native runner")
        if not selection.suites and not selection.backend:
            raise ValueError(f"required CI group excluded: {group}")
        for check in required:
            package, test = check.split(":", 1)
            selection.required.append(("databasus-backend/" + package.removeprefix("./"), test))
        plans[group] = asdict(selection)
        print(f"selected {group} on {selection.platform}")
    get_path().write_text(
        json.dumps({"identity": identity, "plans": plans}),
        encoding="utf-8",
    )


def get_job_selection(group: str, revision: str) -> Selection:
    data: object = json.loads(get_path().read_text(encoding="utf-8"))
    if not isinstance(data, dict) or data.get("identity") != get_identity(revision):
        raise ValueError("CI job, platform or revision differs from preflight")
    plans = data.get("plans")
    if not isinstance(plans, dict) or not isinstance(plan := plans.get(group), dict):
        raise ValueError(f"group {group} missing from CI preflight")
    identity = get_identity(revision)
    if plan.get("group") != group or plan.get("platform") != identity["platform"]:
        raise ValueError("selected group or platform differs from preflight")
    selection = Selection(identity["platform"], group=group, suites=get_strings(plan.get("suites")))
    load_backend(selection, plan)
    required = plan.get("required")
    if (
        selection.errors
        or any(not run.pattern.strip() for run in selection.backend)
        or not (selection.backend or selection.suites)
        or not isinstance(required, list)
    ):
        raise ValueError(f"invalid preflight for {group}")
    for check in required:
        package, test = get_strings(check)
        selection.required.append((package, test))
    declarations = [
        ("databasus-backend/" + package.removeprefix("./"), test)
        for check in os.getenv("REQUIRED_TESTS", "").split()
        for package, test in [check.split(":", 1)]
    ]
    groups = json.loads((ROOT / "backend/internal/lib/testplatform/groups.json").read_text())
    if group.startswith("browser-ui-"):
        suite = "browser-ui"
    elif (lifecycle_shard := parse_lifecycle_shard(group)) is not None:
        suite = f"lifecycle-{lifecycle_shard[0]}"
    else:
        suite = group
    is_suite = any(suite in item.get("suites", []) for item in groups)
    if (
        selection.required != declarations
        or selection.suites != ([suite] if is_suite else [])
        or bool(selection.backend) == is_suite
    ):
        raise ValueError(f"invalid preflight for {group}: job requirements differ")
    return selection
