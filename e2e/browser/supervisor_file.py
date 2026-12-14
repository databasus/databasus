import json
import os
import shutil
import sys
from collections.abc import Generator
from contextlib import contextmanager
from dataclasses import asdict, dataclass
from pathlib import Path

from owned_process import get_process_start_time, is_owner

if sys.platform == "win32":
    import msvcrt

SUPERVISORS_DIRECTORY = Path.home() / ".cache" / "databasus-e2e"
SUPERVISOR_FILE_NAME = "supervisor.json"
UNREADABLE_PID = 0
UNREADABLE_START_TIME = "unreadable"


@dataclass(frozen=True)
class SupervisorRecord:
    run_id: str
    pid: int
    process_start_time: str
    built_image: str | None

    def get_project_name(self) -> str:
        return get_project_name(self.run_id)


def get_project_name(run_id: str) -> str:
    return f"databasus-e2e-{run_id}"


def get_run_directory(run_id: str) -> Path:
    return SUPERVISORS_DIRECTORY / run_id


@contextmanager
def _record_access() -> Generator[None]:
    # An open Python reader on Windows blocks both replacement and deletion of the record.
    if sys.platform == "win32":
        with (SUPERVISORS_DIRECTORY / "records.lock").open("a+b") as lock:
            msvcrt.locking(lock.fileno(), msvcrt.LK_LOCK, 1)
            yield
    else:
        yield


def write_supervisor_record(record: SupervisorRecord) -> None:
    run_directory = get_run_directory(record.run_id)
    run_directory.mkdir(parents=True, exist_ok=True)
    temporary_file = run_directory / f"{SUPERVISOR_FILE_NAME}.tmp"
    temporary_file.write_text(json.dumps(asdict(record)))
    with _record_access():
        os.replace(temporary_file, run_directory / SUPERVISOR_FILE_NAME)


def read_supervisor_records() -> list[SupervisorRecord]:
    if not SUPERVISORS_DIRECTORY.exists():
        return []

    records = []

    for supervisor_file in SUPERVISORS_DIRECTORY.glob(f"*/{SUPERVISOR_FILE_NAME}"):
        try:
            with _record_access():
                content = supervisor_file.read_text()
            value: object = json.loads(content)
            if not isinstance(value, dict):
                raise ValueError("Supervisor record must be an object")
            run_id, pid = value.get("run_id"), value.get("pid")
            start_time, built_image = value.get("process_start_time"), value.get("built_image")
            if (
                not isinstance(run_id, str)
                or not isinstance(pid, int)
                or not isinstance(start_time, str)
            ):
                raise ValueError("Supervisor process identity is invalid")
            if built_image is not None and not isinstance(built_image, str):
                raise ValueError("Supervisor image must be a string or null")
            records.append(SupervisorRecord(run_id, pid, start_time, built_image))
        except FileNotFoundError:
            continue
        except ValueError, TypeError:
            records.append(_get_record_of_unreadable_file(supervisor_file))

    return records


def _get_record_of_unreadable_file(supervisor_file: Path) -> SupervisorRecord:
    """A writer replaces the file atomically, so damage means no live run owns it and the sweep may remove it."""
    return SupervisorRecord(
        supervisor_file.parent.name, UNREADABLE_PID, UNREADABLE_START_TIME, None
    )


def remove_run_directory(run_id: str) -> None:
    try:
        with _record_access():
            shutil.rmtree(get_run_directory(run_id))
    except FileNotFoundError:
        return


def get_required_process_start_time(pid: int) -> str:
    start_time = get_process_start_time(pid)
    if start_time is None:
        raise ValueError(f"Process {pid} is not running")
    return start_time


def is_supervisor_alive(record: SupervisorRecord) -> bool:
    return record.pid > 0 and is_owner(record.pid, record.process_start_time)
