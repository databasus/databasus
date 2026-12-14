"""Owns one run of the browser end-to-end suite: the image, the containers, pytest and their removal."""

import os
import secrets
import signal
import subprocess
import sys
import time
from concurrent.futures import ThreadPoolExecutor
from dataclasses import replace
from pathlib import Path

from compose_project import POSTGRES_IMAGE, ComposeProject, list_remaining_resources
from container_logs import ContainerLogSource, get_container_log_output
from leftover_sweep import sweep_dead_runs
from network_subnet import start_with_free_subnet
from output_masking import OutputMask
from owned_process import ProcessTree
from recovery_image import get_archived_image_id
from supervisor_file import (
    SupervisorRecord,
    get_project_name,
    get_required_process_start_time,
    get_run_directory,
    remove_run_directory,
    write_supervisor_record,
)

SUITE_DIRECTORY = Path(__file__).parent
REPOSITORY_ROOT = SUITE_DIRECTORY.parent.parent
IMAGE_VARIABLE = "DATABASUS_IMAGE"
EXIT_FAILED = 1
EXIT_INTERRUPTED = 130
LOG_TAIL_LINES = "200"
KNOWN_PROBES = {
    "scenario",
    "interrupt",
    "secrets",
    "passing",
    "refused-form",
    "invalid-host-tools",
    "unresponsive-engine",
}
PROBE_SCENARIOS = {
    "refused-form": "scenarios/test_critical_path.py",
    "invalid-host-tools": "scenarios/test_critical_path.py",
}
DEFAULT_PROBE_SCENARIOS = "scenarios/test_probes.py"
APPLICATION_ADDRESS = "http://databasus:4005"
RECOVERY_TARGET_ADDRESS = "http://databasus-target:4005"
MAIL_INSTALLATION_ADDRESS = "http://databasus-mail:4005"
MAIL_SERVER_ADDRESS = "http://mail:8025"


class RunInterrupted(BaseException):
    """Not an Exception, so the handler of ordinary failures cannot swallow an interruption."""


class Supervisor:
    def __init__(self) -> None:
        self.run_id = secrets.token_hex(6)
        self.probe = os.environ.get("E2E_PROBE", "")
        self.named_image = os.environ.get(IMAGE_VARIABLE, "")
        self.built_image = (
            None if self.named_image else f"{get_project_name(self.run_id)}:candidate"
        )
        self.account_password = (
            self.probe and os.environ.get("E2E_PROBE_PASSWORD")
        ) or secrets.token_urlsafe(24)
        self.database_password = (
            self.probe and os.environ.get("E2E_PROBE_DATABASE_PASSWORD")
        ) or secrets.token_urlsafe(24)
        self.output_mask = OutputMask([self.account_password, self.database_password])
        image = self.named_image or self.built_image
        assert image is not None
        self.project = ComposeProject(
            name=get_project_name(self.run_id),
            image=image,
            database_password=self.database_password,
        )

    def run(self) -> int:
        started_at = time.monotonic()
        exit_code = self._run_until_signals_are_ignored()
        container_logs = self._get_masked_container_logs()
        cleanup_exit_code = self._clean_up()

        if exit_code != 0 or cleanup_exit_code != 0:
            for line in container_logs.splitlines():
                self._report(line)

        self._report(
            f"E2E duration including setup and cleanup: {time.monotonic() - started_at:.1f}s"
        )

        return cleanup_exit_code or exit_code

    def _run_until_signals_are_ignored(self) -> int:
        """The outer handler also covers a signal that arrives between the scenarios and ignoring signals."""
        try:
            try:
                exit_code = self._run_until_cleanup()
            except Exception as failure:
                self._report(f"E2E run failed: {failure}")
                exit_code = EXIT_FAILED

            _ignore_signals()
        except RunInterrupted:
            self._report("E2E run interrupted")
            exit_code = EXIT_INTERRUPTED

        return exit_code

    def _run_until_cleanup(self) -> int:
        write_supervisor_record(
            SupervisorRecord(
                run_id=self.run_id,
                pid=os.getpid(),
                process_start_time=get_required_process_start_time(os.getpid()),
                built_image=self.built_image,
            )
        )
        self._report(
            f"E2E run: {self.run_id}; project: {self.project.name}; supervisor PID: {os.getpid()}"
        )
        self._report(f"E2E image under test: {self.project.image}")

        sweep_dead_runs(self.run_id, self._report)

        if self.built_image:
            self._report(f"E2E building {self.built_image}")
            build_exit_code = self._run_masked(
                ["docker", "build", "--tag", self.built_image, str(REPOSITORY_ROOT)]
            )
            if build_exit_code != 0:
                self._report("E2E image build failed")
                return EXIT_FAILED

        if not self._prepare_recovery_image():
            self._report("E2E recovery image preparation failed")
            return EXIT_FAILED

        up_exit_code = start_with_free_subnet(self._start_project)
        if up_exit_code != 0:
            self._report("E2E start-up failed")
            return EXIT_FAILED

        return self._run_scenarios()

    def _start_project(self, network_subnet: str) -> tuple[int, list[str]]:
        self.project = replace(self.project, network_subnet=network_subnet)
        output_lines: list[str] = []
        exit_code = self._run_masked(
            self.project.get_command("up", "--detach", "--wait", "--quiet-pull"),
            environment=self.project.get_environment(),
            output_lines=output_lines,
        )

        return exit_code, output_lines

    def _prepare_recovery_image(self) -> bool:
        inspection = subprocess.run(
            ["docker", "image", "inspect", "--format", "{{.Id}}", POSTGRES_IMAGE],
            capture_output=True,
            text=True,
        )
        if inspection.returncode != 0:
            if self._run_masked(["docker", "pull", POSTGRES_IMAGE]) != 0:
                return False
        server_platform = subprocess.run(
            ["docker", "version", "--format", "{{.Server.Os}}/{{.Server.Arch}}"],
            capture_output=True,
            text=True,
            check=True,
        ).stdout.strip()
        archive = self.project.get_recovery_archive()
        if (
            self._run_masked(
                [
                    "docker",
                    "image",
                    "save",
                    "--platform",
                    server_platform,
                    "--output",
                    str(archive),
                    POSTGRES_IMAGE,
                ]
            )
            != 0
        ):
            return False

        self.project = replace(self.project, recovery_image=get_archived_image_id(archive))
        return True

    def _run_scenarios(self) -> int:
        browser_port = self.project.get_browser_port()
        email = f"admin-{self.run_id}@example.com"
        self._report(f"E2E browser port: {browser_port}; account: {email}")

        scenarios = (
            PROBE_SCENARIOS.get(self.probe, DEFAULT_PROBE_SCENARIOS) if self.probe else "scenarios"
        )
        environment = {
            **self.project.get_environment(),
            "E2E_BASE_URL": APPLICATION_ADDRESS,
            "E2E_TARGET_BASE_URL": RECOVERY_TARGET_ADDRESS,
            "E2E_MAIL_BASE_URL": MAIL_INSTALLATION_ADDRESS,
            "E2E_MAIL_SERVER_URL": MAIL_SERVER_ADDRESS,
            "E2E_BROWSER_ENDPOINT": f"ws://127.0.0.1:{browser_port}/",
            "E2E_COMPOSE_PROJECT": self.project.name,
            "E2E_EMAIL": email,
            "E2E_PASSWORD": self.account_password,
            "PYTHONUNBUFFERED": "1",
        }

        return self._run_masked(
            [
                sys.executable,
                "-m",
                "pytest",
                "--capture=no",
                "--basetemp",
                str(get_run_directory(self.run_id) / "pytest"),
                scenarios,
            ],
            environment=environment,
            working_directory=SUITE_DIRECTORY,
        )

    def _get_masked_container_logs(self) -> str:
        sources = [
            ContainerLogSource(
                name="Compose containers",
                command=self.project.get_command("logs", "--no-color", "--tail", LOG_TAIL_LINES),
                environment=self.project.get_environment(),
            ),
            ContainerLogSource(
                name="recovery environments",
                command=[
                    "docker",
                    "exec",
                    f"{self.project.name}-recovery-1",
                    "sh",
                    "-c",
                    'for log in /restore-work/command-*.log; do [ ! -f "$log" ] || tail -n 200 "$log"; done; '
                    'for container in $(docker ps -aq); do docker logs --tail 200 "$container"; done',
                ],
            ),
        ]

        return self.output_mask.apply(
            "".join(get_container_log_output(source) for source in sources)
        )

    def _clean_up(self) -> int:
        try:
            down_exit_code = self._run_masked(
                self.project.get_command("down", "--volumes", "--remove-orphans", "--timeout", "5"),
                environment=self.project.get_environment(),
            )
            remaining_resources = list_remaining_resources(self.project.name)
        except Exception as failure:
            self._report(f"E2E cleanup failed, a later run removes {self.project.name}: {failure}")
            return EXIT_FAILED

        if self.built_image:
            image_removal = subprocess.run(
                ["docker", "image", "rm", self.built_image], capture_output=True, text=True
            )
            if image_removal.returncode != 0 and "No such image" not in image_removal.stderr:
                remaining_resources.append(f"image {self.built_image}")

        if down_exit_code != 0 or remaining_resources:
            self._report(
                f"E2E cleanup failed, remaining: {', '.join(remaining_resources) or self.project.name}"
            )
            return EXIT_FAILED

        remove_run_directory(self.run_id)

        return 0

    def _run_masked(
        self,
        command: list[str],
        environment: dict[str, str] | None = None,
        working_directory: Path | None = None,
        output_lines: list[str] | None = None,
    ) -> int:
        tree = ProcessTree(
            command,
            working_directory or Path.cwd(),
            environment if environment is not None else dict(os.environ),
            merge_output=True,
        )
        child = tree.process

        def relay() -> None:
            assert child.stdout is not None
            for line in child.stdout:
                self._report(line.rstrip("\n"))
                if output_lines is not None:
                    output_lines.append(line)

        # A blocking pipe read on the main thread defers SIGBREAK until a silent child writes.
        with ThreadPoolExecutor(max_workers=1) as pool:
            try:
                output = pool.submit(relay)
                while not output.done():
                    time.sleep(0.1)
                output.result()
                return child.wait()
            except RunInterrupted:
                tree.request_stop()
                try:
                    child.wait(timeout=30)
                except subprocess.TimeoutExpired:
                    tree.kill_tree()
                raise
            finally:
                tree.close()

    def _report(self, line: str) -> None:
        try:
            print(self.output_mask.apply(line), flush=True)
        except BrokenPipeError:
            self._stop_printing()

    def _stop_printing(self) -> None:
        """The command that relayed this output is gone, and the run must still remove what it started."""
        sys.stdout = open(os.devnull, "w")
        os.dup2(sys.stdout.fileno(), 1)


def _ignore_signals() -> None:
    signal.signal(signal.SIGINT, signal.SIG_IGN)
    signal.signal(signal.SIGTERM, signal.SIG_IGN)
    if sys.platform == "win32":
        signal.signal(signal.SIGBREAK, signal.SIG_IGN)


def _raise_interrupted(_signal_number: int, _frame: object) -> None:
    _ignore_signals()

    raise RunInterrupted


def main() -> int:
    if os.environ.get("CI") and not os.environ.get(IMAGE_VARIABLE):
        print(
            f"E2E refuses to run in CI without {IMAGE_VARIABLE}: it tests the image CI built",
            flush=True,
        )
        return EXIT_FAILED

    probe = os.environ.get("E2E_PROBE", "")
    if probe and probe not in KNOWN_PROBES:
        print(f"E2E refuses the unknown probe {probe}: no scenario would run", flush=True)
        return EXIT_FAILED

    signal.signal(signal.SIGINT, _raise_interrupted)
    signal.signal(signal.SIGTERM, _raise_interrupted)
    if sys.platform == "win32":
        signal.signal(signal.SIGBREAK, _raise_interrupted)

    return Supervisor().run()


if __name__ == "__main__":
    sys.exit(main())
