import subprocess
import tempfile
import unittest
from pathlib import Path
from threading import Event
from unittest.mock import patch

import windows_services


class NativeServicesTest(unittest.TestCase):
    def test_prepares_database_and_checks_the_published_services(self) -> None:
        for ready in (True, False):
            with self.subTest(ready=ready):
                self.check_startup(ready)

    def check_startup(self, ready: bool) -> None:
        commands: list[tuple[str, ...]] = []

        def execute(
            arguments: list[str] | tuple[str, ...], **options: object
        ) -> subprocess.CompletedProcess[str]:
            commands.append(tuple(arguments))
            if "pg_isready" in arguments and len(commands) == 2 and not ready:
                return subprocess.CompletedProcess(arguments, 1, "", "")
            output = "linux"
            if arguments[:2] == ("docker", "run"):
                output = next(root.glob("*/probe")).read_text()
            return subprocess.CompletedProcess(arguments, 0, output, "")

        with (
            tempfile.TemporaryDirectory() as work,
            patch.object(subprocess, "run", side_effect=execute),
            patch("testing.test_database.sys.platform", "win32"),
        ):
            root = Path(work)
            with patch.object(windows_services, "ROOT", root):
                windows_services.check_services()
            self.assertEqual(list(root.iterdir()), [])
        self.assertEqual(
            [cmd for cmd in commands if cmd[1] == "compose"],
            [] if ready else [tuple(windows_services.START_DATABASE)],
        )
        self.assertEqual(
            commands[1], ("docker", "exec", "backend-db-test", "pg_isready", "-U", "postgres")
        )
        self.assertEqual(commands[1], commands[2 if ready else 3])
        self.assertIn("^TestOpen$", commands[-2])
        self.assertIn("TestFileOperations", commands[-1][-1])

    def test_service_failures_are_distinguishable(self) -> None:
        for name, output, message in (
            ("Docker bind mount", "permission denied", "bind mount"),
            ("MinIO", "SignatureDoesNotMatch", "signed request"),
            ("SQL", "dial tcp", "unreachable"),
        ):
            with (
                self.subTest(name=name),
                patch.object(
                    subprocess, "run", return_value=subprocess.CompletedProcess([], 1, "", output)
                ),
                self.assertRaisesRegex(ValueError, message),
            ):
                windows_services.run_check(name, "command")

    def test_rechecks_postgres_when_docker_exec_times_out(self) -> None:
        responses = [subprocess.TimeoutExpired("docker", 10), subprocess.CompletedProcess([], 0)]
        with patch.object(subprocess, "run", side_effect=responses) as probe:
            self.assertTrue(windows_services.wait_for_database(Event()))
        self.assertEqual(probe.call_count, 2)

    def test_waits_until_postgres_accepts_connections_after_compose_returns(self) -> None:
        stopping = Event()

        def probe(command: list[str], **kwargs: object) -> subprocess.CompletedProcess[str]:
            self.assertIn("pg_isready", command)
            if not attempts and cancellation:
                stopping.set()
            attempts.append(command)
            return subprocess.CompletedProcess(command, int(len(attempts) == 1))

        for cancellation in (False, True):
            attempts: list[list[str]] = []
            with patch.object(subprocess, "run", side_effect=probe):
                self.assertEqual(windows_services.wait_for_database(stopping), not cancellation)
            self.assertEqual(len(attempts), 1 if cancellation else 2)
