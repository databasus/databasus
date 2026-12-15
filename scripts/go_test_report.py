#!/usr/bin/env python3
"""Turns the `go test -json` stream on standard input back into readable text output.

Usage: go test -json ... 2>&1 | go_test_report.py <ran tests file>

It prints what `go test` prints without `-json`, package results, build errors and the output of
failed tests, and also the output of skipped tests, so that a skip and its reason show in the run's
log. The output of passed tests is dropped. It appends one line per finished test,
`<package>\t<test name>\t<pass|fail|skip>\t<elapsed seconds>`, to the ran tests file. The runner checks filter depth in memory. CI saves the file to refresh shard weights.
"""

import json
import sys
from dataclasses import dataclass
from pathlib import Path
from typing import TextIO

# The verbose frames that `go test -json` adds around every test; plain `go test` prints none of them.
VERBOSE_FRAME_PREFIXES = ("=== RUN", "=== PAUSE", "=== CONT", "=== NAME")
PACKAGE_PASS_LINE = "PASS\n"


EXCLUSION_PREFIX = "platform exclusion: "
TestKey = tuple[str, str]


@dataclass(frozen=True)
class Outcome:
    action: str
    exclusion: str = ""


class GoTestReport:
    def __init__(self, output: TextIO, ran_tests: TextIO) -> None:
        self.output = output
        self.ran_tests = ran_tests
        self.outcomes: dict[TestKey, Outcome] = {}
        self.parents: set[TestKey] = set()
        self.pending_reasons: dict[TestKey, str] = {}
        self.test_outputs: dict[tuple[str, str], list[str]] = {}

    def read_line(self, line: str) -> None:
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            self.write(line if line.endswith("\n") else line + "\n")
            return
        if not isinstance(event, dict):
            self.write(line)
            return

        action = str(event.get("Action", ""))
        package = str(event.get("Package", ""))
        test = str(event.get("Test", ""))
        text = str(event.get("Output", ""))
        if action == "build-output":
            self.write(text)
        elif action == "output" and not test:
            if text != PACKAGE_PASS_LINE:
                self.write(text)
        elif action == "output":
            _, marker, reason = text.partition(EXCLUSION_PREFIX)
            if marker and reason.strip():
                self.pending_reasons[package, test] = reason.strip()
            if not text.lstrip().startswith(VERBOSE_FRAME_PREFIXES):
                self.test_outputs.setdefault((package, test), []).append(text)
        elif action in ("pass", "fail", "skip") and test:
            self.finish_test(package, test, action, get_elapsed_seconds(event))

    def finish_test(self, package: str, test: str, action: str, elapsed_seconds: float) -> None:
        reason = self.pending_reasons.pop((package, test), "")
        self.outcomes[package, test] = Outcome(action, reason if action == "skip" else "")
        parent, separator, _ = test.rpartition("/")
        if separator:
            self.parents.add((package, parent))

        test_output = self.test_outputs.pop((package, test), [])
        if action in ("fail", "skip"):
            for text in test_output:
                self.write(text)
        self.ran_tests.write(f"{package}\t{test}\t{action}\t{elapsed_seconds:.2f}\n")
        self.ran_tests.flush()

    def get_executed(self) -> dict[TestKey, Outcome]:
        return {
            key: outcome
            for key, outcome in self.outcomes.items()
            if outcome.action == "fail" or (key not in self.parents and outcome.action == "pass")
        }

    def finish(self) -> None:
        # A test still running when the stream ends was cut off by a timeout or a crash, so its
        # output explains the failure.
        for test_output in self.test_outputs.values():
            for text in test_output:
                self.write(text)
        self.test_outputs.clear()
        if self.pending_reasons:
            missing = ", ".join(f"{package} {test}" for package, test in self.pending_reasons)
            raise ValueError(f"Missing final test result for {missing}")

    def write(self, text: str) -> None:
        self.output.write(text)
        self.output.flush()


def get_elapsed_seconds(event: dict[str, object]) -> float:
    elapsed = event.get("Elapsed")
    if isinstance(elapsed, (int, float)) and not isinstance(elapsed, bool):
        return float(elapsed)
    return 0.0


def main(arguments: list[str]) -> int:
    if len(arguments) != 1:
        print(__doc__, file=sys.stderr)
        return 2

    with Path(arguments[0]).open("a") as ran_tests:
        report = GoTestReport(sys.stdout, ran_tests)
        for line in sys.stdin:
            report.read_line(line)
        report.finish()
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
