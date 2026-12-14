"""Drives the suite's public commands as subprocesses, for the tests of its lifecycle guarantees."""

import os
import re
import signal
import subprocess
import sys
import threading
import time
from dataclasses import dataclass
from pathlib import Path

from owned_process import ProcessTree, get_process_start_time

REPOSITORY_ROOT = Path(__file__).parent.parent.parent
RUN_LIMIT_SECONDS = 1800 if os.name == "nt" else 900
_POLL_SECONDS = 0.2


_live_runs: set[PublicRun] = set()


@dataclass(frozen=True)
class FinishedRun:
    exit_code: int
    output: str


class PublicRun:
    def __init__(
        self,
        command: tuple[str, ...] = ("mise", "run", "e2e:browser"),
        environment: dict[str, str] | None = None,
        working_directory: Path = REPOSITORY_ROOT,
    ) -> None:
        run_environment = {**os.environ, **(environment or {})}

        for variable in ("VIRTUAL_ENV", "PYTEST_CURRENT_TEST"):
            run_environment.pop(variable, None)

        if not (environment or {}).get("CI"):
            run_environment.pop("CI", None)

        self._tree = ProcessTree(
            list(command), working_directory, run_environment, merge_output=True
        )
        self._process = self._tree.process
        self._output_lines: list[str] = []
        _live_runs.add(self)
        self._reader = threading.Thread(target=self._read_output, daemon=True)
        self._reader.start()

    def _read_output(self) -> None:
        assert self._process.stdout is not None
        for line in self._process.stdout:
            self._output_lines.append(line)

    def get_output(self) -> str:
        return "".join(self._output_lines)

    def wait_for_output(self, text: str, limit_seconds: int = RUN_LIMIT_SECONDS) -> None:
        deadline = time.monotonic() + limit_seconds

        while text not in self.get_output():
            assert self._process.poll() is None, (
                f"the run ended before printing {text}:\n{self.get_output()}"
            )
            assert time.monotonic() < deadline, (
                f"the run did not print {text}:\n{self.get_output()}"
            )
            time.sleep(_POLL_SECONDS)

    def get_project_name(self) -> str:
        self.wait_for_output("project: ")

        matched_output = re.search(r"project: (\S+?);", self.get_output())
        assert matched_output is not None

        return matched_output.group(1)

    def get_run_id(self) -> str:
        return self.get_project_name().removeprefix("databasus-e2e-")

    def get_supervisor_pid(self) -> int:
        self.wait_for_output("supervisor PID: ")

        matched_output = re.search(r"supervisor PID: (\d+)", self.get_output())
        assert matched_output is not None

        return int(matched_output.group(1))

    def send_signal_to_the_whole_command(self, signal_number: signal.Signals) -> None:
        if self in _live_runs:
            self._tree.request_stop(signal_number)

    def kill_tree(self) -> None:
        self._tree.kill_tree()

    def terminate_supervisor(self) -> None:
        if sys.platform == "win32":
            self.send_signal_to_the_whole_command(signal.SIGTERM)
            return
        try:
            pid = self.get_supervisor_pid()
            if self.owns_process(pid):
                os.kill(pid, signal.SIGTERM)
        except ProcessLookupError:
            return

    def owns_process(self, pid: int) -> bool:
        return self in _live_runs and self._tree.owns_process(pid)

    def is_running(self) -> bool:
        return self._process.poll() is None

    def finish(self, limit_seconds: int = RUN_LIMIT_SECONDS) -> FinishedRun:
        deadline = time.monotonic() + limit_seconds
        while self._process.poll() is None:
            if time.monotonic() >= deadline:
                raise subprocess.TimeoutExpired(self._process.args, limit_seconds)
            time.sleep(_POLL_SECONDS)
        exit_code = self._process.returncode
        self._wait_for_supervisor_to_finish(limit_seconds)
        self._reader.join(timeout=limit_seconds)
        if self in _live_runs:
            self._tree.close()
            _live_runs.remove(self)

        return FinishedRun(exit_code, self.get_output())

    def _wait_for_supervisor_to_finish(self, limit_seconds: int) -> None:
        """A signal can end the relaying command first, while the supervisor is still removing what it started."""
        supervisor_pid = re.search(r"supervisor PID: (\d+)", self.get_output())

        if supervisor_pid:
            wait_for_process_to_end(int(supervisor_pid.group(1)), limit_seconds)


def get_running_image(project_name: str, service: str) -> str:
    completed = subprocess.run(
        ["docker", "inspect", "--format", "{{.Config.Image}}", f"{project_name}-{service}-1"],
        capture_output=True,
        text=True,
        check=True,
    )

    return completed.stdout.strip()


def wait_for_process_to_end(pid: int, limit_seconds: int = RUN_LIMIT_SECONDS) -> None:
    deadline = time.monotonic() + limit_seconds

    while get_process_start_time(pid) is not None:
        assert time.monotonic() < deadline, f"process {pid} did not end"
        time.sleep(_POLL_SECONDS)


def stop_live_runs() -> None:
    for run in list(_live_runs):
        run.terminate_supervisor()

    for run in list(_live_runs):
        run.finish()
