"""Own child processes, logs and resources until one managed test run ends."""

import contextlib
import os
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import threading
import time
from collections.abc import Generator
from pathlib import Path
from typing import TextIO

from go_test_report import GoTestReport
from processes import ProcessTree

from testing.test_selection import ROOT

if sys.platform == "win32":
    import msvcrt
else:
    import fcntl


@contextlib.contextmanager
def machine_lock() -> Generator[None]:
    path = Path(tempfile.gettempdir()) / "databasus-test-run.lock"
    with path.open("a+b") as lock:
        if sys.platform == "win32":
            is_waiting = False
            while True:
                try:
                    msvcrt.locking(lock.fileno(), msvcrt.LK_NBLCK, 1)
                    break
                except PermissionError:
                    if not is_waiting:
                        print("waiting for another test run to finish", flush=True)
                        is_waiting = True
                    threading.Event().wait(0.25)
        else:
            try:
                fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError:
                print("waiting for another test run to finish", flush=True)
                fcntl.flock(lock, fcntl.LOCK_EX)
        yield


class Execution:
    def __init__(self, directory: Path, log: TextIO, run_id: str) -> None:
        self.directory = directory
        self.log = log
        self.run_id = run_id
        self.marker = directory / "docker"
        self.database_request: Path | None = None
        self.environment = {
            **os.environ,
            "DATABASUS_TEST_RUN_ID": run_id,
            "DATABASUS_TEST_ROOT_RUN_ID": run_id,
            "DATABASUS_TEST_DOCKER_MARKER": str(self.marker),
        }
        self.secrets = [
            value
            for key, value in os.environ.items()
            if value and re.search("SECRET|PASSWORD|TOKEN|NEON_|ACCESS_KEY", key)
        ]
        self.output_lock = threading.Lock()
        self.stopping = threading.Event()
        self.interrupt_status = 0
        self.failures: list[str] = []
        self.required_output: dict[str, set[str]] = {}
        self.built_image = ""
        self.image_id_file = directory / "image.id"
        self.storage_environment: dict[str, str] = {}

    def report(self, message: str, *, is_error: bool = False) -> None:
        for secret in self.secrets:
            message = message.replace(secret, "***")
        message = re.sub(
            r"(?i)(bearer\s+|[?&]token=|databasus_session=)[^\s;&]+", r"\1***", message
        )
        with self.output_lock:
            print(message, file=self.log, flush=True)
            print(message, file=sys.stderr if is_error else sys.stdout, flush=True)

    def fail(self, message: str) -> None:
        self.failures.append(message)
        self.report(message, is_error=True)

    def interrupt(self, number: int, frame: object) -> None:
        self.interrupt_status = 128 + number
        self.stopping.set()

    def run(
        self,
        name: str,
        arguments: list[str],
        *,
        environment: dict[str, str] | None = None,
        report: GoTestReport | None = None,
    ) -> bool:
        if self.stopping.is_set():
            return False
        started = time.monotonic()
        self.report(f"[{name}] starting")
        try:
            tree = ProcessTree(arguments, ROOT, {**self.environment, **(environment or {})})
            try:
                status = self._wait(tree, name, report)
            finally:
                tree.close()
            duration = time.monotonic() - started
            if status:
                self.fail(f"failed: {name} with exit code {status} in {duration:.2f}s")
                return False

            if self.required_output.get(name):
                return False

            if report is None or report.get_executed():
                self.report(f"  {name} passed {round(duration)}s")
            else:
                self.report(f"  {name} executed no tests in {round(duration)}s")
            return True
        except (OSError, ValueError, subprocess.SubprocessError) as error:
            self.fail(f"[{name}] failed in {time.monotonic() - started:.2f}s: {error}")
            return False

    def _wait(self, tree: ProcessTree, name: str, report: GoTestReport | None) -> int:
        process = tree.process
        assert process.stdout is not None and process.stderr is not None

        def read(stream: TextIO, is_error: bool) -> None:
            with stream:
                for line in stream:
                    if name in self.required_output and not is_error:
                        self.required_output[name].discard(line.rstrip())

                    if report is not None and not is_error:
                        report.read_line(line)
                    else:
                        self.report(f"[{name}] {line.rstrip()}", is_error=is_error)

        readers = [
            threading.Thread(target=read, args=(stream, is_error))
            for stream, is_error in [(process.stdout, False), (process.stderr, True)]
        ]
        for reader in readers:
            reader.start()
        deadline = None
        browser = name.startswith(("e2e-browser", "lifecycle"))
        # A relay can exit and close both pipes while the supervisor tears down Compose.
        while (
            process.poll() is None
            or any(reader.is_alive() for reader in readers)
            or (browser and self.stopping.is_set() and tree.has_active_processes())
        ):
            if self.stopping.is_set():
                if deadline is None:
                    deadline = time.monotonic() + (600 if browser else 15)
                    tree.request_stop(signal.SIGTERM)
                elif time.monotonic() >= deadline:
                    tree.kill_tree()
                    break
            if process.poll() is None:
                with contextlib.suppress(subprocess.TimeoutExpired):
                    process.wait(timeout=0.1)
            elif any(reader.is_alive() for reader in readers):
                for reader in readers:
                    reader.join(timeout=0.1)
            else:
                time.sleep(0.1)
        for reader in readers:
            reader.join(timeout=10)
            if reader.is_alive():
                raise ValueError(f"{name} output stream did not close")
        if report is not None:
            report.finish()
        return process.wait(timeout=10)

    def get_backend_environment(self) -> dict[str, str]:
        environment = {"TESTCONTAINERS_RYUK_DISABLED": "true"}
        if self.database_request:
            environment["DATABASUS_TEST_DATABASE_REQUEST"] = str(self.database_request)
        root = self.directory / "go"
        root.mkdir(exist_ok=True)
        environment.update(TMP=str(root), TEMP=str(root), TMPDIR=str(root), GOTMPDIR=str(root))
        if sys.platform == "win32":
            environment["DATABASUS_READER_REPORTS"] = str(self.directory)
        return environment

    def _clean_backend(self) -> None:
        deadline = time.monotonic() + 120
        for status in self.directory.glob("reader-*.status"):
            if not status.read_bytes().endswith((b"done", b"failed")):
                self.report("waiting for reader account cleanup")
            while True:
                result = status.read_bytes()
                if result.endswith(b"done"):
                    self.report("temporary reader account deletion confirmed")
                    break
                if result.endswith(b"failed") or time.monotonic() >= deadline:
                    self.fail(f"temporary reader account cleanup not confirmed: {status.name}")
                    break
                time.sleep(0.05)

        self.remove_directory(self.directory / "go")

    def remove_directory(self, root: Path) -> None:
        # Windows can keep executables and Electron profile files locked during process exit.
        release_deadline = time.monotonic() + 5
        while root.exists():
            try:
                shutil.rmtree(root)
                break
            except PermissionError:
                if sys.platform != "win32" or time.monotonic() >= release_deadline:
                    raise
                time.sleep(0.05)

    def clean_up(self) -> None:
        try:
            self._clean_backend()
        except OSError as error:
            self.fail(f"backend cleanup failed: {error}")
        if not self.marker.exists():
            return
        if self.storage_environment:
            try:
                subprocess.run(
                    ["bash", "e2e/docker-storage/run.sh", "--cleanup"],
                    cwd=ROOT,
                    env={**self.environment, **self.storage_environment},
                    check=True,
                    timeout=120,
                )
            except (OSError, subprocess.SubprocessError) as error:
                self.fail(f"filesystem cleanup failed: {error}")

        self.clean_docker(self.run_id, ("databasus.test-run", "databasus.test-root-run"))
        self._clean_image()

    def clean_docker(self, run_id: str, labels: tuple[str, ...] = ("databasus.test-run",)) -> bool:
        is_clean = True
        for query, remove in [
            (["ps", "-aq"], ["rm", "-f"]),
            (["network", "ls", "-q"], ["network", "rm"]),
            (["volume", "ls", "-q"], ["volume", "rm", "-f"]),
        ]:
            resources: set[str] = set()
            for label in labels:
                try:
                    resources.update(
                        subprocess.check_output(
                            ["docker", *query, "--filter", f"label={label}={run_id}"],
                            text=True,
                            stderr=subprocess.PIPE,
                            timeout=60,
                        ).splitlines()
                    )
                except (OSError, subprocess.SubprocessError) as error:
                    self.fail(f"cleanup failed listing {query[0]}: {error}")
                    is_clean = False

            if resources and not self._remove([*remove, *sorted(resources)]):
                is_clean = False

        return is_clean

    def _clean_image(self) -> None:
        if self.built_image:
            try:
                original = (
                    self.image_id_file.read_text().strip() if self.image_id_file.exists() else ""
                )
                current = subprocess.check_output(
                    ["docker", "image", "inspect", "--format", "{{.Id}}", self.built_image],
                    text=True,
                    timeout=30,
                ).strip()
                if not original:
                    self.fail(
                        f"cleanup refused to remove {self.built_image} without a saved image ID"
                    )
                elif current != original:
                    self.fail(f"cleanup refused to remove changed image {self.built_image}")
                else:
                    self._remove(["image", "rm", self.built_image])
            except (OSError, subprocess.SubprocessError) as error:
                self.fail(f"cleanup failed verifying {self.built_image}: {error}")

    def _remove(self, arguments: list[str]) -> bool:
        try:
            subprocess.run(["docker", *arguments], capture_output=True, check=True, timeout=120)
            return True
        except (OSError, subprocess.SubprocessError) as error:
            self.fail(f"cleanup failed: {error}")
            return False
