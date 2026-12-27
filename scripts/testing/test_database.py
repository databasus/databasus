"""Lifecycle of the shared PostgreSQL server used by module tests."""

import subprocess
import sys
import time
from threading import Event

DATABASE = "backend-db-test"
START_DATABASE = [
    "docker",
    "compose",
    "up",
    "-d",
    "--no-recreate",
    "--wait",
    "--wait-timeout",
    "60",
    DATABASE,
]
CHECK_DATABASE = ["docker", "exec", DATABASE, "pg_isready", "-U", "postgres"]


def is_database_ready() -> bool:
    try:
        return subprocess.run(CHECK_DATABASE, capture_output=True, timeout=10).returncode == 0
    except subprocess.TimeoutExpired:
        return False


def needs_database_start() -> bool:
    # Docker Desktop may already be publishing a server created outside the Compose project.
    return sys.platform != "win32" or not is_database_ready()


def wait_for_database(stopping: Event) -> bool:
    deadline = time.monotonic() + 60
    while not stopping.is_set():
        if is_database_ready():
            return True
        if time.monotonic() >= deadline:
            raise ValueError(f"{DATABASE} did not accept connections")
        stopping.wait(1)
    return False
