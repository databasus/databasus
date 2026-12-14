import os
import secrets
import signal
import subprocess
import sys
import time
from pathlib import Path

if sys.platform != "win32":

    def get_process_start_time(pid: int) -> str | None:
        try:
            fields = Path(f"/proc/{pid}/stat").read_bytes().rpartition(b")")[2].split()
        except FileNotFoundError, ProcessLookupError:
            return None
        if fields[0] in {b"Z", b"X"}:
            return None
        return fields[19].decode("ascii")

    class ProcessTree:
        def __init__(
            self,
            command: list[str],
            cwd: Path,
            environment: dict[str, str],
            *,
            merge_output: bool = False,
        ) -> None:
            # A daemon can change sessions and outlive its parent. Keep outer run markers
            # when a managed command starts its own process tree.
            marker = "DATABASUS_PROCESS_TREE_" + secrets.token_hex(16)
            self._marker = (marker + "=1").encode("ascii")
            # The pinned Python runtime supports both encoding and errors (Python 3.6+).
            # nosemgrep: python.lang.compatibility.python36.python36-compatibility-Popen1, python.lang.compatibility.python36.python36-compatibility-Popen2
            self.process = subprocess.Popen(
                [
                    sys.executable,
                    "-I",
                    str(Path(__file__).with_name("launch.py")),
                    str(os.getpid()),
                    *command,
                ]
                if merge_output
                else command,
                cwd=cwd,
                env={**environment, marker: "1"},
                start_new_session=True,
                stdout=subprocess.PIPE,
                stderr=subprocess.STDOUT if merge_output else subprocess.PIPE,
                text=True,
                encoding="utf-8",
                errors="replace",
            )

        def owns_process(self, pid: int) -> bool:
            try:
                if os.getsid(pid) == self.process.pid:
                    return True
                path = Path(f"/proc/{pid}/environ")
                return (
                    path.stat().st_uid == os.geteuid()
                    and self._marker in path.read_bytes().split(b"\0")
                )
            except ProcessLookupError, FileNotFoundError, PermissionError:
                return False

        def _is_cleanup_process(self, pid: int) -> bool:
            try:
                return b"DATABASUS_LIFECYCLE_TEARDOWN=1" in Path(
                    f"/proc/{pid}/environ"
                ).read_bytes().split(b"\0")
            except FileNotFoundError, ProcessLookupError, PermissionError:
                return False

        def request_stop(self, interrupt: signal.Signals = signal.SIGTERM) -> None:
            # Clients can put workers in separate process groups within our session.
            for pid in self._members():
                try:
                    descriptor = os.pidfd_open(pid)
                    try:
                        if interrupt != signal.SIGKILL and self._is_cleanup_process(pid):
                            continue
                        if self.owns_process(pid):
                            signal.pidfd_send_signal(descriptor, interrupt)
                    finally:
                        os.close(descriptor)
                except ProcessLookupError:
                    continue

        def _members(self) -> list[int]:
            return [
                int(pid)
                for pid in os.listdir("/proc")
                if pid.isdigit()
                and self.owns_process(int(pid))
                and get_process_start_time(int(pid)) is not None
            ]

        def has_active_processes(self) -> bool:
            return bool(self._members())

        def kill_tree(self) -> None:
            deadline = time.monotonic() + 10
            while self._members():
                self.request_stop(signal.SIGKILL)
                if time.monotonic() >= deadline:
                    raise ValueError("processes survived session cleanup")
                time.sleep(0.01)

        def kill_owner(self) -> None:
            self.process.kill()

        def close(self) -> None:
            self.kill_tree()
            self.process.wait(timeout=10)
