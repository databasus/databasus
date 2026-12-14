import unittest
from pathlib import Path
from unittest.mock import patch

from testing.backend_runs import get_go_arguments
from testing.test_selection import BackendRun

ROOT = Path(__file__).resolve().parents[3]


# No test run can notice a missing race detector by failing, so these pin where the flag stays.
class RaceDetectorInCiTest(unittest.TestCase):
    def test_ci_test_groups_run_with_the_race_detector(self) -> None:
        workflow = (ROOT / ".github/workflows/ci-release.yml").read_text()

        self.assertIn('mise run test-group "$TEST_GROUP"', workflow)
        run = BackendRun("logical", ("./internal/example",))
        for ci in ("true", ""):
            with patch.dict("os.environ", CI=ci):
                self.assertEqual("-race" in get_go_arguments(run, "logical"), bool(ci))

    def test_commands_shared_with_ci_add_the_race_detector_only_under_ci(self) -> None:
        shared_commands = {
            "agent:test": (ROOT / "mise-tasks/agent/test").read_text(),
            "agent:e2e-podman": (ROOT / "mise-tasks/agent/e2e-podman").read_text(),
            "agent:e2e": (ROOT / "mise-tasks/agent/e2e").read_text(),
        }

        for name, command in shared_commands.items():
            with self.subTest(command=name):
                self.assertIn("go test ${CI:+-race} ", command)
                self.assertNotIn("go test -race", command)
                self.assertNotRegex(command, r"go test -(?!-)")


if __name__ == "__main__":
    unittest.main()
