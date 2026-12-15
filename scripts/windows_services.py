"""Check the local Linux container engine used by native Windows backend tests."""

import os
import subprocess
import sys
import tempfile
from pathlib import Path
from threading import Event

from testing.test_database import DATABASE, START_DATABASE, needs_database_start, wait_for_database

ROOT = Path(__file__).resolve().parents[1]


def run_check(name: str, *arguments: str) -> str:
    result = subprocess.run(
        arguments, cwd=ROOT, capture_output=True, encoding="utf-8", errors="replace", timeout=300
    )
    output = result.stdout + result.stderr
    if result.returncode:
        if "SignatureDoesNotMatch" in output or "RequestTimeTooSkewed" in output:
            raise ValueError(
                "MinIO rejected the signed request. Check the system clocks and proxy settings."
            )
        if "dial tcp" in output or "connectex:" in output:
            raise ValueError(
                f"{name}: published address unreachable from Windows. Check port forwarding."
            )
        raise ValueError(
            f"{name} failed. Run the command directly for diagnostics: {subprocess.list2cmdline(arguments)}"
        )
    return result.stdout.strip()


def check_services() -> None:
    if run_check("Docker", "docker", "info", "--format", "{{.OSType}}") != "linux":
        raise ValueError("Select Linux containers on the local Docker engine.")
    if needs_database_start():
        run_check("PostgreSQL startup", *START_DATABASE)
    wait_for_database(Event())
    image = run_check("PostgreSQL image", "docker", "inspect", "--format", "{{.Image}}", DATABASE)
    with tempfile.TemporaryDirectory(dir=ROOT) as folder:
        marker = os.urandom(16).hex()
        Path(folder, "probe").write_text(marker, encoding="ascii")
        source = Path(folder).as_posix()
        if os.name == "nt" and os.environ.get("COMPOSE_CONVERT_WINDOWS_PATHS") == "1":
            source = "/" + source[0].lower() + source[2:]
        if (
            run_check(
                "Docker bind mount",
                "docker",
                "run",
                "--rm",
                "--mount",
                f"type=bind,source={source},target=/probe,readonly",
                image,
                "cat",
                "/probe/probe",
            )
            != marker
        ):
            raise ValueError("Docker bind mount did not expose the checkout contents.")

    go = ["go", "-C", "backend", "test", "-count=1"]
    run_check("PostgreSQL SQL connection", *go, "./internal/lib/testdb", "-run", "^TestOpen$")
    run_check(
        "MinIO signed request",
        *go,
        "./internal/modules/storages/internal/providers",
        "-run",
        "^TestFileOperations$/^S3$/^connects_when_the_settings_are_right$",
    )


if __name__ == "__main__":
    try:
        check_services()
    except (ValueError, OSError, subprocess.TimeoutExpired) as error:
        sys.exit(str(error))
    print("Docker bind mount, PostgreSQL and MinIO passed")
