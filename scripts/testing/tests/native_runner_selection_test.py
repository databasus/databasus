import json
import os
import shutil
import subprocess
import sys
import tempfile
import tomllib
import unittest
from pathlib import Path
from unittest.mock import patch

from ci.ci_selection import native_platform

from testing import test_selection
from testing.test_selection import ROOT
from testing.tests.runner_project import (
    create_desktop_app,
    create_project,
    exclude_suites,
    get_environment,
    use_repository_backend,
)
from testing.tests.test_plan_test import make_plan


class NativeSelectionTest(unittest.TestCase):
    def setUp(self) -> None:
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name)
        self.backend = create_project(self.root)
        self.plan = self.root / "openspec/changes/example/tests.md"
        self.plan.parent.mkdir(parents=True)
        self.package = self.backend / "arithmetic"
        self.package.mkdir()
        (self.package / "sum_test.go").write_text("""
package arithmetic
import ("testing";"os")
func TestSum(t *testing.T) {
    t.Run("adds",func(t *testing.T){
        if 2+2!=4 {t.Error("wrong sum")}
    })
}
func TestFailure(t *testing.T){
    marker:=os.Getenv("DATABASUS_TEST_DOCKER_MARKER")
    if err:=os.WriteFile(marker,nil,0600);err!=nil{t.Fatal(err)}
    t.Fatal("deliberate test failure")
}
""")
        self.environment = get_environment(self.root)

    def invoke(self, *arguments: str) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [sys.executable, "scripts/run_tests.py", *arguments],
            cwd=self.root,
            env=self.environment,
            capture_output=True,
            text=True,
            timeout=90,
        )

    def test_broken_package_does_not_block_independent_checks(self) -> None:
        broken = self.backend / "broken"
        broken.mkdir()
        source = broken / "broken_linux_test.go"
        source.write_text("package broken; func Test(")
        valid = "backend ./arithmetic -run '^TestSum$'"
        self.plan.write_text(make_plan(valid))
        result = self.invoke("--change", "example")
        self.assertEqual(result.returncode, 0, result.stderr)
        source.rename(broken / "bad_test.go")
        self.plan.write_text(make_plan("backend ./broken", valid))
        for content in (
            "package broken; func Test(",
            'package broken; import _ "missing.invalid/foo"; func TestBad(){}',
        ):
            (broken / "bad_test.go").write_text(content)
            result = self.invoke("--change", "example")
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("executed 1 tests", result.stdout)

    def test_wrong_host_architecture_fails_before_preparation(self) -> None:
        self.plan.write_text(make_plan("backend ./arithmetic"))
        result = subprocess.run(
            [
                sys.executable,
                "-c",
                "import platform,sys;sys.path.insert(0,'scripts');import run_tests; platform.machine=lambda:'foreign';sys.exit(run_tests.main())",
                "--change",
                "example",
            ],
            cwd=self.root,
            env=self.environment,
            text=True,
            capture_output=True,
            timeout=60,
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("differs from native platform", result.stderr)
        self.assertNotIn("] starting", result.stdout)

    def test_computation_runs_without_services_or_cleanup(self) -> None:
        self.plan.write_text(make_plan("backend ./arithmetic -run '^TestSum$/^adds$'"))
        direct = subprocess.run(
            ["go", "test", "-count=1", "-run", "^TestSum$/^adds$", "./arithmetic"],
            cwd=self.backend,
            env=self.environment,
            capture_output=True,
            text=True,
            timeout=90,
        )
        self.assertEqual(direct.returncode, 0, direct.stderr)
        completed = self.invoke("--change", "example")
        self.assertEqual(completed.returncode, 0, completed.stderr)
        self.assertIn("executed 1 tests", completed.stdout)
        self.assertNotIn("[database]", completed.stdout)
        self.assertIn("local changes True", completed.stdout)

    def test_filter_alternatives_can_share_a_parent_at_different_depths(self) -> None:
        for pattern, succeeds in (
            ("^TestSum$|^TestSum$/^missing$", True),
            ("^TestSum$/^adds$|^TestSum$/^missing$/^child$", True),
            ("^TestSum$/^missing$|^TestSum$/^adds$/^child$", False),
        ):
            with self.subTest(pattern=pattern):
                self.plan.write_text(make_plan(f"backend ./arithmetic -run '{pattern}'"))
                result = self.invoke("--change", "example")
                self.assertEqual(result.returncode == 0, succeeds, result.stderr)
                if not succeeds:
                    self.assertIn("matched no test", result.stderr)

    def test_slow_selectors_start_in_measured_order(self) -> None:
        for package in ("long", "short"):
            directory = self.package / package
            directory.mkdir()
            (directory / "sum_test.go").write_text(
                'package arithmetic; import "testing"; func TestSum(t *testing.T){}'
            )
        (self.backend / "test-slow-packages.txt").write_text(
            "databasus-backend/arithmetic/long\ndatabasus-backend/arithmetic/short\n"
        )
        self.plan.write_text(
            make_plan(
                "backend ./arithmetic/short -run '^TestSum$'",
                "backend ./arithmetic/long",
            )
        )
        result = self.invoke("--change", "example")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertLess(
            result.stdout.index("[backend-selector-2] starting"),
            result.stdout.index("[backend-selector-1] starting"),
        )

    def test_only_the_requested_child_of_the_same_selector_counts(self) -> None:
        self.plan.write_text(
            make_plan(
                "backend ./arithmetic -run '^TestSum$'",
                "backend ./arithmetic -run '^TestSum$/^typo$'",
            )
        )
        completed = self.invoke("--change", "example")
        self.assertNotEqual(completed.returncode, 0)
        self.assertIn(
            "selector backend ./arithmetic -run ^TestSum$/^typo$ ran no test", completed.stderr
        )
        self.assertNotIn("^TestSum$ ran no test", completed.stderr)
        self.assertIn("executed 1 tests", completed.stdout)

    def test_a_selector_whose_tests_only_skip_passes_and_shows_the_skip(self) -> None:
        (self.package / "skip_test.go").write_text(
            'package arithmetic; import "testing"; func TestSkip(t *testing.T){ t.Skip("offline") }'
        )
        self.plan.write_text(make_plan("backend ./arithmetic -run '^TestSkip$'"))
        completed = self.invoke("--change", "example")
        self.assertEqual(completed.returncode, 0, completed.stderr)
        self.assertIn("--- SKIP: TestSkip", completed.stdout)
        self.assertIn(
            "selector backend ./arithmetic -run ^TestSkip$ skipped every test it selects",
            completed.stdout,
        )

    def test_preserves_both_causes_when_a_test_and_cleanup_fail(self) -> None:
        self.plan.write_text(make_plan("backend ./arithmetic -run '^TestFailure$'"))
        completed = self.invoke("--change", "example")
        self.assertNotEqual(completed.returncode, 0)
        (log,) = list((self.root / "temp").glob("*.log"))
        report = log.read_text(encoding="utf-8")
        self.assertIn("deliberate test failure", report)
        self.assertIn("cleanup failed", report)

    def test_empty_shard_never_starts_an_unfiltered_run(self) -> None:
        completed = self.invoke("--group", "other-3-of-3")
        self.assertNotEqual(completed.returncode, 0)
        self.assertIn("has no tests", completed.stderr)
        self.assertNotIn("deliberate test failure", completed.stdout)

    def test_ci_requires_a_passing_child_even_when_the_parent_passes(self) -> None:
        source = self.package / "sum_test.go"
        source.write_text("""package arithmetic
import ("os"; "testing")

func TestMain(m *testing.M) {
    status := m.Run()
    if status == 0 && os.Getenv("CHILD_MODE") == "exit" {
        os.Exit(1)
    }

    os.Exit(status)
}

func TestSum(t *testing.T) {
    mode := os.Getenv("CHILD_MODE")
    t.Run("peer", func(t *testing.T){
        if mode == "skip-peer" {
            t.Skip("service unavailable")
        }
    })

    if mode == "missing" || mode == "wrong-package" {
        return
    }

    t.Run("adds", func(t *testing.T){
        switch mode {
        case "skip":
            t.Skip("service unavailable")
        case "fail":
            t.Fatal("failed child")
        }
    })
}
""")
        other = self.backend / "neighbor"
        other.mkdir()
        (other / "sum_test.go").write_text("""
package neighbor
import ("os"; "testing")

func TestSum(t *testing.T) {
    if os.Getenv("CHILD_MODE") == "wrong-package" {
        t.Run("adds", func(t *testing.T){})
    }
}
""")
        self.environment.update(GITHUB_ACTIONS="true", GITHUB_JOB="job", RUNNER_TEMP=str(self.root))
        self.environment["REQUIRED_TESTS"] = "./arithmetic:TestUnknown/adds"
        prepared = self.invoke("--prepare-job", "other")
        self.assertNotEqual(prepared.returncode, 0)
        self.assertIn("missing or excluded", prepared.stderr)

        self.environment["REQUIRED_TESTS"] = "./arithmetic:TestSum/peer ./arithmetic:TestSum/adds"
        prepared = self.invoke("--prepare-job", "other")
        self.assertEqual(prepared.returncode, 0, prepared.stderr)

        durations = self.root / "durations.tsv"
        self.environment["DURATIONS_FILE"] = str(durations)
        diagnostic = "required CI check did not pass: databasus-backend/arithmetic TestSum/"

        for mode in ("missing", "wrong-package", "skip", "skip-peer", "fail", "exit", "pass"):
            with self.subTest(mode=mode):
                self.environment["CHILD_MODE"] = mode

                completed = self.invoke("--group", "other")
                records = durations.read_text()

                self.assertEqual(completed.returncode == 0, mode == "pass", completed.stderr)

                if mode == "skip-peer":
                    self.assertIn("arithmetic\tTestSum/peer\tskip\t", records)
                    self.assertIn("arithmetic\tTestSum/adds\tpass\t", records)
                    self.assertIn(diagnostic + "peer", completed.stderr.splitlines())
                    self.assertNotIn(diagnostic + "adds", completed.stderr)
                    continue

                self.assertNotIn(diagnostic + "peer", completed.stderr)
                self.assertIn("arithmetic\tTestSum/peer\tpass\t", records)

                if mode == "wrong-package":
                    self.assertIn("neighbor\tTestSum/adds\tpass\t", records)

                if mode == "exit":
                    self.assertIn("arithmetic\tTestSum/adds\tpass\t", records)
                    self.assertNotIn("\tfail\t", records)
                    self.assertNotIn("required CI check did not pass", completed.stderr)
                elif mode != "pass":
                    self.assertIn(diagnostic + "adds", completed.stderr.splitlines())

        self.environment["GITHUB_JOB"] = "unrelated"
        self.assertIn("differs from preflight", self.invoke("--group", "other").stderr)

    def test_empty_browser_shard_fails_before_services(self) -> None:
        cli = self.root / "frontend/node_modules/@playwright/test/cli.js"
        cli.parent.mkdir(parents=True)
        cli.write_text("""const shard=process.argv.find(arg=>arg.startsWith('--shard='));
if(!process.argv.includes('--list'))process.exit(1);
console.log(JSON.stringify({suites:shard==='--shard=3/3'?[]:[{title:'one'}]}));""")
        self.environment.update(GITHUB_JOB="job", RUNNER_TEMP=str(self.root))
        for mode in ("--group", "--prepare-job"):
            result = self.invoke(mode, "browser-ui-3-of-3")
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("has no tests", result.stderr)
            self.assertNotIn("] starting", result.stdout)

    @unittest.skipIf(os.name == "nt", "Linux installers")
    def test_installed_job_requires_both_recoveries(self) -> None:
        self.install_browser_commands()
        self.environment.update(GITHUB_ACTIONS="true", GITHUB_JOB="job", RUNNER_TEMP=str(self.root))
        suite = "desktop-e2e-debian-13"
        arch = native_platform().split("/")[1]
        self.environment["DATABASUS_DESKTOP_PACKAGES"] = str(self.root)
        deb_dir = self.root / ("deb-" + arch)
        deb_dir.mkdir(parents=True, exist_ok=True)
        (deb_dir / "versions.json").write_text(
            json.dumps(
                {
                    "baseline_version": "3.85.0",
                    "baseline_revision": "1" * 40,
                    "candidate_version": "4.0.0",
                    "candidate_revision": "2" * 40,
                }
            ),
            encoding="utf-8",
        )

        prepared = self.invoke("--prepare-job", suite)
        self.assertEqual(prepared.returncode, 0, prepared.stderr)

        completed = self.invoke("--group", suite)

        self.assertEqual(completed.returncode, 0, completed.stderr)
        self.assertEqual(completed.stdout.count("desktop_e2e_linux.py"), 1)
        self.assertIn(f"{suite} {arch} deb 3.85.0 -> 4.0.0", completed.stdout)
        self.assertRegex(completed.stdout, rf"{suite} passed [0-9]+s")
        self.assertIn("revision ", completed.stdout)
        self.assertIn(str(self.root / ("deb-" + arch)), completed.stdout)

        self.environment["OMIT_RECOVERY"] = "1"

        missing = self.invoke("--group", suite)

        self.assertNotEqual(missing.returncode, 0)
        self.assertIn("incomplete recovery", missing.stderr)
        self.assertNotIn(f"{suite} passed", missing.stdout)

        self.environment.update(GITHUB_ACTIONS="", OMIT_RECOVERY="", FAIL_COMMAND="docker ps -aq")
        self.plan.write_text(make_plan("suite desktop-e2e-debian-12", "suite " + suite))

        cleanup = self.invoke("--change", "example")

        self.assertNotEqual(cleanup.returncode, 0)
        self.assertNotIn(f"[{suite}] starting", cleanup.stdout)
        self.assertNotIn("Desktop cleanup passed", cleanup.stdout)

        root = cleanup.stdout.split(" run ")[1].splitlines()[0]
        label = f"label=databasus.test-run={root}"
        filters = (self.root / "docker.log").read_text().splitlines()
        self.assertEqual(filters[:3], [label + "-desktop-e2e-debian-12"] * 3)
        self.assertEqual(filters[3:], [label, f"label=databasus.test-root-run={root}"] * 3)

        if arch != "arm64":
            exclude_suites(self.backend)

        excluded = self.invoke("--prepare-job", "desktop-e2e-arch")

        self.assertNotEqual(excluded.returncode, 0)
        self.assertIn("excluded", excluded.stderr)
        self.assertRegex(self.invoke("--group", "desktop-e2e-arch").stdout, "excluded .*x64 only")

    def test_desktop_session_gnome_selection_marker_and_cleanup(self) -> None:
        with patch.object(test_selection, "ROOT", self.root):
            self.assertNotIn("desktop-session-gnome", test_selection.select_local(None).suites)
            selected = test_selection.select_group("desktop-session-gnome")
            if native_platform() == "linux/amd64":
                self.assertEqual(
                    (selected.suites, selected.exclusions), (["desktop-session-gnome"], [])
                )
            else:
                self.assertEqual(selected.suites, [])
                self.assertTrue(any("x64 only" in item for item in selected.exclusions))

        if native_platform() == "linux/amd64":
            self.install_browser_commands()
            (self.root / "scripts/desktop_session_gnome.py").write_text(
                "import os, sys\nprint('gnome-args', *sys.argv[1:])\n"
                "if not os.getenv('OMIT_SESSION'): print('Verified gnome-session')\n",
                encoding="utf-8",
            )
            suite = "desktop-session-gnome"
            deb_dir = self.root / "deb-amd64"
            deb_dir.mkdir(parents=True, exist_ok=True)
            (deb_dir / "versions.json").write_text(
                json.dumps(
                    {
                        "baseline_version": "3.85.0",
                        "baseline_revision": "1" * 40,
                        "candidate_version": "4.0.0",
                        "candidate_revision": "2" * 40,
                    }
                ),
                encoding="utf-8",
            )
            self.environment.update(
                GITHUB_ACTIONS="true",
                GITHUB_JOB="job",
                RUNNER_TEMP=str(self.root),
                DATABASUS_DESKTOP_PACKAGES=str(self.root),
            )
            self.assertEqual(self.invoke("--prepare-job", suite).returncode, 0)
            completed = self.invoke("--group", suite)
            self.assertEqual(completed.returncode, 0, completed.stderr)
            self.assertIn(f"{suite} amd64 deb 4.0.0", completed.stdout)
            self.assertIn(str(self.root / "deb-amd64"), completed.stdout)
            self.assertRegex(completed.stdout, rf"{suite} passed [0-9]+s")

            self.environment["OMIT_SESSION"] = "1"
            missing = self.invoke("--group", suite)
            self.assertNotEqual(missing.returncode, 0)
            self.assertIn("incomplete recovery", missing.stderr)
            self.assertNotIn(f"{suite} passed", missing.stdout)

            self.environment.pop("DATABASUS_DESKTOP_PACKAGES")
            self.environment["OMIT_SESSION"] = ""
            no_packages = self.invoke("--group", suite)
            self.assertNotEqual(no_packages.returncode, 0)
            self.assertIn("missing DATABASUS_DESKTOP_PACKAGES", no_packages.stderr)

            self.environment.update(
                GITHUB_ACTIONS="",
                DATABASUS_DESKTOP_PACKAGES=str(self.root),
                FAIL_COMMAND="docker ps -aq",
            )
            self.plan.write_text(make_plan("suite " + suite))
            cleanup = self.invoke("--change", "example")
            self.assertNotEqual(cleanup.returncode, 0)
            root = cleanup.stdout.split(" run ")[1].splitlines()[0]
            label = f"label=databasus.test-run={root}"
            self.assertEqual(
                (self.root / "docker.log").read_text().splitlines(),
                [f"{label}-{suite}"] * 3 + [label, f"label=databasus.test-root-run={root}"] * 3,
            )
            exclude_suites(self.backend)

        self.environment.update(GITHUB_ACTIONS="true", GITHUB_JOB="job", RUNNER_TEMP=str(self.root))
        excluded = self.invoke("--prepare-job", "desktop-session-gnome")
        self.assertNotEqual(excluded.returncode, 0)
        self.assertIn("excluded", excluded.stderr)
        self.environment["GITHUB_ACTIONS"] = ""
        self.assertRegex(
            self.invoke("--group", "desktop-session-gnome").stdout, "excluded .*x64 only"
        )

    def test_suite_substitution_fails_before_preparation(self) -> None:
        self.environment.update(GITHUB_ACTIONS="true", GITHUB_JOB="job", RUNNER_TEMP=str(self.root))
        prepared = self.invoke("--prepare-job", "e2e-browser")
        self.assertEqual(prepared.returncode, 0, prepared.stderr)
        cache = self.root / "databasus-ci-tests.json"
        changed = json.loads(cache.read_text())
        changed["plans"]["e2e-browser"]["suites"] = ["e2e-unit"]
        cache.write_text(json.dumps(changed))
        self.assertIn("invalid preflight", self.invoke("--group", "e2e-browser").stderr)

    @unittest.skipIf(os.name == "nt", "Linux-only suites")
    def test_missing_fixed_suite_parents_fail_preflight(self) -> None:
        self.environment.update(GITHUB_ACTIONS="true", GITHUB_JOB="job", RUNNER_TEMP=str(self.root))
        for group in ("upgrade", "agent-test", "agent-e2e-podman"):
            result = self.invoke("--prepare-job", group)
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("missing or excluded required check", result.stderr)

    def test_prepared_group_runs_without_rediscovery_and_rejects_mismatches(self) -> None:

        self.environment.update(
            GITHUB_ACTIONS="true",
            GITHUB_JOB="job",
            RUNNER_TEMP=str(self.root),
            REQUIRED_TESTS="./arithmetic:TestSum/adds",
        )
        (self.package / "sum_test.go").write_text(
            'package arithmetic; import "testing"; func TestSum(t *testing.T){ t.Run("adds",func(t *testing.T){}) }'
        )
        prepared = self.invoke("--prepare-job", "other")
        self.assertEqual(prepared.returncode, 0, prepared.stderr)
        cache = self.root / "databasus-ci-tests.json"
        original = cache.read_text()
        changed = json.loads(original)
        changed["plans"]["other"]["required"] = []
        cache.write_text(json.dumps(changed))
        self.assertIn("invalid preflight", self.invoke("--group", "other").stderr)
        cache.write_text(original)
        (self.backend / "tools/testplatform").rename(self.backend / "tools/disabled")
        completed = self.invoke("--group", "other")
        self.assertEqual(completed.returncode, 0, completed.stderr)
        self.assertIn("executed 1 tests", completed.stdout)
        self.assertNotEqual(self.invoke("--group", "logical").returncode, 0)
        cache = self.root / "databasus-ci-tests.json"
        original = cache.read_text()
        for key in ("platform", "revision"):
            changed = json.loads(original)
            changed["identity"][key] = "wrong"
            cache.write_text(json.dumps(changed))
            self.assertIn("differs from preflight", self.invoke("--group", "other").stderr)
        changed = json.loads(original)
        changed["plans"]["other"]["backend"][0]["packages"] = []
        cache.write_text(json.dumps(changed))
        self.assertIn("invalid backend packages", self.invoke("--group", "other").stderr)

        changed = json.loads(original)
        changed["plans"]["other"]["backend"][0]["pattern"] = ""
        cache.write_text(json.dumps(changed))
        failed = self.invoke("--group", "other")
        self.assertNotEqual(failed.returncode, 0)
        self.assertIn("invalid preflight", failed.stderr)
        self.assertNotIn("] starting", failed.stdout)

    def test_cleanup_failure_overrides_a_passing_test(self) -> None:
        source = self.package / "sum_test.go"
        source.write_text(
            source.read_text().replace('t.Fatal("deliberate test failure")', 't.Log("marked")')
        )
        self.plan.write_text(make_plan("backend ./arithmetic -run '^TestFailure$'"))
        result = self.invoke("--change", "example")
        self.assertNotEqual(result.returncode, 0)
        log = next((self.root / "temp").glob("*.log")).read_text()
        self.assertIn("executed 1 tests", log)
        self.assertIn("cleanup failed", log)

    def exclude_test(self, name: str) -> None:

        rules_path = self.backend / "internal/lib/testplatform/groups.json"
        groups = json.loads(rules_path.read_text())
        groups.append(
            {
                "name": "Unavailable",
                "targets": ["arithmetic:" + name],
                "platforms": ["windows/amd64" if os.name != "nt" else "linux/amd64"],
            }
        )
        rules_path.write_text(json.dumps(groups))

    def test_unguarded_test_excluded_inside_a_mixed_package(self) -> None:
        self.exclude_test("TestFailure")
        exclude_suites(self.backend)
        full = self.invoke()
        self.assertEqual(full.returncode, 0, full.stderr)
        self.assertIn("executed 1 tests", full.stdout)
        for selector in ("backend ./arithmetic", "backend ./arithmetic -run '^Test'"):
            self.plan.write_text(make_plan(selector))
            result = self.invoke("--change", "example")
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertIn("executed 1 tests", result.stdout)
            self.assertIn("TestFailure", result.stdout)

    def test_ci_rejects_an_explicitly_excluded_child_before_setup(self) -> None:
        self.exclude_test("TestSum/adds")
        self.environment.update(
            GITHUB_JOB="job", RUNNER_TEMP=str(self.root), REQUIRED_TESTS="./arithmetic:TestSum/adds"
        )
        result = self.invoke("--prepare-job", "other")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("required check ./arithmetic:TestSum/adds excluded", result.stderr)
        self.assertFalse((self.root / "databasus-ci-tests.json").exists())

    def prepare_repository_package(self, package: str) -> None:
        use_repository_backend(self.backend)

        # A cold backend build can exhaust the runner's deadline before the selected test starts.
        subprocess.run(
            ["go", "test", "-c", "-o", os.devnull, package],
            cwd=self.backend,
            env=self.environment,
            check=True,
            timeout=600,
        )

    def test_cpu_only_sibling_does_not_start_postgres(self) -> None:
        package = "./internal/modules/backups/internal/pipeline"
        self.prepare_repository_package(package)
        self.plan.write_text(make_plan(f"backend {package} -run '^TestNewPostgresqlSizeEstimate$'"))

        result = self.invoke("--change", "example")

        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertNotIn("[database]", result.stdout)
        self.assertIn("executed ", result.stdout)

    def test_required_neon_without_credentials_is_an_error_at_subtest_depth(self) -> None:
        package = "./internal/modules/backups/e2e/postgresql/neon"
        self.prepare_repository_package(package)
        self.plan.write_text(
            make_plan(
                f"backend {package} -run '^TestBackupAndRestoreOnNeon$/^restores_every_backup_of_the_owner_and_a_limited_user_into_a_new_database_and_over_the_source$'"
            )
        )

        self.environment.pop("TEST_NEON_DATABASE_URL", None)
        for setting in (None, "false", "true"):
            with self.subTest(required=setting):
                self.environment.pop("TEST_IS_NEON_REQUIRED", None)
                if setting:
                    self.environment["TEST_IS_NEON_REQUIRED"] = setting
                result = self.invoke("--change", "example")
                output = result.stdout + result.stderr
                self.assertEqual(result.returncode == 0, setting != "true", output)
                self.assertIn("TEST_NEON_DATABASE_URL is empty", output)
                if setting != "true":
                    self.assertIn("skipped every test", output)

    def test_logs_empty_and_invalid_plans(self) -> None:
        for line, code in (("none", 0), ("suite invalid", 1)):
            self.plan.write_text(make_plan(line))
            result = self.invoke("--change", "example")
            self.assertEqual(result.returncode, code, result.stderr)
            path = Path(result.stdout.splitlines()[0].removeprefix("log: "))
            report = path.read_text()
            self.assertIn("platform ", report)
            self.assertIn("revision ", report)
            self.assertIn("local changes True", report)
            self.assertNotIn("] starting", report)

    def test_excluded_windows_selector_requires_valid_go_names(self) -> None:
        patroni = "./internal/modules/backups/e2e/postgresqlphysical/patroni"
        directory = self.backend / patroni
        directory.mkdir(parents=True)
        (directory / "physical_test.go").write_text(
            'package patroni; import "testing"; func TestPatroniRecoveryPostgres17(t *testing.T){ t.Fatal("started") }'
        )
        if os.name != "nt":
            rules = self.backend / "internal/lib/testplatform/groups.json"
            groups = json.loads(rules.read_text())
            for group in groups:
                if "internal/modules/backups/e2e/postgresqlphysical" in group.get("targets", []):
                    group["platforms"] = ["windows/amd64"]
            rules.write_text(json.dumps(groups))
        for pattern, code in (
            ("^TestPatroniRecoveryPostgres17$", 0),
            ("^TestPatroniRecoveryPostgres17$/unknown", 1),
            ("^(?=TestPatroniRecoveryPostgres17$)", 1),
            ("^TestTypo$", 1),
        ):
            self.plan.write_text(make_plan(f"backend {patroni} -run '{pattern}'"))
            result = self.invoke("--change", "example")
            self.assertEqual(result.returncode, code, result.stderr)
            self.assertNotIn("] starting", result.stdout)
            if not code:
                self.assertIn("executed 0 tests", result.stdout)
                self.assertIn("excluded", result.stdout)

        self.plan.write_text(make_plan("backend ./arithmetic"))
        self.exclude_test("TestFailure")
        (self.package / "sum_test.go").write_text("""
package arithmetic
import ("testing";"databasus-backend/internal/lib/testplatform")
func TestSum(t *testing.T){}
func TestFailure(t *testing.T){
    testplatform.Require(t,"arithmetic")
    t.Fatal("platform exclusion ignored")
}
""")
        result = self.invoke("--change", "example")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("TestFailure", result.stdout)
        self.assertIn("executed 1 tests", result.stdout)

    def test_group_respects_package_specific_exclusions(self) -> None:
        self.exclude_test("TestFailure")
        other = self.backend / "other"
        other.mkdir()
        (other / "other_test.go").write_text(
            'package other; import "testing"; func TestFailure(t *testing.T){}'
        )
        result = self.invoke("--group", "other")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout.count("executed 1 tests"), 2, result.stdout)

    def test_runtime_exclusions_do_not_count_the_version_parent(self) -> None:
        package = self.backend / "internal/lib/testcontainers"
        package.mkdir()
        for file in ("unavailable_images.go", "version_server.go"):
            shutil.copyfile(ROOT / "backend/internal/lib/testcontainers" / file, package / file)
        policy = json.loads(
            (ROOT / "backend/internal/lib/testcontainers/unavailable_images.json").read_text()
        )
        policy["amd64"] = policy["arm64"]
        (package / "unavailable_images.json").write_text(json.dumps(policy))
        (self.package / "sum_test.go").write_text("""package arithmetic
import ("testing";"os"; containers "databasus-backend/internal/lib/testcontainers")
func TestVersions(t *testing.T) {
 for _,image:=range []string{"mysql:5.7","mariadb:5.5","mysql:8.0"}{
 t.Run(image,func(t *testing.T){
 get:=containers.NewVersionServer(t,image,func(t *testing.T,image string)string{
 mark:=func(line string){
 file,err:=os.OpenFile(os.Getenv("REQUESTS"),os.O_CREATE|os.O_APPEND|os.O_WRONLY,0600)
 if err!=nil{t.Fatal(err)}
 defer file.Close()
 file.WriteString(line+"\\n")
 }
 mark("start "+image)
 containers.CleanupOwner(t).Cleanup(func(){mark("cleanup "+image)})
 return image
 })
 for _,child:=range []string{"backup","restore"}{
 t.Run(child,func(t *testing.T){get(t)})
 }
 })
 }
}
""")
        marker = self.root / "requests"
        self.environment["REQUESTS"] = str(marker)
        for version in ("mysql:5[.]7", "mariadb:5[.]5", "mysql:8[.]0$/^unknown"):
            self.plan.write_text(
                make_plan(f"backend ./arithmetic -run '^TestVersions$/^{version}$'")
            )
            result = self.invoke("--change", "example")
            self.assertFalse(marker.exists())
            if "unknown" in version:
                self.assertNotEqual(result.returncode, 0)
                self.assertIn("matched no test", result.stderr)
            else:
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertIn(
                    "no applicable tests on this platform, executed 0 tests", result.stdout
                )
                self.assertIn("/backup:", result.stdout)
                self.assertNotIn("backend-selector-1 passed", result.stdout)
        self.plan.write_text(make_plan("backend ./arithmetic"))
        result = self.invoke("--change", "example")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("executed 2 tests", result.stdout)
        self.assertEqual(marker.read_text().splitlines(), ["start mysql:8.0", "cleanup mysql:8.0"])

    def test_required_group_must_execute_a_leaf(self) -> None:
        for reason in ("offline", "platform exclusion: no image"):
            (self.package / "sum_test.go").write_text(
                'package arithmetic; import "testing"; func TestSum(t *testing.T){t.Skip("'
                + reason
                + '")}'
            )
            self.environment.pop("GITHUB_ACTIONS", None)
            self.assertEqual(self.invoke("--group", "other").returncode, 0)
            self.environment.update(
                GITHUB_ACTIONS="true", GITHUB_JOB="job", RUNNER_TEMP=str(self.root)
            )
            prepared = self.invoke("--prepare-job", "other")
            self.assertEqual(prepared.returncode, 0, prepared.stderr)
            result = self.invoke("--group", "other")
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("required CI group other executed no tests", result.stderr)

    def test_local_group_and_recursive_overlap_use_separate_package_limits(self) -> None:
        (self.package / "sum_test.go").write_text(
            'package arithmetic; import "testing"; func TestSum(t *testing.T){}'
        )
        for directory in ("slow", "slower"):
            child = self.package / directory
            child.mkdir()
            (child / "sum_test.go").write_text(
                'package arithmetic; import "testing"; func TestSum(t *testing.T){ t.Run("adds",func(t *testing.T){}) }'
            )
        (self.backend / "test-slow-packages.txt").write_text(
            "databasus-backend/arithmetic/slower\ndatabasus-backend/arithmetic/slow\n"
        )
        self.plan.write_text(
            make_plan(
                "backend ./arithmetic/... -run '^TestSum$/^adds$'",
                "backend ./arithmetic/...",
                "backend ./arithmetic",
            )
        )
        result = self.invoke("--change", "example")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            result.stdout.count("ok  \tdatabasus-backend/arithmetic\t"), 3, result.stdout
        )
        from testing.backend_runs import get_go_arguments

        with patch("testing.test_selection.ROOT", self.root), patch.dict(os.environ, CI=""):
            for selection in (
                test_selection.select_group("other"),
                test_selection.select_local("example"),
            ):
                slow = next(run for run in selection.backend if run.is_slow)
                ordinary = next(run for run in selection.backend if not run.is_slow)
                packages = [
                    package for run in selection.backend if run.is_slow for package in run.packages
                ]
                repeats = 1 if selection.group else 2
                self.assertEqual(
                    packages, ["./arithmetic/slower"] * repeats + ["./arithmetic/slow"] * repeats
                )
                self.assertIn("60m", get_go_arguments(slow, selection.group))
                self.assertIn("15m", get_go_arguments(ordinary, selection.group))

    def test_hidden_commands_resolve_the_same_plan_and_group_from_each_module(self) -> None:
        self.plan.write_text(make_plan("backend ./arithmetic -run '^TestSum$/^adds$'"))
        (self.package / "sum_test.go").write_text("""package arithmetic
import "testing"
func TestSum(t *testing.T){ t.Run("adds",func(t *testing.T){}) }
""")
        frontend = self.root / "frontend"
        frontend.mkdir()
        config = (ROOT / "mise.toml").read_text(encoding="utf-8")
        versions = tomllib.loads(config)["tools"]
        tasks = ["[tools]", f'go = "{versions["go"]}"', f'python = "{versions["python"]}"']
        shutil.copy2(ROOT / "mise.lock", self.root / "mise.lock")
        for name in ("test-group", "test-change"):
            start = config.index("[tasks." + name + "]")
            tasks.append(config[start : config.index("\n\n", start)])
        (self.root / "mise.toml").write_text("\n\n".join(tasks))
        self.environment["MISE_TRUSTED_CONFIG_PATHS"] = str(self.root)
        for folder in (self.root, self.backend, frontend):
            for command in (("test-change", "example"), ("test-group", "other")):
                with self.subTest(folder=folder, command=command):
                    run = subprocess.run(
                        ["mise", "run", *command],
                        cwd=folder,
                        env=self.environment,
                        text=True,
                        capture_output=True,
                        timeout=90,
                    )
                    self.assertEqual(run.returncode, 0, run.stdout + run.stderr)
                    self.assertIn("executed 1 tests", run.stdout)
                    self.assertIn("local changes True", run.stdout)
                    self.assertIn("revision ", run.stdout)
                    self.assertIn("0 failures", run.stdout)
        for arguments in (
            [],
            ["other", "extra"],
            ["./arithmetic"],
            ["other", "-run", "TestSum"],
            ["other-0-of-3"],
            ["other-4-of-3"],
        ):
            result = subprocess.run(
                ["mise", "run", "test-group", *arguments],
                cwd=self.root,
                env=self.environment,
                text=True,
                capture_output=True,
                timeout=60,
            )
            self.assertNotEqual(result.returncode, 0, arguments)
            self.assertNotIn("] starting", result.stdout)

    def install_browser_commands(self) -> None:
        binary = self.root / "bin"
        binary.mkdir()
        stub = binary / "stub.go"
        stub.write_text(r"""package main
import("fmt";"os";"strings";"path/filepath")
func main(){
 name:=strings.TrimSuffix(filepath.Base(os.Args[0]),".exe")
 args:=strings.Join(os.Args[1:]," ")
 if name!="docker" {fmt.Println(name,args)}
 if name=="xvfb-run" && strings.Contains(args,"desktop_e2e_linux.py"){
 fmt.Println("Verified upgraded")
 if os.Getenv("OMIT_RECOVERY")==""{fmt.Println("Verified recovered")}
 }
 if name=="docker"{
 if _,filter,ok:=strings.Cut(args,"--filter ");ok&&os.Getenv("FAIL_COMMAND")!=""{
 log,_:=os.OpenFile("docker.log",os.O_APPEND|os.O_CREATE|os.O_WRONLY,0600)
 fmt.Fprintln(log,filter)
 log.Close()
 }
 if os.Args[1]=="build"{
 os.WriteFile(os.Args[3],[]byte("sha256:fixture"),0600)
 } else if os.Args[1]=="image" && os.Args[2]=="inspect" {fmt.Println("sha256:fixture")}
 }
 if name=="pnpm" {
 for _,arg:=range os.Args{
 if report,ok:=strings.CutPrefix(arg,"--outputFile.json=");ok{
 if !strings.Contains(args," "+os.Getenv("DATABASUS_VITEST_PATH"))||os.Getenv("DATABASUS_VITEST_PATH")==""{os.Exit(1)}
 path:=""
 if strings.Contains(args,"src/features/edit-notifier/"){path="src/features/edit-notifier/edit.test.ts"}
 if strings.Contains(args,"tooling/runChild.test.ts -t waits for descendant"){path="tooling/runChild.test.ts"}
 if path!=""{os.WriteFile(report,[]byte(fmt.Sprintf(`{"testResults":[{"name":"frontend/%s","assertionResults":[{"status":"passed"}]}]}`,path)),0600)}
 }
 }
 }
 if failure:=os.Getenv("FAIL_COMMAND");failure!=""&&strings.Contains(name+" "+args,failure){os.Exit(33)}
}
""")
        extension = ".exe" if os.name == "nt" else ""
        executable = binary / ("pnpm" + extension)
        subprocess.run(["go", "build", "-o", str(executable), str(stub)], check=True, cwd=self.root)
        for name in ("docker", "mise", "uv", "bwrap", "xvfb-run", "Xvfb", "xauth", "aa-exec"):
            shutil.copy2(executable, binary / (name + extension))
        self.environment["PATH"] = str(binary) + os.pathsep + self.environment["PATH"]
        self.environment.pop("DATABASUS_IMAGE", None)
        (self.root / "frontend/src/features/edit-notifier").mkdir(parents=True)
        (self.root / "frontend/tooling").mkdir()
        (self.root / "frontend/tooling/runChild.test.ts").touch()

    def test_browser_plans_use_discovery_and_isolate_preparation_failures(self) -> None:
        self.install_browser_commands()
        self.environment["DATABASUS_DESKTOP_APP"] = str(create_desktop_app(self.root))
        (self.package / "sum_test.go").write_text(
            'package arithmetic;import "testing";func TestSum(t *testing.T){}'
        )
        rules = self.backend / "internal/lib/testplatform/groups.json"
        groups = json.loads(rules.read_text())
        if os.name != "nt":
            for group in groups:
                if "scripts" in group.get("suites", []):
                    group["platforms"] = ["windows/amd64"]
            rules.write_text(json.dumps(groups))
        names = [
            "browser-ui",
            "e2e-unit",
            "e2e-browser",
            "lifecycle",
            "lifecycle-interruption-checks",
            "scripts",
            "review-hooks",
        ]
        self.plan.write_text(
            make_plan("frontend src/features/edit-notifier", *("suite " + name for name in names))
        )
        for args in ((), ("--change", "example")):
            result = self.invoke(*args)
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
            self.assertNotIn("desktop-e2e-", result.stdout)
            if args:
                self.assertIn("src/features/edit-notifier/", result.stdout)
            for name in ("scripts", "review-hooks"):
                self.assertIn("excluded " + name + ": Scripts and review hooks", result.stdout)
                self.assertNotIn(f"[{name}] starting", result.stdout)
            for name in (
                "frontend-selector-1" if args else "frontend",
                "browser-ui",
                "e2e-unit",
                "e2e-browser",
                "lifecycle-crashed-runs",
                "lifecycle-interruption-checks",
                *(f"lifecycle-{index}-of-7" for index in range(1, 8)),
            ):
                self.assertEqual(result.stdout.count(f"  {name} passed "), 1, result.stdout)
            self.assertLess(
                result.stdout.index("lifecycle-crashed-runs passed"),
                result.stdout.index("[lifecycle-interruption-checks] starting"),
            )
            self.assertLess(
                result.stdout.index("lifecycle-interruption-checks passed"),
                result.stdout.index("[e2e-browser] starting"),
            )
        tooling = "frontend tooling/runChild.test.ts -t 'waits for descendant'"
        for line in ("suite browser-ui", tooling):
            self.plan.write_text(make_plan(line))
            result = self.invoke("--change", "example")
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(result.stdout.count("pnpm --dir frontend test "), int(line == tooling))
            self.assertEqual(
                result.stdout.count("pnpm --dir frontend test:browser "), int(line != tooling)
            )
        self.plan.write_text(
            make_plan(
                tooling,
                "suite browser-ui",
                "suite upgrade",
                "suite e2e-browser",
            )
        )
        for failure in (
            "",
            "docker build",
            "frontend install",
            "frontend test:browser",
            "--reporter=json",
        ):
            self.environment["FAIL_COMMAND"] = failure
            result = self.invoke("--change", "example")
            self.assertEqual(result.returncode == 0, not failure, result.stdout + result.stderr)
            if failure != "frontend install":
                self.assertEqual(
                    result.stdout.count("tooling/runChild.test.ts -t waits for descendant"),
                    1,
                    result.stdout,
                )
                self.assertEqual(result.stdout.count("pnpm --dir frontend test "), 1)
                self.assertEqual(
                    "  browser-ui passed " in result.stdout, failure != "frontend test:browser"
                )
                self.assertEqual(
                    "  frontend-selector-1 passed " in result.stdout, failure != "--reporter=json"
                )
            for name in ("browser-ui", "frontend-selector-1"):
                self.assertEqual(
                    f"[{name}] starting" in result.stdout, failure != "frontend install"
                )
            self.assertEqual("[e2e-browser] starting" in result.stdout, failure != "docker build")
            if os.name == "nt":
                self.assertIn("excluded upgrade: Server image", result.stdout)
                self.assertNotIn("[upgrade] starting", result.stdout)
        self.plan.write_text(make_plan("suite lifecycle", "suite lifecycle-interruption-checks"))
        self.environment["CI"] = "true"
        result = self.invoke("--change", "example")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing DATABASUS_IMAGE", result.stderr)
        self.assertIn("lifecycle-interruption-checks passed", result.stdout)
        self.assertNotIn("[lifecycle-crashed-runs] starting", result.stdout)

    def test_ci_lifecycle_shard_round_trip_and_invalid_shard_rejection(self) -> None:
        self.install_browser_commands()
        self.environment.update(
            GITHUB_ACTIONS="true",
            CI="true",
            GITHUB_JOB="test-e2e-browser-lifecycle",
            RUNNER_TEMP=str(self.root),
        )
        first_shard = "lifecycle-failures-1-of-2"
        second_shard = "lifecycle-failures-2-of-2"

        prepared = self.invoke("--prepare-job", first_shard, second_shard)

        self.assertEqual(prepared.returncode, 0, prepared.stderr)

        without_image = self.invoke("--group", first_shard)

        self.assertNotEqual(without_image.returncode, 0)
        self.assertIn("missing DATABASUS_IMAGE", without_image.stderr)
        self.assertNotIn("e2e:lifecycle", without_image.stdout)

        self.environment["DATABASUS_IMAGE"] = "databasus-candidate:test-arm64"

        for shard_group, fraction in ((first_shard, "1/2"), (second_shard, "2/2")):
            with self.subTest(group=shard_group):
                completed = self.invoke("--group", shard_group)

                self.assertEqual(completed.returncode, 0, completed.stderr)
                self.assertIn(
                    f"mise run e2e:lifecycle failures --shard {fraction}", completed.stdout
                )
                self.assertRegex(completed.stdout, rf"  {shard_group} passed [0-9]+s")

        cache = self.root / "databasus-ci-tests.json"
        tampered = json.loads(cache.read_text(encoding="utf-8"))
        tampered["plans"][first_shard]["suites"] = ["lifecycle-isolation"]
        cache.write_text(json.dumps(tampered), encoding="utf-8")

        mismatch = self.invoke("--group", first_shard)

        self.assertNotEqual(mismatch.returncode, 0)
        self.assertIn("invalid preflight", mismatch.stderr)
        self.assertNotIn("] starting", mismatch.stdout)

        invalid_group = "lifecycle-failures-0-of-2"

        rejected_prepare = self.invoke("--prepare-job", invalid_group)

        self.assertNotEqual(rejected_prepare.returncode, 0)
        self.assertNotIn("] starting", rejected_prepare.stdout)

        self.environment["GITHUB_ACTIONS"] = ""

        rejected_group = self.invoke("--group", invalid_group)

        self.assertNotEqual(rejected_group.returncode, 0)
        self.assertNotIn("] starting", rejected_group.stdout)
