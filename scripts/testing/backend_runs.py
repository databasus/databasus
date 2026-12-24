import io
import os
import subprocess
from concurrent.futures import ThreadPoolExecutor
from dataclasses import replace
from pathlib import Path

from go_test_report import GoTestReport

from testing.test_database import START_DATABASE, needs_database_start, wait_for_database
from testing.test_execution import Execution
from testing.test_selection import ROOT, BackendRun, Selection, resolve


def get_go_arguments(run: BackendRun, group: str) -> list[str]:
    arguments = ["go", "-C", "backend", "test", "-json", "-count=1"]
    if os.environ.get("CI"):
        arguments.append("-race")
    if group and os.environ.get("CI"):
        packages, parallel = (2, 2) if os.name == "nt" else (8, 2)
        if group == "storage-providers":
            packages, parallel = 1, 1
        elif group.startswith("cnpg"):
            parallel = 4
        elif group == "physical" or group.startswith("physical-"):
            # Each package runs PostgreSQL containers alongside its race-instrumented test binary.
            packages = 2
        elif group.startswith("other-"):
            # Other shards mix container-heavy engine and server packages; cap package fan-out to
            # avoid saturating CI runners under -race.
            packages = min(packages, 4)
        arguments.extend(
            [f"-p={packages}", f"-parallel={parallel}", "-failfast", "-timeout", "35m"]
        )
    elif os.name == "nt":
        # Docker's Linux VM shares the host with the native Go and frontend workers.
        packages = 2 if run.is_slow else 3
        parallel = 2
        arguments.extend(
            [f"-p={packages}", f"-parallel={parallel}", "-timeout", "60m" if run.is_slow else "15m"]
        )
    elif run.is_slow:
        arguments.extend(["-p=3", "-parallel=8", "-timeout", "60m"])
    else:
        arguments.extend(["-p=16", "-timeout", "15m"])
    if run.skip:
        arguments.extend(["-skip", run.skip])
    if run.pattern:
        arguments.extend(["-run", run.pattern])
    return [*arguments, *run.packages]


def needs_database(packages: list[str]) -> bool:
    dependencies = subprocess.check_output(
        ["go", "-C", "backend", "list", "-deps", "-test", "-f", "{{.ImportPath}}", *packages],
        cwd=ROOT,
        text=True,
    ).splitlines()
    return "databasus-backend/internal/lib/testdb" in dependencies


def run_backend(execution: Execution, selection: Selection) -> None:
    packages = sorted({package for run in selection.backend for package in run.packages})
    try:
        needs_db = needs_database(packages)
    except subprocess.CalledProcessError:
        valid = set()
        needs_db = False
        for package in packages:
            try:
                needs_db |= needs_database([package])
                valid.add(package)
            except subprocess.CalledProcessError as error:
                execution.fail(f"backend dependency discovery failed for {package}: {error}")
        selection.backend = [
            replace(run, packages=tuple(pkg for pkg in run.packages if pkg in valid))
            for run in selection.backend
            if valid.intersection(run.packages)
        ]
    except OSError as error:
        execution.fail(f"backend dependency discovery failed: {error}")
        return
    if selection.group and os.getenv("DURATIONS_FILE"):
        Path(os.environ["DURATIONS_FILE"]).write_text("")
    request = execution.directory / "database-request"
    if needs_db:
        execution.database_request = request
    results: dict[int, list[tuple[BackendRun, GoTestReport]]] = {}
    with ThreadPoolExecutor(max_workers=2) as pool:
        queues = [
            pool.submit(run_queue, execution, selection, is_slow) for is_slow in (True, False)
        ]
        while needs_db and not all(queue.done() for queue in queues):
            if execution.stopping.wait(0.05):
                break
            if request.exists():
                execution.marker.touch()
                ready = False
                try:
                    if not needs_database_start() or execution.run("database", START_DATABASE):
                        ready = wait_for_database(execution.stopping)
                finally:
                    request.with_suffix(".ready" if ready else ".failed").touch()
                break
        for queue in queues:
            for run, report in queue.result():
                results.setdefault(run.selector, []).append((run, report))
    for key in selection.required:
        if not any(
            report.outcomes[key].action == "pass"
            for batches in results.values()
            for _, report in batches
            if key in report.outcomes
        ):
            execution.fail(f"required CI check did not pass: {key[0]} {key[1]}")
    filters = {
        str(index): {
            "Pattern": batches[0][0].pattern,
            "Names": [test for _, report in batches for _, test in report.outcomes],
        }
        for index, batches in results.items()
        if batches[0][0].pattern and not selection.group
    }
    matches = resolve("-filters", filters) if filters else {}
    is_excluded = bool(results)
    for batches in results.values():
        first = batches[0][0]
        label = first.description or first.name
        outcomes = [
            (test, outcome)
            for _, report in batches
            for (_, test), outcome in report.outcomes.items()
        ]
        if not outcomes or (
            str(first.selector) in filters and matches.get(str(first.selector)) is not True
        ):
            execution.fail(f"{label} ran no test (matched no test)")
        if any(report.get_executed() for _, report in batches):
            is_excluded = False
        elif any(
            not outcome.exclusion and key not in report.parents
            for _, report in batches
            for key, outcome in report.outcomes.items()
        ):
            execution.report(f"{label} skipped every test it selects")
            is_excluded = False
    if (
        selection.group
        and (os.getenv("CI") or os.getenv("GITHUB_ACTIONS") == "true")
        and not any(report.get_executed() for batches in results.values() for _, report in batches)
    ):
        execution.fail(f"required CI group {selection.group} executed no tests")
    if is_excluded and not selection.suites and not execution.failures:
        execution.report("no applicable tests on this platform, executed 0 tests")


def run_queue(
    execution: Execution, selection: Selection, is_slow: bool
) -> list[tuple[BackendRun, GoTestReport]]:
    batches = []
    for run in selection.backend:
        if run.is_slow == is_slow and not execution.stopping.is_set():
            batches.append((run, run_packages(execution, run, selection)))
    return batches


def run_packages(execution: Execution, run: BackendRun, selection: Selection) -> GoTestReport:
    group = selection.group
    output = io.StringIO()
    durations = execution.directory / (run.name + ".tsv")
    if os.environ.get("DURATIONS_FILE") and group:
        durations = Path(os.environ["DURATIONS_FILE"])
    with durations.open("a", encoding="utf-8") as records:
        report = GoTestReport(output, records)
        execution.run(
            run.name,
            get_go_arguments(run, group),
            environment=execution.get_backend_environment(),
            report=report,
        )
    for line in output.getvalue().splitlines():
        execution.report(f"[{run.name}] {line}")
    for (package, test), outcome in report.outcomes.items():
        if outcome.exclusion:
            execution.report(f"excluded {package} {test}: {outcome.exclusion}")
        elif outcome.action == "fail":
            execution.fail(f"failed {package} {test}")
    execution.report(f"[{run.name}] executed {len(report.get_executed())} tests")
    return report
