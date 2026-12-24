import re
import unittest
from pathlib import Path

from ci.workflow_jobs import get_jobs, get_steps

WORKFLOW = Path(__file__).resolve().parents[3] / ".github/workflows/ci-release.yml"


class ArtifactTransferTest(unittest.TestCase):
    def test_artifact_retries_are_bounded_and_the_last_failure_is_fatal(self) -> None:
        jobs = get_jobs(WORKFLOW.read_text())
        for direction in ("upload", "download"):
            transfer = f"{direction}-artifact"
            callers = [name for name, job in jobs.items() if f"id: {transfer}-" in job]
            self.assertIn("build-desktop" if direction == "upload" else "release", callers)

            for name in callers:
                with self.subTest(job=name, direction=direction):
                    attempts = [
                        step for step in get_steps(jobs[name]) if f"id: {transfer}-" in step
                    ]
                    self.assertEqual(len(attempts), 3)
                    for index, step in enumerate(attempts):
                        self.assertRegex(step, rf"uses: actions/{transfer}@[a-f0-9]{{40}}\b")
                        self.assertIn("timeout-minutes:", step)
                        self.assertEqual("continue-on-error: true" in step, index < 2)
                        conditions = re.findall(r"^\s+if: (.+)$", step, re.M)
                        self.assertEqual(
                            conditions,
                            [f"steps.{transfer}-{index}.outcome == 'failure'"] if index else [],
                        )
