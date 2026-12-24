import json
import re
import subprocess
import tomllib
import unittest
from pathlib import Path

from ci.workflow_jobs import get_jobs

ROOT = Path(__file__).resolve().parents[3]
E2E_TASKS = ("e2e:browser", "e2e:unit", "e2e:lifecycle")


class FrontendCiTest(unittest.TestCase):
    def setUp(self) -> None:
        self.workflow = (ROOT / ".github/workflows/ci-release.yml").read_text()

    def test_frontend_jobs_use_one_pinned_toolchain_and_frozen_installs(self) -> None:
        jobs = get_jobs(self.workflow)
        for name in ("lint-frontend", "test-frontend", "test-frontend-browser-ui"):
            self.assertRegex(jobs[name], r"uses: jdx/mise-action@[a-f0-9]{40}")
            self.assertNotRegex(jobs[name], r"actions/setup-node@|pnpm/action-setup@|node-version:")

        self.assertIn("install --frozen-lockfile", jobs["lint-frontend"])

        configuration = tomllib.loads((ROOT / "mise.toml").read_text())
        self.assertIn("node", configuration["tools"])
        self.assertIn("pnpm", configuration["tools"])
        self.assertEqual(configuration["tool_alias"]["pnpm"], "github:pnpm/pnpm")

        package = json.loads((ROOT / "frontend/package.json").read_text())
        self.assertEqual(package["packageManager"], f"pnpm@{configuration['tools']['pnpm']}")

    def test_browser_checks_cover_every_shard_on_both_architectures(self) -> None:
        job = get_jobs(self.workflow)["test-frontend-browser-ui"]
        shards = re.findall(r"- arch: (\S+)\s+shard: (\d+)", job)
        commands = re.findall(r"run: (.*test-group.*)", job)
        selected = []
        for arch, shard in shards:
            script = "\n".join(commands).replace("${{ matrix.shard }}", shard)
            groups = subprocess.check_output(
                ["bash", "-eu", "-c", 'mise() { echo "$3"; }\n' + script], text=True
            )
            selected.extend((arch, group) for group in groups.splitlines())

        self.assertCountEqual(
            selected,
            [(arch, f"browser-ui-{i}-of-3") for arch in ("amd64", "arm64") for i in range(1, 4)],
        )

    def test_browser_end_to_end_suite_installs_only_through_the_pinned_uv_and_its_lockfile(
        self,
    ) -> None:
        configuration = tomllib.loads((ROOT / "mise.toml").read_text())

        self.assertRegex(configuration["tools"]["uv"], r"^\d+\.\d+\.\d+$")

        for task_name in E2E_TASKS:
            with self.subTest(task_name=task_name):
                self.assertTrue(
                    configuration["tasks"][task_name]["run"].startswith(
                        "uv run --locked --project e2e/browser "
                    )
                )


if __name__ == "__main__":
    unittest.main()
