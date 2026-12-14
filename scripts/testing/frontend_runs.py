import json
import os
from pathlib import Path

from test_plan import FrontendSelector

from testing.test_execution import Execution
from testing.test_selection import ROOT


def has_test(report: Path, path: Path) -> bool:
    try:
        document: object = json.loads(report.read_text(encoding="utf-8"))
    except OSError, ValueError:
        return False
    if not isinstance(document, dict):
        return False
    suites = document.get("testResults")
    if not isinstance(suites, list):
        return False
    for suite in suites:
        if not isinstance(suite, dict) or not isinstance(suite.get("name"), str):
            continue
        file = (ROOT / Path(suite["name"])).resolve()
        if file != path and not (path.is_dir() and file.is_relative_to(path)):
            continue
        assertions = suite.get("assertionResults")
        if isinstance(assertions, list) and any(
            isinstance(item, dict) and item.get("status") in {"passed", "failed"}
            for item in assertions
        ):
            return True
    return False


def run_frontend(execution: Execution, selectors: list[FrontendSelector]) -> None:
    command = ["pnpm", "--dir", "frontend", "test"]
    if os.name == "nt":
        command.append("--maxWorkers=1")
    if not selectors:
        execution.run("frontend", command)
        return
    for index, selector in enumerate(selectors, 1):
        path = (ROOT / "frontend" / selector.path).resolve()
        if not path.exists() or not path.is_relative_to(
            ROOT / "frontend" / selector.path.split("/")[0]
        ):
            execution.fail(f"selector frontend {selector.path} matched no file")
            continue
        report = execution.directory / f"frontend-{index}.json"
        name = selector.path + ("/" if path.is_dir() else "")
        arguments = [
            *command,
            "--reporter=default",
            "--reporter=json",
            f"--outputFile.json={report}",
            name,
        ]
        if selector.test_name:
            arguments.extend(["-t", selector.test_name])
        execution.run(
            f"frontend-selector-{index}", arguments, environment={"DATABASUS_VITEST_PATH": name}
        )
        if not has_test(report, path):
            execution.fail(
                f"selector frontend {selector.path}"
                + (" -t " + selector.test_name if selector.test_name else "")
                + " ran no test"
            )
