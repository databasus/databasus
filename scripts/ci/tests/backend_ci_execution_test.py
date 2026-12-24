import json
import os
import shutil
import subprocess
import tempfile
import textwrap
import unittest
from dataclasses import dataclass
from pathlib import Path
from unittest.mock import patch

from testing.backend_runs import get_go_arguments
from testing.test_selection import BackendRun
from testing.tests.runner_project import create_project, get_environment

from ci.workflow_jobs import get_jobs

ROOT = Path(__file__).resolve().parents[3]
PROVIDER_PACKAGE = "databasus-backend/internal/modules/storages/internal/providers"
OTHER_PACKAGES = [
    "databasus-backend/internal/app/apptest",
    PROVIDER_PACKAGE + "/nas",
]


def get_packages(group: str) -> list[str]:
    base = group.split("-1-of-")[0]
    if group.startswith("other"):
        return OTHER_PACKAGES
    if group == "storage-providers":
        return [PROVIDER_PACKAGE]
    directory = {
        "cnpg": "e2e/postgresqlphysical/cnpg",
        "patroni": "e2e/postgresqlphysical/patroni",
        "physical": "e2e/postgresqlphysical",
        "physical-api": "physicalapitests",
        "logical": "e2e",
    }[base]
    return [
        "databasus-backend/internal/modules/backups/" + directory + "/" + child
        for child in ("first", "second")
    ]


@dataclass(frozen=True)
class BackendCiStepSpec:
    group: str
    packages: list[str]
    failing_package: str = ""
    should_prepare: bool = False
    failing_sysctl: str = ""


@dataclass(frozen=True)
class BackendCiStepRun:
    status: int
    calls: list[list[str]]
    diagnostic: str
    durations: list[str]


class BackendCiExecutionTest(unittest.TestCase):
    def run_backend_step(self, spec: BackendCiStepSpec) -> tuple[int, list[list[str]], str]:
        step_run = self.run_backend_step_with_durations(spec)
        return step_run.status, step_run.calls, step_run.diagnostic

    def run_backend_step_with_durations(self, spec: BackendCiStepSpec) -> BackendCiStepRun:
        group = spec.group
        packages = spec.packages
        failing_package = spec.failing_package
        should_prepare = spec.should_prepare
        failing_sysctl = spec.failing_sysctl
        workflow = (ROOT / ".github/workflows/ci-release.yml").read_text()
        step = get_jobs(workflow)["test-backend"].split("- name: Run Go tests\n", 1)[1]
        step = step.split("\n      - name:", 1)[0]
        script = textwrap.dedent(step.split("        run: |\n", 1)[1])
        if should_prepare:
            job = get_jobs(workflow)["test-backend"]
            self.assertNotIn("backend:pull-testcontainers", job)
            scripts: list[str] = []
            for block in job.split("      - name: ")[1:]:
                name = block.splitlines()[0]
                if name in ("Raise inotify limits for k3s", "Run Go tests"):
                    scripts.append(textwrap.dedent(block.split("        run: |\n", 1)[1]))
            script = "\n".join(scripts)
        with tempfile.TemporaryDirectory() as directory:
            workspace = Path(directory)
            backend = create_project(workspace)
            for package in get_packages(group):
                folder = backend / package.removeprefix("databasus-backend/")
                folder.mkdir(parents=True, exist_ok=True)
                index = int(group.split("-")[-3]) if "-of-" in group else 1
                names = ["TestA", "TestB"][: index - 1] + ["TestSelected"]
                (folder / "selection_test.go").write_text(
                    'package fixture; import "testing"\n'
                    + "".join(f"func {name}(t *testing.T){{}}\n" for name in names)
                )
            environment = {
                **get_environment(workspace),
                "CI": "true",
                "GITHUB_ACTIONS": "true",
                "GITHUB_JOB": "test-backend",
                "RUNNER_TEMP": directory,
                "REQUIRED_TESTS": "",
            }
            subprocess.run(
                ["python3", "scripts/run_tests.py", "--prepare-job", group],
                env=environment,
                cwd=workspace,
                capture_output=True,
                check=True,
            )
            if packages != get_packages(group):
                cache = workspace / "databasus-ci-tests.json"
                data = json.loads(cache.read_text())
                data["plans"][group]["backend"][0]["packages"] = packages
                cache.write_text(json.dumps(data))
            durations_path = workspace / "durations.tsv"
            binary = workspace / "bin"
            binary.mkdir()
            calls_path = workspace / "calls.jsonl"
            stubs = {
                "mise": 'test "$1 $2 $3" = "run test-group $TEST_GROUP" || exit 99\nexec python3 scripts/run_tests.py --group "$3"\n',
                "docker": "exit 0\n",
                "sudo": "exec python3 - \"$@\" <<'PYTHON'\n"
                "import json, os, sys\n"
                'with open(os.environ["CALLS_PATH"], "a") as calls:\n'
                '    calls.write(json.dumps(sys.argv[1:]) + "\\n")\n'
                'if os.environ["FAILING_SYSCTL"] and any(\n'
                '    argument.startswith(os.environ["FAILING_SYSCTL"] + "=") for argument in sys.argv[1:]\n'
                "):\n"
                "    sys.exit(23)\n"
                "PYTHON\n",
                "go": 'case "$3" in run) exit 99;; list) exit;; esac\nshift 2\n'
                + "exec python3 - \"$@\" <<'PYTHON'\n"
                "import json, os, sys\n"
                'with open(os.environ["CALLS_PATH"], "a") as calls:\n'
                '    calls.write(json.dumps(sys.argv[1:]) + "\\n")\n'
                'sys.argv[1:] = ["databasus-backend/"+arg[2:] if arg.startswith("./") else arg for arg in sys.argv[1:]]\n'
                'is_failing = os.environ["FAILING_PACKAGE"] in sys.argv[1:]\n'
                'action = "fail" if is_failing else "pass"\n'
                'print(json.dumps({"Action": action, "Package": os.environ["SELECTED_PACKAGES"].splitlines()[0], '
                '"Test": "TestSelected", "Elapsed": 4.5}))\n'
                "if is_failing:\n"
                "    sys.exit(17)\n"
                "PYTHON\n",
            }
            for name, body in stubs.items():
                executable = binary / name
                executable.write_text("#!/bin/sh\n" + body)
                executable.chmod(0o755)

            invocation = subprocess.run(
                ["bash", "-euo", "pipefail", "-c", script],
                cwd=workspace,
                env={
                    **environment,
                    "REAL_GO": shutil.which("go") or "go",
                    "REAL_BACKEND": str(ROOT / "backend"),
                    "PATH": f"{binary}:{os.environ['PATH']}",
                    "CALLS_PATH": str(calls_path),
                    "SELECTED_PACKAGES": "\n".join(packages),
                    "FAILING_PACKAGE": failing_package,
                    "FAILING_SYSCTL": failing_sysctl,
                    "TEST_GROUP": group,
                    "TMPDIR": directory,
                    "CI": "true",
                    "DURATIONS_FILE": str(durations_path),
                },
                capture_output=True,
                text=True,
                timeout=20,
            )
            calls: list[list[str]] = []
            if calls_path.exists():
                for line in calls_path.read_text().splitlines():
                    arguments: object = json.loads(line)
                    assert isinstance(arguments, list) and all(
                        isinstance(argument, str) for argument in arguments
                    )
                    calls.append(
                        [
                            "databasus-backend/" + arg[2:] if arg.startswith("./") else arg
                            for arg in arguments
                        ]
                    )
            durations = durations_path.read_text().splitlines() if durations_path.exists() else []

        return BackendCiStepRun(invocation.returncode, calls, invocation.stderr, durations)

    def test_records_the_durations_of_every_group_when_its_tests_pass_or_fail(self) -> None:
        for group, packages in (
            ("storage-providers", [PROVIDER_PACKAGE]),
            ("other-1-of-3", OTHER_PACKAGES),
            ("cnpg-1-of-5", get_packages("cnpg-1-of-5")),
            ("physical-1-of-3", get_packages("physical-1-of-3")),
            ("logical", get_packages("logical")),
        ):
            for failing_package in ("", packages[0]):
                with self.subTest(group=group, failing_package=failing_package):
                    step_run = self.run_backend_step_with_durations(
                        BackendCiStepSpec(
                            group=group, packages=packages, failing_package=failing_package
                        )
                    )

                    self.assertEqual(
                        step_run.status, 1 if failing_package else 0, step_run.diagnostic
                    )
                    self.assertEqual(step_run.calls[0][:2], ["test", "-json"])
                    action = "fail" if failing_package else "pass"
                    self.assertEqual(
                        step_run.durations,
                        [f"{packages[0]}\tTestSelected\t{action}\t4.50"],
                    )

                    if group == "storage-providers" and not failing_package:
                        self.assertEqual(len(step_run.calls), 1)
                        command = step_run.calls[0]
                        for flag in ("-p=1", "-parallel=1", "-count=1", "-race"):
                            self.assertIn(flag, command)

                        self.assertEqual(
                            [arg for arg in command if arg.startswith("databasus-")], packages
                        )

    def test_uploads_the_durations_of_each_architecture_and_group_even_after_a_failure(
        self,
    ) -> None:
        workflow = (ROOT / ".github/workflows/ci-release.yml").read_text()
        job = get_jobs(workflow)["test-backend"]
        tests_step = job.split("- name: Run Go tests\n", 1)[1].split("\n      - name:", 1)[0]
        upload_step = job.split("- name: Upload test durations\n", 1)[1].split(
            "\n      - name:", 1
        )[0]

        self.assertIn("DURATIONS_FILE: ${{ runner.temp }}/backend-durations.tsv", tests_step)
        self.assertIn("if: always()", upload_step)
        self.assertIn("uses: actions/upload-artifact@", upload_step)
        self.assertIn("name: backend-durations-${{ matrix.arch }}-${{ matrix.group }}", upload_step)
        self.assertIn("path: ${{ runner.temp }}/backend-durations.tsv", upload_step)

    def test_runs_each_group_selection_once_with_bounded_parallelism(self) -> None:
        for group in (
            "patroni-1-of-6",
            "logical",
        ):
            with self.subTest(group=group):
                status, calls, diagnostic = self.run_backend_step(
                    BackendCiStepSpec(group=group, packages=get_packages(group))
                )

                self.assertEqual(status, 0, diagnostic)
                self.assertEqual(len(calls), 1)
                self.assertIn("-p=8", calls[0])
                self.assertIn("-parallel=2", calls[0])
                self.assertIn("-race", calls[0])
                self.assertIn("-count=1", calls[0])
                self.assertIn("-timeout", calls[0])
                self.assertIn("35m", calls[0])
                self.assertCountEqual(
                    [arg for arg in calls[0] if arg.startswith("databasus-")], get_packages(group)
                )
                self.assertNotIn(PROVIDER_PACKAGE, calls[0])
                if "-of-" in group:
                    self.assertIn("-run", calls[0])
                    self.assertIn("^(TestSelected)$", calls[0])
                else:
                    self.assertIn("^(TestSelected)$", calls[0])

    def test_other_shards_cap_package_concurrency_to_four(self) -> None:
        for group in ("other-1-of-3", "other-2-of-3", "other-3-of-3"):
            with self.subTest(group=group):
                status, calls, diagnostic = self.run_backend_step(
                    BackendCiStepSpec(group=group, packages=get_packages(group))
                )

                self.assertEqual(status, 0, diagnostic)
                self.assertEqual(len(calls), 1)
                self.assertIn("-p=4", calls[0])
                self.assertIn("-parallel=2", calls[0])
                self.assertIn("-race", calls[0])
                self.assertIn("-count=1", calls[0])
                self.assertIn("-timeout", calls[0])
                self.assertIn("35m", calls[0])
                self.assertCountEqual(
                    [arg for arg in calls[0] if arg.startswith("databasus-")], get_packages(group)
                )
                self.assertNotIn(PROVIDER_PACKAGE, calls[0])
                self.assertIn("-run", calls[0])
                self.assertIn("^(TestSelected)$", calls[0])

    def test_cnpg_runs_four_scenarios_at_once_and_keeps_race_detection_and_selection(
        self,
    ) -> None:
        status, calls, diagnostic = self.run_backend_step(
            BackendCiStepSpec(group="cnpg-1-of-5", packages=get_packages("cnpg-1-of-5"))
        )

        self.assertEqual(status, 0, diagnostic)
        self.assertEqual(len(calls), 1)
        self.assertEqual(
            [argument for argument in calls[0] if argument.startswith("-parallel")],
            ["-parallel=4"],
        )
        self.assertIn("-race", calls[0])
        self.assertIn("-count=1", calls[0])
        self.assertIn("-run", calls[0])
        self.assertIn("^(TestSelected)$", calls[0])
        self.assertCountEqual(
            [argument for argument in calls[0] if argument.startswith("databasus-")],
            get_packages("cnpg-1-of-5"),
        )

    def test_physical_shards_run_two_version_packages_at_once(self) -> None:
        status, calls, diagnostic = self.run_backend_step(
            BackendCiStepSpec(group="physical-1-of-3", packages=get_packages("physical-1-of-3"))
        )

        self.assertEqual(status, 0, diagnostic)
        self.assertEqual(len(calls), 1)
        self.assertEqual(
            [argument for argument in calls[0] if argument.startswith("-p=")], ["-p=2"]
        )
        self.assertIn("-parallel=2", calls[0])
        self.assertIn("-race", calls[0])
        self.assertIn("^(TestSelected)$", calls[0])
        self.assertCountEqual(
            [argument for argument in calls[0] if argument.startswith("databasus-")],
            get_packages("physical-1-of-3"),
        )

    def test_physical_api_shards_run_two_packages_at_once(self) -> None:
        status, calls, diagnostic = self.run_backend_step(
            BackendCiStepSpec(
                group="physical-api-1-of-4", packages=get_packages("physical-api-1-of-4")
            )
        )

        self.assertEqual(status, 0, diagnostic)
        self.assertEqual(len(calls), 1)
        self.assertIn("-p=2", calls[0])
        self.assertIn("-parallel=2", calls[0])
        self.assertIn("-race", calls[0])
        self.assertCountEqual(
            [argument for argument in calls[0] if argument.startswith("databasus-")],
            get_packages("physical-api-1-of-4"),
        )

    def test_raises_inotify_limits_only_for_cnpg_shards(self) -> None:
        workflow = (ROOT / ".github/workflows/ci-release.yml").read_text()
        step = get_jobs(workflow)["test-backend"].split(
            "- name: Raise inotify limits for k3s\n", 1
        )[1]
        step = step.split("\n      - name:", 1)[0]

        self.assertIn("if: startsWith(matrix.group, 'cnpg-')", step)
        self.assertIn("sudo sysctl -w fs.inotify.max_user_instances=", step)
        self.assertIn("sudo sysctl -w fs.inotify.max_user_watches=", step)

    def test_prepares_both_inotify_limits_before_go_and_stops_on_each_failure(self) -> None:
        limits = ["fs.inotify.max_user_instances", "fs.inotify.max_user_watches"]
        for failing_limit in ("", *limits):
            with self.subTest(failing_limit=failing_limit):
                status, calls, diagnostic = self.run_backend_step(
                    BackendCiStepSpec(
                        group="cnpg-1-of-5",
                        packages=get_packages("cnpg-1-of-5"),
                        should_prepare=True,
                        failing_sysctl=failing_limit,
                    )
                )

                self.assertEqual(status, 23 if failing_limit else 0, diagnostic)
                limit_count = limits.index(failing_limit) + 1 if failing_limit else 2
                self.assertEqual(len(calls), limit_count if failing_limit else 3)
                for arguments, limit in zip(calls, limits, strict=False):
                    self.assertEqual(arguments[:2], ["sysctl", "-w"])
                    self.assertTrue(arguments[2].startswith(limit + "="))
                if not failing_limit:
                    self.assertIn("test", calls[-1])

    def test_propagates_provider_and_shard_failures(self) -> None:
        for group, packages in (
            ("storage-providers", [PROVIDER_PACKAGE]),
            ("other-1-of-3", OTHER_PACKAGES),
            ("cnpg-1-of-5", get_packages("cnpg-1-of-5")),
        ):
            with self.subTest(group=group):
                status, calls, diagnostic = self.run_backend_step(
                    BackendCiStepSpec(group=group, packages=packages, failing_package=packages[0])
                )

                self.assertEqual(status, 1, diagnostic)
                self.assertEqual(len(calls), 1)

    def test_rejects_incorrect_provider_package_selections(self) -> None:
        for packages in ([], OTHER_PACKAGES, [PROVIDER_PACKAGE, *OTHER_PACKAGES]):
            with self.subTest(packages=packages):
                status, calls, diagnostic = self.run_backend_step(
                    BackendCiStepSpec(group="storage-providers", packages=packages)
                )

                self.assertNotEqual(status, 0, diagnostic)
                self.assertEqual(calls, [])

    def test_bounds_windows_ci_go_parallelism(self) -> None:
        run = BackendRun("other", ("./internal/lib/config",))
        with patch("testing.backend_runs.os.name", "nt"), patch.dict(os.environ, {"CI": "true"}):
            for group, expected in (
                ("other-1-of-3", ("-p=2", "-parallel=2")),
                ("logical", ("-p=2", "-parallel=2")),
                ("storage-providers", ("-p=1", "-parallel=1")),
            ):
                with self.subTest(group=group):
                    arguments = get_go_arguments(run, group)

                    for flag in (*expected, "-race", "-failfast", "-timeout", "35m"):
                        self.assertIn(flag, arguments)
