import os
import subprocess
import sys
from pathlib import Path

import pytest
from public_command import REPOSITORY_ROOT


class TestLifecycleCleanup:
    def test_stops_a_public_run_when_a_probe_fails_without_requesting_the_shared_image(
        self, tmp_path: Path
    ) -> None:
        child_test = tmp_path / "test_failed_probe.py"
        child_test.write_text("""
import os
import signal
import sys
from pathlib import Path

import pytest

from public_command import PublicRun

pytest_plugins = ["lifecycle.conftest"]
process_file = Path(__file__).with_suffix(".pid")


@pytest.fixture(autouse=True)
def unrelated_container_keeps_answering():
    yield


def test_deliberate_probe_failure():
    command = (
        "import os, threading; "
        "print(f'E2E run: child; project: databasus-e2e-child-{os.getpid()}; "
        "supervisor PID: {os.getpid()}', flush=True); "
        "threading.Event().wait()"
    )
    run = PublicRun(command=(sys.executable, "-c", command))
    run.wait_for_output("supervisor PID: ")
    process_file.write_text(str(run.get_supervisor_pid()))

    pytest.fail("deliberate probe failure")


def test_next_probe_sees_no_process_from_the_failed_probe():
    from owned_process import get_process_start_time
    assert get_process_start_time(int(process_file.read_text())) is None
""")

        child_environment = {**os.environ, "PYTHONDONTWRITEBYTECODE": "1"}
        child_environment.pop("CI", None)

        child_run = subprocess.run(
            [
                sys.executable,
                "-m",
                "pytest",
                "--tb=short",
                "-p",
                "no:cacheprovider",
                "--basetemp",
                str(tmp_path / "child-pytest"),
                str(child_test),
            ],
            cwd=REPOSITORY_ROOT / "e2e/browser",
            env=child_environment,
            capture_output=True,
            text=True,
            timeout=60,
        )

        assert child_run.returncode == 1, child_run.stdout + child_run.stderr
        assert "deliberate probe failure" in child_run.stdout
        assert "1 failed, 1 passed" in child_run.stdout, child_run.stdout + child_run.stderr

    @pytest.mark.parametrize("phase", ["recovery", "teardown"])
    def test_interruption_after_killing_the_supervisor_removes_the_probe_resources(
        self, tmp_path: Path, phase: str
    ) -> None:
        child = tmp_path / "test_recovery.py"
        child.write_text("""
import os, signal, subprocess, sys
from pathlib import Path
import lifecycle_interruption.test_lifecycle_interruption as probes

pytest_plugins = [probes.__name__]
root = Path(__file__).parent
probes.LIFECYCLE_COMMAND = (sys.executable, "-c", '''
import os, threading, sys, subprocess
sys.path.insert(0, "e2e/browser")
from supervisor_file import SupervisorRecord, write_supervisor_record
probe=subprocess.Popen([sys.executable,"-c","import threading; threading.Event().wait()"])
write_supervisor_record(SupervisorRecord("nested", probe.pid, "fixture", None))
write_supervisor_record(SupervisorRecord("window", os.getpid(), "fixture", "databasus-e2e-window:probes"))
threading.Event().wait()
''')

real_run = subprocess.run
def run(command, **kwargs):
    if command[0] != "docker":
        return real_run(command, **kwargs)
    if "down" in command and os.environ.pop("INTERRUPT_PHASE", "") == "teardown":
        signal.raise_signal(signal.SIGTERM)
    with (root / "calls").open("a") as log:
        print(*command, file=log)
    return subprocess.CompletedProcess(command, 0, "", "")

subprocess.run = run

def test_interrupt_before_recovery(lifecycle_run):
    lifecycle_run.kill_tree()
    lifecycle_run.finish()
    (root / "killed").touch()
    if os.environ["INTERRUPT_PHASE"]=="recovery":
        signal.raise_signal(signal.SIGTERM)
""")
        environment = {**os.environ, "HOME": str(tmp_path), "USERPROFILE": str(tmp_path)}
        environment["INTERRUPT_PHASE"] = phase
        environment.pop("PYTEST_ADDOPTS", None)
        result = subprocess.run(
            [sys.executable, "-m", "pytest", "-p", "no:cacheprovider", str(child)],
            cwd=REPOSITORY_ROOT / "e2e/browser",
            env=environment,
            text=True,
            capture_output=True,
            timeout=30,
        )
        assert (tmp_path / "killed").exists(), result.stdout + result.stderr
        assert result.returncode == 2, result.stdout + result.stderr
        calls = (tmp_path / "calls").read_text()
        assert "docker image rm databasus-e2e-window:probes" in calls
        assert "docker rm --force --volumes unrelated-to-e2e-window" in calls
        assert any(
            "--project-name databasus-e2e-nested " in call and " down " in call
            for call in calls.splitlines()
        )
        for name in ("window", "nested"):
            assert not (tmp_path / ".cache/databasus-e2e" / name).exists()

    @pytest.mark.skipif(sys.platform != "linux", reason="Linux sends SIGTERM to each descendant")
    def test_tree_stop_during_container_removal(self, tmp_path: Path) -> None:
        import time

        from owned_process import ProcessTree

        child = tmp_path / "test_probe.py"
        child.write_text('pytest_plugins = ["lifecycle.conftest"]\ndef test_probe(): pass\n')
        docker = tmp_path / "docker"
        docker.write_text(f"""#!{sys.executable}
import sys, time
from pathlib import Path
root = Path(__file__).parent
if sys.argv[1] == "rm":
    (root / "removing").touch()
    while not (root / "continue").exists():
        time.sleep(0.01)
    (root / "removed").touch()
""")
        docker.chmod(0o700)
        environment = {
            **os.environ,
            "PATH": f"{tmp_path}:{os.environ['PATH']}",
            "DATABASUS_IMAGE": "fixture",
        }
        environment.pop("PYTEST_ADDOPTS", None)
        tree = ProcessTree(
            [sys.executable, "-m", "pytest", "-q", str(child)],
            REPOSITORY_ROOT / "e2e/browser",
            environment,
        )
        try:
            deadline = time.monotonic() + 15
            while not (tmp_path / "removing").exists():
                assert tree.process.poll() is None and time.monotonic() < deadline
                time.sleep(0.01)
            tree.request_stop()
            (tmp_path / "continue").touch()
            stdout, stderr = tree.process.communicate(timeout=10)
            assert (tmp_path / "removed").exists(), stdout + stderr
            assert tree.process.returncode == 2, stdout + stderr
        finally:
            tree.close()
