import json
import os
import re
import shutil
import signal
import subprocess
import tempfile
import time
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

from ci.pattern_match import get_required_match

from testing.test_selection import select_group, select_groups


def get_inventory() -> SimpleNamespace:
    return json.loads(
        subprocess.check_output(
            ["go", "-C", "backend", "run", "./tools/testplatform", "-inventory"], cwd=ROOT
        ),
        object_hook=lambda item: SimpleNamespace(**item),
    )


ROOT = Path(__file__).resolve().parents[3]
TIMEOUT = 30
# A run started in the background, such as a suite of the full test run, ignores SIGINT, and bash
# cannot trap a signal ignored when it starts, so the interrupted command gets the default back.
DEFAULT_INTERRUPT_COMMAND = ("env", "--default-signal=INT")


class PackageCoverageTest(unittest.TestCase):
    def test_pins_go_when_ci_collects_real_package_coverage(self) -> None:
        workflow = (ROOT / ".github/workflows/ci-release.yml").read_text()
        job = get_required_match(
            r"^  test-scripts:\n(.*?)(?=^  [a-zA-Z0-9_-]+:|\Z)", workflow, re.M | re.S
        ).group(1)
        tools = get_required_match(r"install_args:\s*['\"]?([^'\"\n]+)", job).group(1).split()
        self.assertIn("go", tools)
        self.assertIn("shellcheck", tools)
        self.assertRegex(job, r"jdx/mise-action@[a-f0-9]{40}")
        self.assertIn("mise run test-group scripts", job)

    def test_backend_test_job_installs_the_linter_its_tests_run(self) -> None:
        workflow = (ROOT / ".github/workflows/ci-release.yml").read_text()
        for job_name in ("test-backend", "test-backend-windows"):
            with self.subTest(job=job_name):
                job = get_required_match(
                    rf"^  {job_name}:\n(.*?)(?=^  [a-zA-Z0-9_-]+:|\Z)", workflow, re.M | re.S
                ).group(1)
                tools = (
                    get_required_match(r"install_args:\s*['\"]?([^'\"\n]+)", job).group(1).split()
                )
                self.assertIn("golangci-lint", tools)

    def test_no_backend_package_runs_browser_scenarios(self) -> None:
        with self.assertRaisesRegex(ValueError, "unknown"):
            select_group("browser-e2e")

        workflow = (ROOT / ".github/workflows/ci-release.yml").read_text()
        job = get_required_match(
            r"^  test-backend:\n(.*?)(?=^  [a-zA-Z0-9_-]+:|\Z)", workflow, re.M | re.S
        ).group(1)
        self.assertNotIn("browser", job)

        go_files_naming_playwright = [
            str(path)
            for path in (ROOT / "backend").rglob("*.go")
            if "playwright" in path.read_text(errors="replace").lower()
        ]
        self.assertEqual(go_files_naming_playwright, [])

    def test_every_package_except_the_upgrade_test_belongs_to_exactly_one_group(self) -> None:
        groups = (
            "physical",
            "patroni",
            "cnpg",
            "logical",
            "physical-api",
            "agent-e2e",
            "storage-providers",
            "other",
        )
        inventory = get_inventory()
        selections = {
            group: {
                test.package.replace("./", "databasus-backend/")
                for test in vars(inventory.groups)[group]
                if not getattr(test, "exclusion", "")
            }
            for group in groups
        }
        module_packages = subprocess.check_output(
            [
                "go",
                "list",
                "-f",
                "{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}",
                "./...",
            ],
            cwd=ROOT / "backend",
            text=True,
        ).splitlines()
        all_packages = [
            package
            for package in module_packages
            if not re.match(r"databasus-backend/e2e/upgrade(/|$)", package)
        ]

        self.assertEqual(set(all_packages), set().union(*selections.values()))
        self.assertEqual(len(all_packages), sum(len(packages) for packages in selections.values()))
        provider = "databasus-backend/internal/modules/storages/internal/providers"
        self.assertEqual(selections["storage-providers"], {provider})
        self.assertNotIn(provider, selections["other"])
        self.assertIn(provider + "/nas", selections["other"])
        self.assertIn("databasus-backend/migrations", selections["other"])
        self.assertIn("databasus-backend/tools/archlint", selections["other"])
        patroni = "databasus-backend/internal/modules/backups/e2e/postgresqlphysical/patroni"
        self.assertEqual(selections["patroni"], {patroni})
        self.assertNotIn(patroni, selections["physical"])
        cnpg = "databasus-backend/internal/modules/backups/e2e/postgresqlphysical/cnpg"
        self.assertEqual(selections["cnpg"], {cnpg})
        self.assertNotIn(cnpg, selections["physical"])
        self.assertIn(
            "databasus-backend/internal/modules/backups/e2e/postgresqlphysical/pg18",
            selections["physical"],
        )

    def test_upgrade_step_selects_the_upgrade_test_with_its_comparison_helper(self) -> None:
        upgrade_task = (ROOT / "mise-tasks/backend/test-upgrade").read_text()

        self.assertIn("./e2e/upgrade/...", upgrade_task)


class UpgradeTaskImageTest(unittest.TestCase):
    def start_upgrade_task(
        self, extra_environment: dict[str, str]
    ) -> tuple[subprocess.Popen[str], Path]:
        workspace = Path(tempfile.mkdtemp(prefix="test-upgrade-"))
        self.addCleanup(shutil.rmtree, workspace, ignore_errors=True)
        calls_path = workspace / "calls"
        calls_path.touch()
        stubs = {
            "git": "echo v9.9.9\n",
            "docker": f'echo "docker $*" >>"{calls_path}"\n',
            "go": (
                f'echo "go image=$DATABASUS_IMAGE" >>"{calls_path}"\n'
                'sleep "${STUB_GO_SECONDS:-0}"\n'
                'exit "${STUB_GO_EXIT_STATUS:-0}"\n'
            ),
        }

        for name, body in stubs.items():
            stub_path = workspace / name
            stub_path.write_text("#!/usr/bin/env bash\n" + body)
            stub_path.chmod(0o755)

        environment = {
            **os.environ,
            "PATH": f"{workspace}:{os.environ['PATH']}",
            **extra_environment,
        }
        environment.pop("DATABASUS_TEST_RUN_ID", None)
        task = subprocess.Popen(
            [*DEFAULT_INTERRUPT_COMMAND, "bash", str(ROOT / "mise-tasks/backend/test-upgrade")],
            cwd=workspace,
            env=environment,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            start_new_session=True,
        )
        self.addCleanup(self.stop_task, task)

        return task, calls_path

    def stop_task(self, task: subprocess.Popen[str]) -> None:
        if task.poll() is None:
            os.killpg(task.pid, signal.SIGKILL)
        task.communicate()

    def run_upgrade_task(self, extra_environment: dict[str, str]) -> tuple[int, list[str], str]:
        task, calls_path = self.start_upgrade_task(extra_environment)
        output, _ = task.communicate(timeout=TIMEOUT)

        return task.returncode, calls_path.read_text().splitlines(), output

    def get_built_image(self, calls: list[str]) -> str:
        build_call = next(call for call in calls if call.startswith("docker build"))
        built_image = build_call.removeprefix("docker build --tag ").removesuffix(" ..")
        self.assertRegex(built_image, r"^databasus-upgrade-test:[0-9]+-[0-9]+-[0-9]+$")

        return built_image

    def test_builds_tests_and_removes_an_image_unique_to_the_run(self) -> None:
        exit_status, calls, output = self.run_upgrade_task({"DATABASUS_IMAGE": ""})

        self.assertEqual(exit_status, 0)
        built_image = self.get_built_image(calls)
        self.assertIn(built_image, output)
        self.assertEqual(
            calls,
            [
                f"docker build --tag {built_image} ..",
                f"go image={built_image}",
                f"docker image rm {built_image}",
            ],
        )

    def test_overlapping_runs_build_different_images(self) -> None:
        _, first_calls, first_output = self.run_upgrade_task({"DATABASUS_IMAGE": ""})
        _, second_calls, second_output = self.run_upgrade_task({"DATABASUS_IMAGE": ""})
        first_image = self.get_built_image(first_calls)
        second_image = self.get_built_image(second_calls)

        self.assertNotEqual(first_image, second_image)
        self.assertIn(first_image, first_output)
        self.assertNotIn(second_image, first_output)
        self.assertIn(second_image, second_output)

    def test_removes_the_built_image_when_the_test_fails(self) -> None:
        exit_status, calls, _ = self.run_upgrade_task(
            {"DATABASUS_IMAGE": "", "STUB_GO_EXIT_STATUS": "1"}
        )

        self.assertNotEqual(exit_status, 0)
        self.assertEqual(calls[-1], f"docker image rm {self.get_built_image(calls)}")

    def test_removes_the_built_image_when_the_test_is_interrupted(self) -> None:
        task, calls_path = self.start_upgrade_task({"DATABASUS_IMAGE": "", "STUB_GO_SECONDS": "60"})
        deadline = time.monotonic() + TIMEOUT
        while "go image=" not in calls_path.read_text():
            self.assertLess(time.monotonic(), deadline, "the upgrade test did not start")
            time.sleep(0.05)

        os.killpg(task.pid, signal.SIGINT)
        task.communicate(timeout=TIMEOUT)

        self.assertNotEqual(task.returncode, 0)
        calls = calls_path.read_text().splitlines()
        self.assertEqual(calls[-1], f"docker image rm {self.get_built_image(calls)}")

    def test_tests_a_named_image_without_building_or_removing_it(self) -> None:
        for extra_environment in ({}, {"STUB_GO_EXIT_STATUS": "1"}):
            with self.subTest(environment=extra_environment):
                _, calls, _ = self.run_upgrade_task(
                    {"DATABASUS_IMAGE": "named:image", **extra_environment}
                )

                self.assertEqual(calls, ["go image=named:image"])


class ShardSelectionTest(unittest.TestCase):
    @patch.dict(os.environ, CI="true")
    def test_selects_every_eligible_pair_once_with_consistent_weights(self) -> None:
        inventory = get_inventory()
        selections = select_groups([name for name in vars(inventory.groups) if "-of-" in name], [])
        weights = {
            name: int(seconds)
            for line in (ROOT / "backend/test-shard-weights.txt").read_text().splitlines()
            if line and not line.startswith("#")
            for seconds, name in [line.split()]
        }
        for base, count in {
            "physical": 3,
            "patroni": 6,
            "cnpg": 5,
            "physical-api": 4,
            "other": 3,
        }.items():
            eligible = [
                test for test in vars(inventory.groups)[base] if not getattr(test, "exclusion", "")
            ]
            loads = [0] * count
            shards: list[set[str]] = [set() for _ in loads]
            for name in sorted(
                {test.name for test in eligible}, key=lambda name: (-weights.get(name, 1), name)
            ):
                index = loads.index(min(loads))
                shards[index].add(name)
                loads[index] += weights.get(name, 1)
            for index, names in enumerate(shards, 1):
                group = f"{base}-{index}-of-{count}"
                with self.subTest(group=group):
                    self.assertCountEqual(
                        vars(inventory.groups)[group],
                        [test for test in eligible if test.name in names],
                    )
                    selection = selections[group]
                    actual = [
                        (test.package, test.name)
                        for run in selection.backend
                        for test in vars(inventory.groups)[base]
                        if test.package in run.packages
                        and re.search(run.pattern, test.name)
                        and not (run.skip and re.search(run.skip, test.name))
                    ]
                    self.assertCountEqual(
                        actual,
                        [(test.package, test.name) for test in eligible if test.name in names],
                    )
                    if base in ("patroni", "cnpg"):
                        scenarios = {
                            test.name for test in eligible if re.search(r"Postgres\d+$", test.name)
                        }
                        self.assertTrue(names.intersection(scenarios))
                        self.assertFalse(scenarios.difference(weights))
        for name in ("other-0-of-3", "physical-4-of-3", "cnpg-1-of-7", "unknown"):
            with self.assertRaises(ValueError):
                select_group(name)

    def test_selects_valid_lifecycle_shards_and_rejects_invalid_ones(self) -> None:
        valid_shards = [
            (f"lifecycle-{group_name}-{shard_index}-of-2", f"lifecycle-{group_name}")
            for group_name in ("failures", "interruption", "isolation")
            for shard_index in (1, 2)
        ]
        selections = select_groups([name for name, _ in valid_shards], [])

        for shard_name, lifecycle_suite in valid_shards:
            with self.subTest(group=shard_name):
                selected = selections[shard_name]
                self.assertEqual(selected.group, shard_name)
                self.assertEqual(selected.suites, [lifecycle_suite])
                self.assertEqual(selected.backend, [])

        for invalid_shard in (
            "lifecycle-failures-0-of-2",
            "lifecycle-failures-3-of-2",
            "lifecycle-failures-1-of-0",
            "lifecycle-failures-01-of-2",
            "lifecycle-failures-a-of-2",
            "lifecycle-unknown-1-of-2",
        ):
            with self.subTest(group=invalid_shard), self.assertRaises(ValueError):
                select_group(invalid_shard)
