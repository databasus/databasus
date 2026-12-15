import ctypes
import os
import signal
import subprocess
import sys
from ctypes import wintypes
from pathlib import Path

if sys.platform == "win32":
    kernel = ctypes.WinDLL("kernel32", use_last_error=True)
    kernel.CreateJobObjectW.restype = wintypes.HANDLE
    kernel.OpenProcess.restype = wintypes.HANDLE

    def check(status: int) -> None:
        if not status:
            raise ctypes.WinError(ctypes.get_last_error())

    def get_process_start_time(pid: int) -> str | None:
        handle = wintypes.HANDLE(kernel.OpenProcess(0x1000, False, pid))
        if not handle:
            if ctypes.get_last_error() == 87:
                return None
            raise ctypes.WinError(ctypes.get_last_error())
        try:
            times = (ctypes.c_ulonglong * 4)()
            check(kernel.GetProcessTimes(handle, *(ctypes.byref(times, i * 8) for i in range(4))))
            return None if times[1] else str(times[0])
        finally:
            kernel.CloseHandle(handle)

    class ProcessTree:
        def __init__(
            self,
            command: list[str],
            cwd: Path,
            environment: dict[str, str],
            *,
            merge_output: bool = False,
        ) -> None:
            if not kernel.GetConsoleCP():
                check(kernel.AllocConsole())
            self.job = wintypes.HANDLE(kernel.CreateJobObjectW(None, None))
            check(bool(self.job))
            try:
                # JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE in JOBOBJECT_EXTENDED_LIMIT_INFORMATION on x64.
                limits = (ctypes.c_uint32 * 36)()
                limits[4] = 0x2000
                check(
                    kernel.SetInformationJobObject(
                        self.job, 9, ctypes.byref(limits), ctypes.sizeof(limits)
                    )
                )
                # The child waits for assignment before it can create any descendants.
                # The pinned Python runtime supports both encoding and errors (Python 3.6+).
                # nosemgrep: python.lang.compatibility.python36.python36-compatibility-Popen1, python.lang.compatibility.python36.python36-compatibility-Popen2
                self.process = subprocess.Popen(
                    [sys.executable, "-I", str(Path(__file__).with_name("launch.py")), *command],
                    cwd=cwd,
                    env=environment,
                    creationflags=subprocess.CREATE_NEW_PROCESS_GROUP,
                    stdin=subprocess.PIPE,
                    stdout=subprocess.PIPE,
                    stderr=subprocess.STDOUT if merge_output else subprocess.PIPE,
                    text=True,
                    encoding="utf-8",
                    errors="replace",
                )
                try:
                    handle = wintypes.HANDLE(kernel.OpenProcess(0x101, False, self.process.pid))
                    check(bool(handle))
                    try:
                        check(kernel.AssignProcessToJobObject(self.job, handle))
                    finally:
                        kernel.CloseHandle(handle)
                    assert self.process.stdin is not None
                    self.process.stdin.write("start\n")
                    self.process.stdin.close()
                    self.process.stdin = None
                except BaseException:
                    self.process.kill()
                    self.process.wait(timeout=10)
                    raise
            except BaseException:
                kernel.CloseHandle(self.job)
                raise

        def owns_process(self, pid: int) -> bool:
            handle = wintypes.HANDLE(kernel.OpenProcess(0x1000, False, pid))
            if not handle:
                return False
            try:
                member = wintypes.BOOL()
                check(kernel.IsProcessInJob(handle, self.job, ctypes.byref(member)))
                return bool(member.value)
            finally:
                kernel.CloseHandle(handle)

        def has_active_processes(self) -> bool:
            # ActiveProcesses in JOBOBJECT_BASIC_ACCOUNTING_INFORMATION.
            accounting = (ctypes.c_uint32 * 12)()
            check(
                kernel.QueryInformationJobObject(
                    self.job, 1, ctypes.byref(accounting), ctypes.sizeof(accounting), None
                )
            )
            return accounting[10] > 0

        def request_stop(self, interrupt: signal.Signals = signal.SIGTERM) -> None:
            if self.process.poll() is None:
                os.kill(self.process.pid, signal.CTRL_BREAK_EVENT)

        def kill_tree(self) -> None:
            check(kernel.TerminateJobObject(self.job, 1))

        def kill_owner(self) -> None:
            self.process.kill()

        def close(self) -> None:
            if not self.job:
                return
            check(kernel.CloseHandle(self.job))
            self.job = wintypes.HANDLE()
            self.process.wait(timeout=10)
