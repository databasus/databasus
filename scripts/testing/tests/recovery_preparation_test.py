"""Exercise the POSIX entrypoint mounted into the Linux recovery container."""

import os
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

SUITE_DIRECTORY = Path(__file__).resolve().parents[3] / "e2e/browser"


class RecoveryPreparationTest(unittest.TestCase):
    def test_loads_the_supplied_image_and_never_contacts_a_registry(self) -> None:
        for should_load_fail in (True, False):
            with self.subTest(should_load_fail=should_load_fail), TemporaryDirectory() as work:
                self.check_load(Path(work), should_load_fail)

    def check_load(self, tmp_path: Path, should_load_fail: bool) -> None:
        commands = tmp_path / "commands"
        readiness = tmp_path / "ready"
        binary_directory = tmp_path / "bin"
        binary_directory.mkdir()
        for name in ("apt-get", "rm", "chown", "chgrp", "chmod", "sleep"):
            executable = binary_directory / name
            executable.write_text("#!/bin/sh\nexit 0\n")
            executable.chmod(0o755)
        docker = binary_directory / "docker"
        docker.write_text(
            '#!/bin/sh\nprintf "%s\\n" "$*" >> "$RECOVERY_COMMANDS"\n'
            'case "$*" in\n'
            '  "info" | "image inspect sha256:fixture") exit 0;;\n'
            f'  "image load --input /postgres.tar") exit {1 if should_load_fail else 0};;\n'
            '  *) echo "unexpected registry access or image" >&2; exit 1;;\n'
            "esac\n"
        )
        docker.chmod(0o755)
        script = tmp_path / "prepare-recovery.sh"
        script.write_text(
            (SUITE_DIRECTORY / "prepare_recovery.sh")
            .read_text()
            .replace("/tmp/recovery-ready", str(readiness))
        )

        completed = subprocess.run(
            ["sh", str(script)],
            env={
                **os.environ,
                "PATH": f"{binary_directory}:{os.environ['PATH']}",
                "E2E_POSTGRES_IMAGE": "sha256:fixture",
                "RECOVERY_COMMANDS": str(commands),
            },
            capture_output=True,
            text=True,
        )

        assert (completed.returncode != 0) == should_load_fail, completed.stderr
        assert readiness.exists() != should_load_fail
        invoked_commands = commands.read_text().splitlines()
        assert invoked_commands[:2] == ["info", "image load --input /postgres.tar"]
        assert ("image inspect sha256:fixture" in invoked_commands) != should_load_fail
