import hashlib
import json
import os
import re
import subprocess
import tempfile
import textwrap
import tomllib
import unittest
from itertools import product
from pathlib import Path

from ci.pattern_match import get_required_match
from ci.workflow_jobs import get_jobs, get_steps

from desktop.release_baseline import get_required_asset_names

ROOT = Path(__file__).resolve().parents[3]
CI_RELEASE = (ROOT / ".github/workflows/ci-release.yml").read_text()
CODE_SCANNING = (ROOT / ".github/workflows/codeql.yml").read_text()
TASKS = tomllib.loads((ROOT / "mise.toml").read_text())["tasks"]

PUBLISHING_JOBS = (
    "push-image",
    "merge-image-manifest",
    "push-verification-image",
    "merge-verification-image-manifest",
    "release",
    "publish-helm-chart",
)
RELEASE_GATE_JOBS = {
    "code-scanning",
    "e2e-docker-image",
    "build-verification-image",
    "dockerfile-scan",
    "dependency-review",
    "lint-backend",
    "lint-frontend",
    "lint-python",
    "lint-shell",
    "test-scripts",
    "build-desktop",
    "test-desktop-linux",
    "test-desktop-session-gnome",
    "test-desktop-windows",
    "test-desktop-app-linux",
    "test-desktop-app-windows",
    "lint-workflows",
    "test-backend",
    "test-backend-windows",
    "test-frontend",
    "test-frontend-browser-ui",
    "test-e2e-browser",
    "test-e2e-browser-lifecycle",
    "test-verification-agent",
    "e2e-verification-agent-podman",
    "test-filesystems",
    "test-upgrade",
}


def get_needs(job: str) -> set[str]:
    listed_needs = re.search(r"^    needs:\s*\[([^]]+)\]", job, re.M)
    if listed_needs:
        return set(re.findall(r"[a-zA-Z0-9_-]+", listed_needs.group(1)))

    single_need = re.search(r"^    needs: ([a-zA-Z0-9_-]+)$", job, re.M)
    return {single_need.group(1)} if single_need else set()


def get_transitive_needs(jobs: dict[str, str], job_name: str) -> set[str]:
    reached_jobs = set()
    jobs_to_visit = [job_name]
    while jobs_to_visit:
        for needed_job in get_needs(jobs[jobs_to_visit.pop()]):
            if needed_job not in reached_jobs:
                reached_jobs.add(needed_job)
                jobs_to_visit.append(needed_job)

    return reached_jobs


class ReleaseGateTest(unittest.TestCase):
    def test_python_quality_is_shared_and_required_before_every_publication(self) -> None:
        python_workflow = (ROOT / ".github/workflows/lint-python.yml").read_text()
        lint_job = get_jobs(python_workflow)["lint-python"]
        self.assertIn("workflow_call:", python_workflow)
        self.assertIn("permissions:\n  contents: read\n", python_workflow)
        self.assertIn("MISE_TASK_RUN_AUTO_INSTALL: 'false'", python_workflow)
        self.assertIn("timeout-minutes:", lint_job)
        self.assertIn("install_args: 'python uv ruff ty'", lint_job)
        self.assertIn("run: mise run python:lint", lint_job)
        self.assertIn("run: mise run verify-deps", lint_job)
        self.assertNotIn("continue-on-error", lint_job)
        self.assertNotRegex(lint_job, r"(?m)^\s+if:")
        self.assertNotIn("secrets.", python_workflow)
        for action in re.findall(r"uses: (\S+)", lint_job):
            if action.startswith("./"):
                self.assertEqual(action, "./.github/actions/read-mise-bootstrap")
                self.assertTrue((ROOT / action / "action.yml").is_file())
            else:
                self.assertRegex(action, r"@[a-f0-9]{40}$")

        for workflow_name, publishing_jobs in (
            ("ci-release.yml", PUBLISHING_JOBS),
            ("deploy-dev-image.yml", ("push-dev-image", "merge-dev-image-manifest")),
        ):
            jobs = get_jobs((ROOT / ".github/workflows" / workflow_name).read_text())
            self.assertIn("uses: ./.github/workflows/lint-python.yml", jobs["lint-python"])
            self.assertNotRegex(jobs["lint-python"], r"(?m)^    (if|continue-on-error):")
            for job_name in publishing_jobs:
                with self.subTest(workflow=workflow_name, job=job_name):
                    self.assertIn("lint-python", get_transitive_needs(jobs, job_name))
                    self.assertNotRegex(jobs[job_name], r"always\(\)|failure\(\)|cancelled\(\)")
                    self.assertNotRegex(jobs[job_name], r"(?m)^    continue-on-error:")

    def test_publishing_jobs_reach_every_gate_job(self) -> None:
        jobs = get_jobs(CI_RELEASE)

        for publishing_job in PUBLISHING_JOBS:
            with self.subTest(publishing_job=publishing_job):
                reached_jobs = get_transitive_needs(jobs, publishing_job)
                self.assertEqual(RELEASE_GATE_JOBS - reached_jobs, set())

    def test_version_selection_waits_for_the_whole_gate(self) -> None:
        jobs = get_jobs(CI_RELEASE)

        self.assertEqual(RELEASE_GATE_JOBS - get_transitive_needs(jobs, "determine-version"), set())

    def test_backend_matrix_covers_the_native_inventory(self) -> None:
        jobs = get_jobs(CI_RELEASE)
        inventory = subprocess.check_output(
            ["go", "-C", "backend", "run", "./tools/testplatform", "-inventory"], cwd=ROOT
        )
        groups = set(json.loads(inventory)["groups"])
        parents = {group.rsplit("-", 3)[0] for group in groups if "-of-" in group}
        linux = groups - parents - {"upgrade"}
        matrix = re.findall(r"- group: (\S+)\s+arch: (\S+)", jobs["test-backend"])

        self.assertCountEqual(matrix, product(linux, ("amd64", "arm64")))
        windows = get_required_match(r"group: \[([^]]+)\]", jobs["test-backend-windows"]).group(1)
        self.assertCountEqual(
            [group.strip() for group in windows.split(",")],
            [
                group
                for group in linux
                if group.startswith("other-") or group in ("logical", "storage-providers")
            ],
        )

    def test_jobs_after_the_gate_run_only_when_it_passed(self) -> None:
        jobs = get_jobs(CI_RELEASE)

        for job_name in ("determine-version", *PUBLISHING_JOBS):
            with self.subTest(job_name=job_name):
                job_condition = get_required_match(r"^    if: (.*)$", jobs[job_name], re.M).group(1)
                self.assertNotRegex(
                    job_condition, r"always\(\)|cancelled\(\)|failure\(\)|success\(\)"
                )
                self.assertNotRegex(jobs[job_name], r"(?m)^    continue-on-error:")

    def test_desktop_checks_depend_on_the_read_only_build(self) -> None:
        jobs = get_jobs(CI_RELEASE)
        for action in re.findall(r"uses:\s+(\S+)", CI_RELEASE):
            if not action.startswith("./"):
                self.assertRegex(action, r"@[a-f0-9]{40}$")

        self.assertNotRegex(jobs["build-desktop"], r"(?m)^    permissions:")
        self.assertNotIn("secrets.", jobs["build-desktop"])
        for name in RELEASE_GATE_JOBS:
            if name.startswith("test-desktop-"):
                self.assertIn("build-desktop", get_needs(jobs[name]), name)
                self.assertNotIn("continue-on-error", jobs[name])
                self.assertNotRegex(jobs[name], r"(?m)^\s+(?:- )?if:")

    def test_image_checks_cover_both_architectures(self) -> None:
        jobs = get_jobs(CI_RELEASE)
        for name in ("build-docker-image", "e2e-docker-image", "test-desktop-app-linux"):
            self.assertCountEqual(re.findall(r"- arch: (\S+)", jobs[name]), ["amd64", "arm64"])

    def test_code_scanning_runs_as_part_of_the_release_on_main(self) -> None:
        code_scanning = get_jobs(CI_RELEASE)["code-scanning"]

        self.assertNotRegex(code_scanning, r"(?m)^    if:")
        self.assertIn("uses: ./.github/workflows/codeql.yml", code_scanning)
        self.assertIn("is-release-gate: true", code_scanning)
        self.assertIn("security-events: write", code_scanning)
        self.assertIn("actions: read", code_scanning)

    def test_codeql_is_callable_and_not_triggered_by_push(self) -> None:
        triggers = CODE_SCANNING[
            CODE_SCANNING.index("on:\n") : CODE_SCANNING.index("\npermissions:")
        ]

        self.assertIn("workflow_call:", triggers)
        self.assertIn("is-release-gate:", triggers)
        self.assertNotIn("pull_request:", triggers)
        self.assertIn("schedule:", triggers)
        self.assertNotIn("push:", triggers)

    def test_manual_scans_do_not_share_concurrency_with_releases_or_schedules(self) -> None:
        self.assertIn("group: codeql-${{ github.event_name }}-${{ github.ref }}", CODE_SCANNING)
        self.assertIn(
            "cancel-in-progress: ${{ github.event_name == 'workflow_dispatch' }}", CODE_SCANNING
        )

    def test_release_runs_on_main_are_not_cancelled(self) -> None:
        self.assertIn("group: ci-release-${{ github.event_name }}-${{ github.ref }}", CI_RELEASE)
        self.assertIn(
            "cancel-in-progress: ${{ github.event_name == 'workflow_dispatch' }}", CI_RELEASE
        )

    def test_release_waits_for_both_manifests_and_the_desktop_build(self) -> None:
        needs = get_needs(get_jobs(CI_RELEASE)["release"])
        self.assertTrue(
            {"merge-image-manifest", "merge-verification-image-manifest", "build-desktop"} <= needs
        )

    def test_release_attaches_only_the_six_tested_installers(self) -> None:
        steps = get_steps(get_jobs(CI_RELEASE)["release"])
        create = next(step for step in steps if "gh release create" in step)
        script = textwrap.dedent(create.split("        run: |\n", 1)[1])
        names = get_required_asset_names("1.2.3")
        digest = hashlib.sha256(b"installer").hexdigest()

        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)
            remote = root / "origin.git"
            subprocess.run(["git", "init", "-q", "--bare", remote], check=True)
            subprocess.run(["git", "init", "-q"], cwd=root, check=True)
            subprocess.run(["git", "remote", "add", "origin", remote], cwd=root, check=True)

            installers = root / "temp/desktop-release"
            installers.mkdir(parents=True)
            for name in (*names, "Databasus-0.0.2-x64.exe"):
                (installers / name).write_bytes(b"installer")

            gh = root / "gh"
            gh.write_text("""#!/bin/sh
[ "$1" = release ] || exit 1
printf '%s\\n' "$@" > "$RUNNER_TEMP/args"
exit "$UPLOAD_STATUS"
""")
            gh.chmod(0o755)
            arguments = root / "args"
            env = dict(
                os.environ,
                PATH=folder + os.pathsep + os.environ["PATH"],
                NEW_VERSION="1.2.3",
                RELEASE_TAG="v1.2.3",
                GITHUB_SHA="abc1234",
                UPLOAD_STATUS="1",
                RUNNER_TEMP=folder,
                INSTALLER_CHECKSUMS="\n".join(f"{digest}  {name}" for name in names),
            )

            def run_release() -> int:
                return subprocess.run(
                    ["bash", "-ec", script], cwd=root, env=env, capture_output=True, timeout=30
                ).returncode

            self.assertNotEqual(run_release(), 0)
            self.assertTrue(arguments.exists())
            arguments.unlink()

            env["UPLOAD_STATUS"] = "0"
            self.assertEqual(run_release(), 0)
            args = arguments.read_text().splitlines()
            self.assertEqual(args[:5], ["release", "create", "v1.2.3", "--target", "abc1234"])
            self.assertCountEqual(args[-6:], names)
            arguments.unlink()

            for name in names:
                with self.subTest(missing=name):
                    (installers / name).unlink()
                    self.assertNotEqual(run_release(), 0)
                    self.assertFalse(arguments.exists())
                    (installers / name).write_bytes(b"installer")

            (installers / names[0]).write_bytes(b"replaced")
            self.assertNotEqual(run_release(), 0)
            self.assertFalse(arguments.exists())

            (installers / names[0]).write_bytes(b"installer")
            tree = subprocess.check_output(["git", "mktree"], input="", cwd=remote, text=True)
            subprocess.run(["git", "tag", "v1.2.3", tree.strip()], cwd=remote, check=True)
            self.assertNotEqual(run_release(), 0)
            self.assertFalse(arguments.exists())

    def test_gating_secret_scan_reads_released_history(self) -> None:
        secret_scan = get_jobs(CODE_SCANNING)["secret-scan"]

        self.assertIn("${{ inputs.is-release-gate && 'HEAD' || '--all' }}", secret_scan)
        self.assertIn("mise run security:secrets", secret_scan)
        self.assertIn('--log-opts="${SCANNED_HISTORY:---all}"', TASKS["security:secrets"]["run"])
        self.assertIn("fetch-depth: 0", secret_scan)

    def test_scans_fail_on_what_they_find(self) -> None:
        scan_jobs = get_jobs(CODE_SCANNING)

        for job_name in ("analyze", "secret-scan", "semgrep", "codeql-severity-gate"):
            with self.subTest(job_name=job_name):
                self.assertIn(job_name, scan_jobs)
                self.assertNotIn("continue-on-error", scan_jobs[job_name])

        self.assertIn("mise run security:semgrep", scan_jobs["semgrep"])
        self.assertIn("--error", TASKS["security:semgrep"]["run"])
        self.assertIn("--exit-code 1", TASKS["security:secrets"]["run"])

    def test_severity_gate_runs_after_analysis(self) -> None:
        severity_gate = get_jobs(CODE_SCANNING)["codeql-severity-gate"]

        self.assertEqual(get_needs(severity_gate), {"analyze"})
        self.assertIn("if: inputs.is-release-gate", severity_gate)
        self.assertIn("scripts/check_codeql_alerts.sh", severity_gate)
        self.assertIn("security-events: read", severity_gate)
        self.assertIn("GH_TOKEN: ${{ github.token }}", severity_gate)


if __name__ == "__main__":
    unittest.main()
