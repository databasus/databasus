import json
import os
import re
import subprocess
import sys
import tempfile
import textwrap
import tomllib
import unittest
from itertools import product
from pathlib import Path

from ci.pattern_match import get_required_match
from ci.workflow_jobs import get_jobs, get_steps

ROOT = Path(__file__).resolve().parents[3]
CI_RELEASE = (ROOT / ".github/workflows/ci-release.yml").read_text()
CODE_SCANNING = (ROOT / ".github/workflows/codeql.yml").read_text()
TASKS = tomllib.loads((ROOT / "mise.toml").read_text())["tasks"]

PUBLISHING_JOBS = (
    "push-image",
    "merge-image-manifest",
    "push-verification-image",
    "merge-verification-image-manifest",
    "build-desktop-release",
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

    def test_script_test_job_installs_the_real_python_and_hook_tools(self) -> None:
        test_job = get_jobs(CI_RELEASE)["test-scripts"]
        installed_tools = get_required_match(r"install_args: '([^']+)'", test_job).group(1).split()
        self.assertTrue({"python", "uv", "ruff", "ty", "hk"}.issubset(installed_tools))

    def test_publishing_jobs_reach_every_gate_job(self) -> None:
        jobs = get_jobs(CI_RELEASE)

        for publishing_job in PUBLISHING_JOBS:
            with self.subTest(publishing_job=publishing_job):
                reached_jobs = get_transitive_needs(jobs, publishing_job)
                self.assertEqual(RELEASE_GATE_JOBS - reached_jobs, set())

    def test_version_selection_waits_for_the_whole_gate(self) -> None:
        jobs = get_jobs(CI_RELEASE)

        self.assertEqual(RELEASE_GATE_JOBS - get_transitive_needs(jobs, "determine-version"), set())

    def test_browser_end_to_end_check_waits_only_for_its_image(self) -> None:
        jobs = get_jobs(CI_RELEASE)

        for job in ("test-e2e-browser", "test-e2e-browser-lifecycle"):
            self.assertEqual(get_transitive_needs(jobs, job), {"build-docker-image"})

    def test_upgrade_check_waits_only_for_its_image_and_tests_it(self) -> None:
        jobs = get_jobs(CI_RELEASE)

        self.assertEqual(get_transitive_needs(jobs, "test-upgrade"), {"build-docker-image"})
        self.assertRegex(
            jobs["test-upgrade"],
            r"DATABASUS_IMAGE: databasus-candidate:\$\{\{ github\.sha \}\}-\$\{\{ matrix\.arch \}\}\n\s+run: mise run test-group upgrade\n",
        )

    def test_backend_matrix_reports_every_group_and_every_shard(self) -> None:
        test_backend = get_jobs(CI_RELEASE)["test-backend"]

        self.assertEqual(
            set(re.findall(r"- group: (\S+)", test_backend)),
            {
                "storage-providers",
                "other-1-of-3",
                "other-2-of-3",
                "other-3-of-3",
                "agent-e2e",
                "logical",
                "physical-1-of-3",
                "physical-2-of-3",
                "physical-3-of-3",
                "patroni-1-of-6",
                "patroni-2-of-6",
                "patroni-3-of-6",
                "patroni-4-of-6",
                "patroni-5-of-6",
                "patroni-6-of-6",
                "cnpg-1-of-5",
                "cnpg-2-of-5",
                "cnpg-3-of-5",
                "cnpg-4-of-5",
                "cnpg-5-of-5",
                "physical-api-1-of-4",
                "physical-api-2-of-4",
                "physical-api-3-of-4",
                "physical-api-4-of-4",
            },
        )

    def test_windows_backend_matrix_covers_applicable_groups_on_windows_2025(self) -> None:
        job = get_jobs(CI_RELEASE)["test-backend-windows"]
        groups = get_required_match(r"matrix: \{group: \[([^]]+)\]\}", job).group(1)

        self.assertEqual(
            {item.strip() for item in groups.split(",")},
            {"other-1-of-3", "other-2-of-3", "other-3-of-3", "logical", "storage-providers"},
        )
        for required in (
            "runs-on: windows-2025",
            "fail-fast: false",
            "scripts\\ci\\windows_docker_wsl.ps1",
            "python scripts/windows_clients.py",
            "python scripts/run_tests.py --prepare-job ${{ matrix.group }}",
            "mise run test-group ${{ matrix.group }}",
        ):
            self.assertIn(required, job)
        self.assertNotIn("upload-artifact", job)

    def test_jobs_after_the_gate_run_only_when_it_passed(self) -> None:
        jobs = get_jobs(CI_RELEASE)

        for job_name in ("determine-version", *PUBLISHING_JOBS):
            with self.subTest(job_name=job_name):
                job_condition = get_required_match(r"^    if: (.*)$", jobs[job_name], re.M).group(1)
                self.assertNotRegex(
                    job_condition, r"always\(\)|cancelled\(\)|failure\(\)|success\(\)"
                )
                self.assertNotRegex(jobs[job_name], r"(?m)^    continue-on-error:")

    def test_installed_checks_use_the_same_desktop_build(self) -> None:
        jobs = get_jobs(CI_RELEASE)
        ubuntu, windows = jobs["build-desktop"], jobs["test-desktop-windows"]

        build = r"(?s)desktop:build.*desktop_package_check.py.*desktop:nsis"
        upload = r".*desktop_e2e_windows.py.*actions/upload-artifact"
        download = r"(?s)PROCESSOR_ARCHITECTURE.*AMD64.*actions/download-artifact"
        install = r".*name: desktop-windows.*desktop_e2e_windows\.ps1 -Revision \${{ github\.sha }}"

        linux = jobs["test-desktop-linux"]
        gnome_session = jobs["test-desktop-session-gnome"]
        app_linux = jobs["test-desktop-app-linux"]
        app_windows = jobs["test-desktop-app-windows"]
        for job in (windows, linux, gnome_session, app_linux, app_windows):
            self.assertEqual(get_needs(job), {"build-desktop"})

        self.assertIn("fail-fast: false", linux)
        self.assertIn("fail-fast: false", app_linux)
        self.assertIn("fromJSON(needs.build-desktop.outputs.linux)", linux)
        self.assertIn("TEST_GROUP: ${{ matrix.suite }}", linux)
        self.assertIn('python scripts/run_tests.py --prepare-job "$TEST_GROUP"', linux)
        self.assertIn('mise run test-group "$TEST_GROUP"', linux)
        self.assertRegex(linux, r'(?s)download-artifact.*name: "\$\{\{ matrix.package }}"')
        self.assertIn(
            "python scripts/run_tests.py --prepare-job desktop-session-gnome", gnome_session
        )
        self.assertIn("mise run test-group desktop-session-gnome", gnome_session)
        self.assertIn("DATABASUS_DESKTOP_PACKAGES:", gnome_session)
        self.assertRegex(gnome_session, r"(?s)download-artifact.*name: deb-amd64")
        for job in (linux, gnome_session, app_linux, app_windows):
            self.assertNotIn("desktop:build", job)

        self.assertIn("python scripts/run_tests.py --prepare-job desktop", app_linux)
        self.assertIn("mise run test-group desktop", app_linux)
        self.assertIn("DATABASUS_DESKTOP_APP:", app_linux)
        self.assertEqual(set(re.findall(r"arch: (\S+)", app_linux)), {"amd64", "arm64"})
        self.assertIn("python scripts/run_tests.py --prepare-job desktop", app_windows)
        self.assertIn("desktop_app_windows.ps1", app_windows)
        self.assertIn("name: desktop-app-win32-x64", app_windows)

        systems = "debian-12 debian-13 ubuntu-22-04 ubuntu-24-04 ubuntu-26-04 fedora-45 rocky-10 almalinux-10 centos-stream-10 opensuse-tumbleweed"
        suites = ["desktop-e2e-" + name for name in systems.split()]
        required = [*product(suites, ("amd64", "arm64")), ("desktop-e2e-arch", "amd64")]

        command = [sys.executable, ROOT / "scripts/desktop_package_check.py", "--matrix-only"]
        key, output = subprocess.check_output(command, text=True).split("=", 1)
        self.assertEqual(key, "linux")
        matrix = json.loads(output)
        self.assertCountEqual([(row["suite"], row["arch"]) for row in matrix], required)

        field = r"""(name|path):\s*["']?([^,}\s"']+)"""
        steps = ubuntu.split("\n      - ")
        uploads = [dict(re.findall(field, step)) for step in steps if "upload-artifact@" in step]
        for name in {row["package"] for row in matrix} | {"desktop-windows"}:
            folder = "windows-e2e" if name == "desktop-windows" else name
            self.assertIn({"name": name, "path": "temp/desktop/" + folder}, uploads)
        for name, path in (
            ("desktop-app-linux-x64", "temp/desktop/desktop-app-linux-x64.tar.zst"),
            ("desktop-app-linux-arm64", "temp/desktop/desktop-app-linux-arm64.tar.zst"),
            ("desktop-app-win32-x64", "temp/desktop/win32-x64"),
        ):
            self.assertIn({"name": name, "path": path}, uploads)

        self.assertEqual(ubuntu.count("mise run desktop:build"), 1)
        self.assertNotRegex(
            ubuntu + windows + linux + gnome_session + app_linux + app_windows,
            r"(?m)^\s+(?:-\s+)?(?:if|continue-on-error):",
        )
        self.assertRegex(ubuntu, build + upload)
        self.assertRegex(windows, download + install)

    def test_build_image_checks_both_architectures(self) -> None:
        jobs = get_jobs(CI_RELEASE)
        self.assertNotIn("build-image", jobs)
        self.assertNotIn("build-storage-image", jobs)

        build_docker = jobs["build-docker-image"]
        self.assertEqual(get_needs(build_docker), set())
        self.assertIn("${{ matrix.runner }}", build_docker)
        self.assertIn("platforms: linux/${{ matrix.arch }}", build_docker)
        self.assertNotIn("platforms: linux/amd64", build_docker)
        self.assertEqual(
            dict(re.findall(r"arch: (\S+)\n\s+runner: (\S+)", build_docker)),
            {
                "amd64": "namespace-profile-4vcpu-8ram-ubuntu-26-x64",
                "arm64": "namespace-profile-4vcpu-8ram-ubuntu-22-arm",
            },
        )

        image_check = jobs["e2e-docker-image"]
        self.assertEqual(get_needs(image_check), {"build-docker-image"})
        self.assertEqual(
            dict(re.findall(r"arch: (\S+)\n\s+runner: (\S+)", image_check)),
            {
                "amd64": "namespace-profile-4vcpu-8ram-ubuntu-26-x64",
                "arm64": "namespace-profile-2vcpu-4ram-ubuntu-26-arm",
            },
        )

    def test_application_image_runs_the_image_check(self) -> None:
        image_check = get_jobs(CI_RELEASE)["e2e-docker-image"]

        self.assertEqual(image_check.count("continue-on-error:"), 2)
        for attempt in (1, 2):
            step = next(
                step
                for step in get_steps(image_check)
                if f"id: download-artifact-{attempt}\n" in step
            )
            self.assertIn("continue-on-error: true", step)

        self.assertIn("databasus-candidate-${{ matrix.arch }}.tar.zst | docker load", image_check)
        self.assertIn(
            "scripts/check_image.sh databasus-candidate:${{ github.sha }}-${{ matrix.arch }}",
            image_check,
        )
        self.assertNotIn("Run smoke pings", image_check)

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

    def test_independent_checks_start_without_waiting_for_lint(self) -> None:
        jobs = get_jobs(CI_RELEASE)

        for job_name in RELEASE_GATE_JOBS - {
            "e2e-docker-image",
            "test-desktop-windows",
            "test-desktop-linux",
            "test-desktop-session-gnome",
            "test-desktop-app-linux",
            "test-desktop-app-windows",
            "test-e2e-browser",
            "test-e2e-browser-lifecycle",
            "test-filesystems",
            "test-upgrade",
        }:
            with self.subTest(job_name=job_name):
                self.assertEqual(get_needs(jobs[job_name]), set())

    def test_release_waits_for_both_image_manifests(self) -> None:
        jobs = get_jobs(CI_RELEASE)

        self.assertTrue(
            {
                "merge-image-manifest",
                "merge-verification-image-manifest",
                "build-desktop-release",
            }.issubset(get_needs(jobs["release"]))
        )

    def test_desktop_release_job_builds_versioned_installers_read_only(self) -> None:
        jobs = get_jobs(CI_RELEASE)
        build_release = jobs["build-desktop-release"]
        release = jobs["release"]

        self.assertEqual(get_needs(build_release), {"determine-version"})
        self.assertIn(
            "if: ${{ needs.determine-version.outputs.should_release == 'true' }}", build_release
        )
        self.assertNotRegex(build_release, r"(?m)^    permissions:")
        self.assertIn(
            "VITE_APP_VERSION: ${{ needs.determine-version.outputs.new_version }}", build_release
        )
        self.assertIn("mise run desktop:build", build_release)
        self.assertIn(
            "mise exec -- python scripts/desktop_package.py release temp/desktop/release",
            build_release,
        )
        self.assertIn("NEW_VERSION: ${{ needs.determine-version.outputs.new_version }}", release)

    def test_create_github_release_step_attaches_six_installers_and_blocks_missing_ones(
        self,
    ) -> None:
        release_steps = get_steps(get_jobs(CI_RELEASE)["release"])
        create_step = next(
            step
            for step in release_steps
            if step.startswith("      - name: Create GitHub Release\n")
        )
        script = textwrap.dedent(create_step.split("        run: |\n", 1)[1])
        expected_assets = [
            "temp/desktop-release/Databasus-1.2.3-x64.exe",
            "temp/desktop-release/databasus-desktop_1.2.3_amd64.deb",
            "temp/desktop-release/databasus-desktop_1.2.3_arm64.deb",
            "temp/desktop-release/databasus-desktop_1.2.3_amd64.rpm",
            "temp/desktop-release/databasus-desktop_1.2.3_arm64.rpm",
            "temp/desktop-release/databasus-desktop_1.2.3_amd64.pkg.tar.zst",
        ]

        def run_release_step(workspace: Path) -> tuple[subprocess.CompletedProcess[str], Path]:
            stub_bin = workspace / "bin"
            stub_bin.mkdir(exist_ok=True)
            gh_log = workspace / "gh-args.txt"
            gh_stub = stub_bin / "gh"
            gh_stub.write_text('#!/usr/bin/env bash\nprintf "%s\\n" "$@" > "$GH_ARGS_LOG"\n')
            gh_stub.chmod(0o755)
            notes_dir = workspace / "runner-temp"
            notes_dir.mkdir(exist_ok=True)
            (notes_dir / "release-notes.md").write_text("# Changelog\n")

            execution = subprocess.run(
                ["bash", "-eo", "pipefail", "-c", script],
                cwd=workspace,
                env={
                    **os.environ,
                    "PATH": f"{stub_bin}:{os.environ['PATH']}",
                    "GH_ARGS_LOG": str(gh_log),
                    "GH_TOKEN": "test-token",
                    "GH_REPO": "databasus/databasus",
                    "NEW_VERSION": "1.2.3",
                    "RELEASE_TAG": "v1.2.3",
                    "GITHUB_SHA": "abc1234",
                    "RUNNER_TEMP": str(notes_dir),
                },
                capture_output=True,
                text=True,
                timeout=30,
            )
            return execution, gh_log

        with tempfile.TemporaryDirectory() as complete_dir:
            workspace = Path(complete_dir)
            for asset in expected_assets:
                asset_path = workspace / asset
                asset_path.parent.mkdir(parents=True, exist_ok=True)
                asset_path.write_bytes(b"installer")

            execution, gh_log = run_release_step(workspace)

            self.assertEqual(execution.returncode, 0, execution.stderr)
            self.assertEqual(
                gh_log.read_text().splitlines(),
                [
                    "release",
                    "create",
                    "v1.2.3",
                    "--target",
                    "abc1234",
                    "--title",
                    "Release v1.2.3",
                    "--notes-file",
                    str(workspace / "runner-temp/release-notes.md"),
                    *expected_assets,
                ],
            )

        for missing_asset in expected_assets:
            with self.subTest(missing=missing_asset), tempfile.TemporaryDirectory() as missing_dir:
                workspace = Path(missing_dir)
                for asset in expected_assets:
                    if asset == missing_asset:
                        continue
                    asset_path = workspace / asset
                    asset_path.parent.mkdir(parents=True, exist_ok=True)
                    asset_path.write_bytes(b"installer")
                (workspace / "temp/desktop-release/Databasus-0.0.2-x64.exe").write_bytes(b"wrong")

                execution, gh_log = run_release_step(workspace)

                self.assertNotEqual(execution.returncode, 0)
                self.assertFalse(gh_log.exists())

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
