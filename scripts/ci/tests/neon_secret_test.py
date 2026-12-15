import json
import os
import re
import subprocess
import sys
import tempfile
import unittest
from dataclasses import dataclass
from pathlib import Path

from testing.tests.runner_project import create_project, get_environment

from ci.workflow_jobs import get_jobs, get_steps

ROOT = Path(__file__).resolve().parents[3]


@dataclass(frozen=True)
class GroupSecrets:
    group: str
    secret_variables: tuple[str, ...]
    required_variable: str


# Each Neon test receives its secrets and its required flag only in the group that runs it.
GROUP_SECRETS = (
    GroupSecrets("logical", ("TEST_NEON_DATABASE_URL",), "TEST_IS_NEON_REQUIRED"),
    GroupSecrets(
        "storage-providers",
        (
            "TEST_NEON_S3_ENDPOINT",
            "TEST_NEON_S3_REGION",
            "TEST_NEON_S3_BUCKET",
            "TEST_NEON_S3_ACCESS_KEY",
            "TEST_NEON_S3_SECRET_KEY",
        ),
        "TEST_IS_NEON_S3_REQUIRED",
    ),
)
GROUP_CONDITIONED_VALUE = re.compile(
    r"^\$\{\{ matrix\.group == '(?P<group>[a-z0-9-]+)' && (?P<value>[^|]+?) \|\| '' \}\}$"
)


def get_step_environment(step: str) -> dict[str, str]:
    environment_block = re.search(r"^        env:\n((?:          [^\n]*\n|\s*\n)*)", step, re.M)
    if environment_block is None:
        return {}

    environment: dict[str, str] = {}
    for line in environment_block.group(1).splitlines():
        variable = re.match(r"^          ([A-Z0-9_]+): (.+)$", line)
        if variable is not None:
            environment[variable.group(1)] = variable.group(2).strip()

    return environment


def evaluate_for_group(expression: str, group: str) -> str:
    conditioned = GROUP_CONDITIONED_VALUE.match(expression)
    if conditioned is None:
        raise AssertionError(f"not a value conditioned on one matrix group: {expression}")

    return conditioned.group("value") if conditioned.group("group") == group else "''"


class NeonSecretsTest(unittest.TestCase):
    def setUp(self) -> None:
        self.workflow = (ROOT / ".github/workflows/ci-release.yml").read_text()
        self.job = get_jobs(self.workflow)["test-backend"]
        self.groups = sorted(set(re.findall(r"^          - group: (\S+)$", self.job, re.M)))
        self.go_test_step = next(
            step for step in get_steps(self.job) if step.startswith("      - name: Run Go tests\n")
        )

    def test_names_each_secret_only_in_the_go_test_step(self) -> None:
        job_header = self.job.split("    steps:\n", 1)[0]

        for group_secrets in GROUP_SECRETS:
            for variable in group_secrets.secret_variables:
                with self.subTest(variable=variable):
                    secret_reference = f"secrets.{variable}"

                    self.assertEqual(1, self.workflow.count(secret_reference))
                    self.assertIn(secret_reference, self.go_test_step)
                    self.assertNotIn(variable, job_header)

    def test_gives_each_secret_and_requirement_only_to_its_group(self) -> None:
        environment = get_step_environment(self.go_test_step)

        for group_secrets in GROUP_SECRETS:
            self.assertIn(group_secrets.group, self.groups)

            for group in self.groups:
                is_owning_group = group == group_secrets.group

                for variable in group_secrets.secret_variables:
                    with self.subTest(variable=variable, group=group):
                        secret_value = evaluate_for_group(environment[variable], group)

                        self.assertEqual(
                            f"secrets.{variable}" if is_owning_group else "''", secret_value
                        )

                with self.subTest(variable=group_secrets.required_variable, group=group):
                    is_required = evaluate_for_group(
                        environment[group_secrets.required_variable], group
                    )

                    self.assertEqual("'true'" if is_owning_group else "''", is_required)

    def test_mise_preserves_the_neon_settings_supplied_by_the_job(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            checkout = Path(directory)
            for name in ("mise.toml", "mise.lock", ".env.example"):
                (checkout / name).write_bytes((ROOT / name).read_bytes())
            (checkout / ".env").write_bytes((ROOT / ".env.example").read_bytes())

            for group in GROUP_SECRETS:
                with self.subTest(group=group.group):
                    variables = (*group.secret_variables, group.required_variable)
                    result = subprocess.run(
                        [
                            "mise",
                            "exec",
                            "--",
                            sys.executable,
                            "-c",
                            "import os, sys; sys.exit(any(os.getenv(key) != 'true' for key in sys.argv[1:]))",
                            *variables,
                        ],
                        cwd=checkout,
                        env={
                            **get_environment(checkout),
                            **dict.fromkeys(variables, "true"),
                            "MISE_TRUSTED_CONFIG_PATHS": directory,
                            "MISE_AUTO_INSTALL": "false",
                        },
                        capture_output=True,
                        text=True,
                        timeout=30,
                    )

                    self.assertEqual(result.returncode, 0, result.stderr)

    def test_requires_the_service_subtests_on_each_architecture(self) -> None:
        step = next(
            step
            for step in get_steps(self.job)
            if "Select required tests before preparation" in step
        )
        self.assertIn("REQUIRED_TESTS: >-", self.job.split("    steps:", 1)[0])
        self.assertIn("scripts/run_tests.py --prepare-job ${{ matrix.group }}", step)
        declarations = self.job.split("REQUIRED_TESTS: >-", 1)[1].strip().splitlines()[:2]
        for group, check in {
            "logical": "./internal/modules/backups/e2e/postgresql/neon:TestBackupAndRestoreOnNeon/restores_every_backup_of_the_owner_and_a_limited_user_into_a_new_database_and_over_the_source",
            "storage-providers": "./internal/modules/storages/internal/providers:TestNeonObjectStorage/saves,_reads_and_deletes_files_with_nothing_left_behind_on_Neon",
        }.items():
            for arch in ("amd64", "arm64"):
                with self.subTest(group=group, arch=arch):
                    self.assertIn(f"- group: {group}\n            arch: {arch}", self.job)
                    required = [
                        evaluate_for_group(line.strip(), group).strip("'") for line in declarations
                    ]
                    checks = list(filter(bool, required))
                    self.assertEqual(checks, [check])
            self.check_required_result(group, check)

    def check_required_result(self, group: str, check: str) -> None:
        package, child = check.split(":")
        parent = child.split("/")[0]
        path = "databasus-backend/" + package[2:]
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            target = create_project(root) / package
            target.mkdir(parents=True)
            (target / "neon_test.go").write_text(
                f'package neon; import "testing"; func {parent}(t *testing.T){{}}'
            )
            env = {
                **get_environment(root),
                "CI": "true",
                "GITHUB_ACTIONS": "true",
                "GITHUB_JOB": "test-backend",
                "RUNNER_TEMP": directory,
                "DURATIONS_FILE": "",
            }
            command = [sys.executable, "scripts/run_tests.py"]
            for required in (package + ":TestUnknown", check):
                prepared = subprocess.run(
                    [*command, "--prepare-job", group],
                    env={**env, "REQUIRED_TESTS": required},
                    cwd=root,
                    text=True,
                    capture_output=True,
                    timeout=60,
                )
                self.assertEqual(prepared.returncode == 0, required == check, prepared.stderr)
            env["REQUIRED_TESTS"] = check
            binary = root / "bin"
            binary.mkdir()
            go = binary / "go"
            go.write_text(
                '#!/bin/sh\ncase "$3" in list) exit 0;; test) cat events;; *) exit 99;; esac\n'
            )
            go.chmod(0o755)
            env["PATH"] = str(binary) + os.pathsep + env["PATH"]
            for action in ("missing", "wrong-package", "skip", "fail", "pass"):
                with self.subTest(group=group, action=action):
                    events = [{"Action": "pass", "Package": path, "Test": parent}]
                    if action != "missing":
                        wrong = action == "wrong-package"
                        events.insert(
                            0,
                            {
                                "Action": "pass" if wrong else action,
                                "Package": path + "/wrong" if wrong else path,
                                "Test": child,
                            },
                        )
                    (root / "events").write_text(
                        "".join(json.dumps(event) + "\n" for event in events)
                    )
                    result = subprocess.run(
                        [*command, "--group", group],
                        env=env,
                        cwd=root,
                        capture_output=True,
                        text=True,
                        timeout=30,
                    )
                    self.assertEqual(result.returncode == 0, action == "pass", result.stderr)
                    if action != "pass":
                        self.assertIn(
                            "required CI check did not pass: " + path + " " + child, result.stderr
                        )


if __name__ == "__main__":
    unittest.main()
