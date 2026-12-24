"""Translate a change plan or one CI group into native test commands."""

import json
import os
import re
import subprocess
from dataclasses import dataclass, field
from pathlib import Path

from test_plan import DEFAULT_SUITES, FrontendSelector, SuiteSelector, read_plan

ROOT = Path(__file__).resolve().parents[2]
LIFECYCLE_SHARD_PATTERN = re.compile(
    r"^lifecycle-(failures|interruption|isolation)-([0-9]+)-of-([0-9]+)$"
)


def parse_lifecycle_shard(name: str) -> tuple[str, int, int] | None:
    match = LIFECYCLE_SHARD_PATTERN.fullmatch(name)
    if match is None:
        return None

    group, raw_index, raw_count = match.groups()
    index, count = int(raw_index), int(raw_count)
    if (
        raw_index != str(index)
        or raw_count != str(count)
        or index < 1
        or count < 1
        or index > count
    ):
        raise ValueError(f"invalid lifecycle shard {name}")

    return group, index, count


def get_string(record: object, key: str, default: str | None = None) -> str:
    if isinstance(record, dict):
        value = record.get(key, default)
        if isinstance(value, str):
            return value
    raise ValueError(f"invalid inventory field {key}")


@dataclass(frozen=True)
class BackendRun:
    name: str
    packages: tuple[str, ...]
    pattern: str = ""
    is_slow: bool = False
    description: str = ""
    selector: int = 0
    skip: str = ""


@dataclass
class Selection:
    platform: str
    backend: list[BackendRun] = field(default_factory=list)
    suites: list[str] = field(default_factory=list)
    frontend: list[FrontendSelector] = field(default_factory=list)
    exclusions: list[str] = field(default_factory=list)
    errors: list[str] = field(default_factory=list)
    group: str = ""
    is_empty_plan: bool = False
    required: list[tuple[str, str]] = field(default_factory=list)

    def add_suite(self, suites: dict[str, str], name: str) -> None:
        if name not in suites:
            raise ValueError(f"unknown suite {name}")
        reason = suites[name]
        if reason:
            self.exclusions.append(f"{name}: {reason}")
        elif name not in self.suites:
            self.suites.append(name)


def resolve(mode: str, request: object) -> dict[str, object]:
    result = subprocess.run(
        ["go", "-C", "backend", "run", "./tools/testplatform", mode],
        cwd=ROOT,
        input=json.dumps(request),
        text=True,
        capture_output=True,
    )
    if result.returncode:
        raise ValueError(result.stderr.strip())
    document: object = json.loads(result.stdout)
    if not isinstance(document, dict):
        raise ValueError("invalid test plan response")
    return document


def get_strings(value: object) -> list[str]:
    if not isinstance(value, list) or not all(isinstance(item, str) for item in value):
        raise ValueError("invalid test plan list")
    return value


def load_backend(selection: Selection, data: dict[str, object]) -> None:
    selection.exclusions.extend(get_strings(data.get("exclusions")))
    selection.errors.extend(get_strings(data.get("errors")))
    runs = data.get("backend")
    if not isinstance(runs, list):
        raise ValueError("invalid backend plan")
    for run in runs:
        if (
            not isinstance(run, dict)
            or not isinstance(run.get("is_slow"), bool)
            or not isinstance(run.get("selector"), int)
        ):
            raise ValueError("invalid backend run")
        packages = get_strings(run.get("packages"))
        if not packages or any(
            not item.startswith(("./", "databasus-backend/")) for item in packages
        ):
            raise ValueError("invalid backend packages")
        if selection.group == "storage-providers" and [
            item.removeprefix("./").removeprefix("databasus-backend/") for item in packages
        ] != ["internal/modules/storages/internal/providers"]:
            raise ValueError("invalid storage-providers packages")
        name = get_string(run, "name")
        if not re.fullmatch(r"[a-z0-9-]+", name):
            raise ValueError("invalid backend run name")
        selection.backend.append(
            BackendRun(
                name,
                tuple(packages),
                get_string(run, "pattern"),
                run["is_slow"],
                get_string(run, "description"),
                run["selector"],
                get_string(run, "skip", ""),
            )
        )


def get_plans(
    names: list[str], required: list[str], selectors: list[dict[str, object]]
) -> tuple[str, dict[str, str], dict[str, object]]:
    data = resolve(
        "-plan",
        {
            "Names": names,
            "Required": required,
            "Selectors": selectors,
            "Slow": [] if names != [""] and os.getenv("CI") else get_slow_packages(),
        },
    )
    suites = data.get("suites")
    plans = data.get("plans", {})
    if not isinstance(suites, dict) or not isinstance(plans, dict):
        raise ValueError("invalid test plans")
    return (
        get_string(data, "platform"),
        {name: get_string(item, "exclusion", "") for name, item in suites.items()},
        plans,
    )


def check_browser_shard(name: str) -> None:
    frontend = ROOT / "frontend"
    shard = name.removeprefix("browser-ui-").replace("-of-", "/")
    cli = frontend / "node_modules/@playwright/test/cli.js"
    if not cli.exists():
        subprocess.run(["pnpm", "install", "--frozen-lockfile"], cwd=frontend, check=True)
    listing = subprocess.run(
        ["node", str(cli), "test", "--project=ui", "--list", "--reporter=json", "--shard=" + shard],
        cwd=frontend,
        capture_output=True,
        text=True,
    )
    if listing.returncode:
        raise ValueError(f"{name} discovery failed: {listing.stderr or listing.stdout}")
    if not json.loads(listing.stdout).get("suites"):
        raise ValueError(f"test group {name} has no tests")


def select_groups(names: list[str], required: list[str]) -> dict[str, Selection]:
    lifecycle_shards: dict[str, tuple[str, int, int]] = {}
    plan_names: list[str] = []
    for name in names:
        shard = parse_lifecycle_shard(name)
        if shard is not None:
            lifecycle_shards[name] = shard
            plan_names.append(f"lifecycle-{shard[0]}")
        else:
            plan_names.append(name)

    platform, suites, plans = get_plans(plan_names, required, [])
    selections = {}
    for name in names:
        selection = Selection(platform, group=name)
        if name in suites:
            selection.add_suite(suites, name)
        elif re.fullmatch(r"browser-ui-[1-3]-of-3", name):
            selection.add_suite(suites, "browser-ui")
            if selection.suites:
                check_browser_shard(name)
        elif name in lifecycle_shards:
            selection.add_suite(suites, f"lifecycle-{lifecycle_shards[name][0]}")
        elif isinstance(plan := plans.get(name), dict):
            load_backend(selection, plan)
        else:
            raise ValueError(f"unknown group {name}")
        selections[name] = selection
    return selections


def select_group(name: str) -> Selection:
    return select_groups([name], [])[name]


def select_local(change: str | None) -> Selection:
    names: list[str] = []
    frontend: list[FrontendSelector] = []
    requests: list[dict[str, object]] = []
    if change is None:
        for name in (*DEFAULT_SUITES, "frontend"):
            names.append(name)
        requests.append({})
    else:
        if not re.fullmatch("[a-z0-9][a-z0-9-]*", change):
            raise ValueError(f"invalid change name {change}")
        plan = read_plan(ROOT / "openspec/changes" / change)
        for index, selector in enumerate(plan, 1):
            if isinstance(selector, SuiteSelector):
                names.append(selector.name)
            elif isinstance(selector, FrontendSelector):
                names.append("frontend")
                frontend.append(selector)
            else:
                requests.append(
                    {"Index": index, "Path": selector.pattern, "Pattern": selector.run_filter}
                )
    platform, suites, plans = get_plans([""], [], requests)
    selection = Selection(platform, frontend=frontend, is_empty_plan=not names and not requests)
    for name in names:
        selection.add_suite(suites, name)
    if not isinstance(backend := plans.get(""), dict):
        raise ValueError("missing local plan")
    load_backend(selection, backend)
    return selection


def get_slow_packages() -> list[str]:
    return [
        line.replace("databasus-backend/", "./")
        for line in (ROOT / "backend/test-slow-packages.txt")
        .read_text(encoding="utf-8")
        .splitlines()
        if line and not line.startswith("#")
    ]
