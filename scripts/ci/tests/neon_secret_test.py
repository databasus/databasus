import re
import subprocess
import sys
import tempfile
import unittest
from dataclasses import dataclass
from pathlib import Path

from testing.tests.runner_project import get_environment

from ci.pattern_match import get_required_match
from ci.workflow_jobs import get_jobs, get_steps

ROOT = Path(__file__).resolve().parents[3]


@dataclass(frozen=True)
class GroupSecrets:
    group: str
    secret_variables: tuple[str, ...]
    required_variable: str


GROUP_SECRETS = (
    GroupSecrets("logical", ("TEST_NEON_DATABASE_URL",), "TEST_IS_NEON_REQUIRED"),
    GroupSecrets(
        "storage-providers",
        tuple(
            f"TEST_{service}_S3_{field}"
            for service in (
                "NEON",
                "GCS",
                "AWS",
                "B2",
                "B2_RESTRICTED",
                "R2",
                "SUPABASE",
                "UPCLOUD",
            )
            for field in ("ENDPOINT", "BUCKET", "REGION", "ACCESS_KEY", "SECRET_KEY")
            if field != "REGION" or service not in ("R2", "UPCLOUD")
        )
        + ("TEST_AWS_S3_PLAIN_BUCKET",),
        "TEST_IS_CLOUD_S3_REQUIRED",
    ),
)
GROUP_CONDITIONED_VALUE = re.compile(
    r"^\$\{\{ matrix\.group == '(?P<group>[a-z0-9-]+)' && (?P<value>[^|]+?) \|\| '' \}\}$"
)


def get_step_environment(step: str) -> dict[str, str]:
    environment_block = re.search(
        r"^        env:(?: &[a-z0-9-]+)?\n((?:          [^\n]*\n|\s*\n)*)", step, re.M
    )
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
            outside_step = self.workflow.replace(self.go_test_step, "", 1)
            self.assertNotRegex(outside_step, rf"(?m)^\s*{group_secrets.required_variable}\s*:")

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

    def test_windows_backend_reuses_secret_scoped_env_only_in_go_tests(self) -> None:
        windows_job = get_jobs(self.workflow)["test-backend-windows"]
        groups = get_required_match(r"matrix: \{group: \[([^]]+)\]\}", windows_job).group(1)
        windows_groups = {item.strip() for item in groups.split(",")}
        windows_steps = get_steps(windows_job)
        go_test_step = next(
            step for step in windows_steps if step.startswith("      - name: Run Go tests\n")
        )

        self.assertIn("env: &backend-required-tests", self.job)
        self.assertIn("env: *backend-required-tests", windows_job.split("    steps:\n", 1)[0])
        self.assertIn("env: &backend-test-env", self.go_test_step)
        self.assertIn("env: *backend-test-env", go_test_step)
        self.assertNotIn("secrets.", windows_job)
        for step in windows_steps:
            if step is not go_test_step:
                self.assertNotIn("*backend-test-env", step)
        for group_secrets in GROUP_SECRETS:
            self.assertIn(group_secrets.group, windows_groups)

    def test_mise_preserves_the_settings_supplied_by_the_job(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            checkout = Path(directory)
            for name in ("mise.toml", "mise.lock", ".env.example"):
                (checkout / name).write_bytes((ROOT / name).read_bytes())
            (checkout / ".env").write_bytes((ROOT / ".env.example").read_bytes())

            examples = (checkout / ".env.example").read_text().splitlines()
            for group in GROUP_SECRETS:
                with self.subTest(group=group.group):
                    variables = (*group.secret_variables, group.required_variable)

                    for variable in variables:
                        self.assertIn(f"# {variable}=", examples)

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

        self.assertIn("scripts/run_tests.py --prepare-job ${{ matrix.group }}", step)

        block = get_required_match(
            r"^      REQUIRED_TESTS: >-\n((?:        [^\n]+\n)+)",
            self.job.split("    steps:", 1)[0],
            re.M,
        )
        declarations = [line.strip() for line in block.group(1).splitlines()]

        provider = "./internal/modules/storages/internal/providers:"
        children = [
            "TestGarageObjectStorage/removes_backup_files_and_unfinished_uploads_after_cancellation",
            "TestNeonObjectStorageCycleOnContainer/passes_both_runs_and_leaves_nothing_when_two_runs_share_a_bucket",
            "TestMinIOObjectStorageProtection/retains_the_original_version_with_explicit_compliance",
            *(
                "TestCloudObjectStorage/leaves_no_backups_or_uploads_after_cancellation_on_" + name
                for name in (
                    "AWS",
                    "AWS_plain",
                    "R2",
                    "B2",
                    "B2_RESTRICTED",
                    "NEON",
                    "GCS",
                    "SUPABASE",
                    "UPCLOUD",
                )
            ),
            *(
                "TestCloudObjectStorageProtection/preserves_the_backup_when_deletion_is_locked_on_"
                + name
                for name in ("AWS", "B2", "R2")
            ),
        ]

        for group, checks in {
            "logical": [
                "./internal/modules/backups/e2e/postgresql/neon:TestBackupAndRestoreOnNeon/restores_every_backup_of_the_owner_and_a_limited_user_into_a_new_database_and_over_the_source"
            ],
            "storage-providers": [provider + child for child in children],
        }.items():
            for arch in ("amd64", "arm64"):
                with self.subTest(group=group, arch=arch):
                    self.assertIn(f"- group: {group}\n            arch: {arch}", self.job)

            required = [evaluate_for_group(line, group).strip("'") for line in declarations]

            self.assertCountEqual(filter(bool, required), checks)


if __name__ == "__main__":
    unittest.main()
