import ctypes
import fcntl
import json
import os
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import textwrap
import time
import unittest
from collections.abc import Callable, Sequence
from pathlib import Path
from typing import TextIO

from ci.workflow_jobs import get_jobs

from testing.tests.runner_project import (
    create_desktop_app,
    create_project,
    exclude_suites,
    get_environment,
)
from testing.tests.test_plan_test import make_plan

REPOSITORY_ROOT = Path(__file__).resolve().parents[3]
BROWSER_SUITE_CALL = "mise run e2e:browser"
UPGRADE_TEST_CALL = "mise run backend:test-upgrade"
IMAGE_BUILD_CALL = "docker build --tag databasus-test-run:local"
TEST_RUN_IMAGE = "databasus-test-run:local"
LIFECYCLE_SHARD_COUNT = 7
LIFECYCLE_SHARD_CALLS = tuple(
    f"mise run e2e:lifecycle --without-crashed-run-probes --shard {shard}/{LIFECYCLE_SHARD_COUNT}"
    for shard in range(1, LIFECYCLE_SHARD_COUNT + 1)
)
CRASHED_RUN_PROBES_CALL = "mise run e2e:lifecycle --only-crashed-run-probes"
INTERRUPTION_CHECKS_CALL = (
    "uv run --locked --project e2e/browser pytest e2e/browser/lifecycle_interruption"
)
TIME_ZERO_CALLS = (
    "python3 -m unittest discover -s scripts -p *_test.py",
    "python3 -m unittest discover -s .agent-hooks -p *_test.py",
    "mise run e2e:unit",
    "pnpm --dir frontend test:browser --project=ui",
    CRASHED_RUN_PROBES_CALL,
    IMAGE_BUILD_CALL,
)
SUITE_CALLS = (
    *TIME_ZERO_CALLS,
    UPGRADE_TEST_CALL,
    INTERRUPTION_CHECKS_CALL,
    BROWSER_SUITE_CALL,
    *LIFECYCLE_SHARD_CALLS,
)
BROWSER_RUN_CALLS = (BROWSER_SUITE_CALL, *LIFECYCLE_SHARD_CALLS)
TEST_RUN_LOCK_NAME = "databasus-test-run.lock"
WAIT_TIMEOUT_SECONDS = 30
CHANGE_NAME = "notify-on-retry"
# A run started in the background, such as a suite of the full test run, ignores SIGINT, and bash
# cannot trap a signal ignored when it starts, so the interrupted command gets the default back.
DEFAULT_INTERRUPT_COMMAND = ("env", "--default-signal=INT")
RUN_LABEL_FILTER = "label=databasus.test-run="
ROOT_RUN_LABEL_FILTER = "label=databasus.test-root-run="

STUB_SOURCES = {
    "aa-exec": 'shift 3; exec "$@"',
    "bwrap": 'while [[ "$1" != -- && $# -gt 0 ]]; do shift; done; shift; exec "$@"',
    "Xvfb": "exit 1",
    "xauth": "exit 1",
    "xvfb-run": 'shift; exec "$@"',
    "node": 'if [[ "$1" != desktop/build.js ]]; then exec "$REAL_NODE" "$@"; fi',
    "docker": """
        echo "$(date +%s.%N) docker $*" >>"$STUB_CALLS"
        if [[ "$1 $2" == "image inspect" ]]; then echo sha256:stub; fi
        if [[ "$1" == build ]]; then
            echo sha256:stub >"$3"
            if [[ -n "$STUB_BARRIER" ]]; then
                until [[ -e "$STUB_BARRIER" ]]; do sleep .05; done
            fi
            sleep "${STUB_DOCKER_BUILD_SECONDS:-0}"
            echo "$(date +%s.%N) docker finished $*" >>"$STUB_CALLS"
            exit "${STUB_DOCKER_BUILD_EXIT_STATUS:-0}"
        fi
        resource_prefix=""
        if [[ "$*" == *"label=databasus.test-root-run="* ]]; then
            if [[ "${STUB_DOCKER_CHILD_RESOURCES:-0}" == 1 ]]; then
                resource_prefix="child-"
            fi
        fi
        case "$1 $2" in
            "ps -aq") echo "${resource_prefix}container-of-run" ;;
            "network ls") echo "${resource_prefix}network-of-run" ;;
            "volume ls") echo "${resource_prefix}volume-of-run" ;;
        esac
    """,
    "go": """
        if [[ "$1" == -C ]]; then shift 2; fi
        if [[ "$1" == run ]]; then exec "$REAL_GO" -C backend run ./tools/testplatform "$3"; fi
        if [[ "$1" == list && "$2" == -deps ]]; then
            echo "$(date +%s.%N) go $*" >>"$STUB_CALLS"
            echo databasus-backend/internal/lib/testdb
            exit "${STUB_GO_LIST_EXIT_STATUS:-0}"
        fi
        if [[ "$1" == test ]]; then
            if [[ -n "$DATABASUS_TEST_DATABASE_REQUEST" ]]; then
                mkdir -p "$DATABASUS_TEST_DATABASE_REQUEST"
                while [[ ! -e "$DATABASUS_TEST_DATABASE_REQUEST.ready" ]]; do
                    [[ ! -e "$DATABASUS_TEST_DATABASE_REQUEST.failed" ]] || exit 1
                    sleep 0.05
                done
            fi
            set -- "${@/#.\\//databasus-backend/}"
            echo "$(date +%s.%N) go test run_id=${DATABASUS_TEST_RUN_ID:-}" >>"$STUB_CALLS"
            echo "$(date +%s.%N) root-run ${DATABASUS_TEST_ROOT_RUN_ID:-}" >>"$STUB_CALLS"
            echo "$(date +%s.%N) go selection $*" >>"$STUB_CALLS"
            echo "output of go test"
            if [[ " $* " == *" -run "* ]]; then
                "$REAL_GO" -C backend "$@" || exit $?
            else
                for package in "$@"; do
                    if [[ "$package" == databasus-backend/* ]]; then
                        printf '{"Action":"pass","Package":"%s","Test":"TestSource"}\\n' "$package"
                    fi
                done
            fi
            sleep "${STUB_GO_TEST_SECONDS:-0}"
            echo "$(date +%s.%N) go finished $*" >>"$STUB_CALLS"
            if [[ " $* " == *" databasus-backend/internal/lib/slow "* ]]; then
                exit "${STUB_GO_SLOW_TEST_EXIT_STATUS:-${STUB_GO_TEST_EXIT_STATUS:-0}}"
            fi
            exit "${STUB_GO_TEST_EXIT_STATUS:-0}"
        else
            echo "$(date +%s.%N) go $*" >>"$STUB_CALLS"
        fi
    """,
    "pnpm": """
        echo "$(date +%s.%N) pnpm $*" >>"$STUB_CALLS"
        if [[ "pnpm $*" == "${STUB_FAIL_COMMAND:-}" ]]; then exit 1; fi
        if [[ "$2" == desktop && "$3" == test* ]]; then
            echo "$(date +%s.%N) desktop $3 $DATABASUS_DESKTOP_APP $TMPDIR" >>"$STUB_CALLS"
            if [[ -f desktop/package.json ]]; then exec "$REAL_PNPM" "$@"; fi
            if [[ -n "$BREAK_CLEANUP" && "$3" == test:offline ]]; then
                rmdir "$TMPDIR" && touch "$TMPDIR"
            fi
        fi
        if [[ "$3" == build ]]; then exit "${STUB_BUILD_STATUS:-0}"; fi
        if [[ "$3" == install ]]; then
            exit "${STUB_PNPM_INSTALL_EXIT_STATUS:-0}"
        fi
        report_file=""
        paths=()
        is_test_name_next=false
        for argument in "${@:4}"; do
            if [[ "$is_test_name_next" == true ]]; then
                is_test_name_next=false
                continue
            fi
            case "$argument" in
                --outputFile.json=*) report_file=${argument#--outputFile.json=} ;;
                -t) is_test_name_next=true ;;
                -*) ;;
                *) paths+=("$argument") ;;
            esac
        done
        if [[ -n "$report_file" && ! -v STUB_NO_REPORT ]]; then
            results=""
            if [[ -v STUB_VITEST_FILES ]]; then
                for file in $STUB_VITEST_FILES; do
                    results+="${results:+,}{\\"name\\":\\"$2/$file\\",\\"assertionResults\\":[{\\"fullName\\":\\"page shows the error\\",\\"status\\":\\"passed\\"}]}"
                done
            elif [[ "${STUB_VITEST_EMPTY:-0}" != 1 ]]; then
                for path in "${paths[@]}"; do
                    results+="${results:+,}{\\"name\\":\\"$2/$path/stub.test.tsx\\",\\"assertionResults\\":[{\\"fullName\\":\\"page shows the error\\",\\"status\\":\\"passed\\"}]}"
                done
            fi
            echo "{\\"testResults\\":[$results]}" >"$report_file"
        fi
        echo "output of pnpm"
        sleep "${STUB_PNPM_SECONDS:-0}"
        echo "$(date +%s.%N) pnpm finished" >>"$STUB_CALLS"
        exit "${STUB_PNPM_EXIT_STATUS:-0}"
    """,
    "python": """
        case "${1:-}" in
            */scripts/test_plan.py | */scripts/go_test_report.py) exec "$REAL_PYTHON" "$@" ;;
        esac
        echo "$(date +%s.%N) python3 $*" >>"$STUB_CALLS"
        if [[ "python3 $*" == "${STUB_FAIL_COMMAND:-}" ]]; then exit 1; fi
    """,
    "uv": """
        echo "$(date +%s.%N) uv $*" >>"$STUB_CALLS"
        if [[ "uv $*" == "${STUB_FAIL_COMMAND:-}" ]]; then exit 1; fi
        if [[ "$1" == sync && -n "$STUB_BARRIER" ]]; then
            until [[ -e "$STUB_BARRIER" ]]; do sleep .05; done
        fi
        echo "$(date +%s.%N) uv finished $*" >>"$STUB_CALLS"
    """,
    "mise": """
        echo "$(date +%s.%N) mise $*" >>"$STUB_CALLS"
        if [[ "mise $*" == "${STUB_FAIL_COMMAND:-}" ]]; then exit 1; fi
        case "$*" in
            "run backend:test-upgrade")
                echo "$(date +%s.%N) image ${DATABASUS_IMAGE:-} for $*" >>"$STUB_CALLS"
                sleep "${STUB_UPGRADE_TEST_SECONDS:-0}"
                echo "$(date +%s.%N) mise finished $*" >>"$STUB_CALLS"
                exit "${STUB_UPGRADE_TEST_EXIT_STATUS:-0}"
                ;;
            "run e2e:browser")
                echo "$(date +%s.%N) image ${DATABASUS_IMAGE:-} for $*" >>"$STUB_CALLS"
                sleep "${STUB_BROWSER_SUITE_SECONDS:-0}"
                echo "$(date +%s.%N) mise finished $*" >>"$STUB_CALLS"
                exit "${STUB_BROWSER_SUITE_EXIT_STATUS:-0}"
                ;;
            "run e2e:lifecycle --without-crashed-run-probes --shard "*)
                sleep "${STUB_LIFECYCLE_SECONDS:-0}"
                echo "$(date +%s.%N) mise finished $*" >>"$STUB_CALLS"
                ;;
            "run e2e:lifecycle --only-crashed-run-probes")
                sleep "${STUB_CRASHED_RUN_PROBES_SECONDS:-0}"
                echo "$(date +%s.%N) mise finished $*" >>"$STUB_CALLS"
                ;;
        esac
    """,
}

SLOW_PACKAGE_LIST = """# A comment
databasus-backend/internal/modules/backups/e2e/postgresqlphysical/cnpg
databasus-backend/internal/modules/backups/e2e/postgresqlphysical/patroni
databasus-backend/internal/lib/slower
databasus-backend/internal/lib/slow
"""


def get_package_limit(go_selection: list[str]) -> int:
    return int(
        next(argument for argument in go_selection if argument.startswith("-p="))[len("-p=") :]
    )


class TestScriptTestCase(unittest.TestCase):
    """Runs a copy of scripts/run_tests.py in a checkout of its own, so the machine's real locks stay out
    of the test."""

    def setUp(self) -> None:
        self.workspace = Path(tempfile.mkdtemp(prefix="test-sh-"))
        self.addCleanup(shutil.rmtree, self.workspace, ignore_errors=True)

        self.checkout = self.workspace / "checkout"
        backend = create_project(self.checkout)
        for path in ("src/features/edit-notifier", "src/entities/database", "src/shared"):
            (self.checkout / "frontend" / path).mkdir(parents=True)
        packages = [
            "internal/lib/ordinary",
            "internal/lib/slow",
            "internal/lib/slower",
            "migrations",
            "tools/archlint",
            "newdirectory/fresh",
            "internal/lib/e2e/upgrade",
            "e2e/upgrade",
            "e2e/upgrade/upgradecheck",
            "internal/agent/e2e",
            "internal/modules/backups/e2e/mysql",
            "internal/modules/backups/e2e/postgresqlphysical/patroni",
            "internal/modules/backups/e2e/postgresqlphysical/cnpg",
            "internal/modules/instancebackups/e2e",
        ]
        for package in packages:
            directory = backend / package
            directory.mkdir(parents=True, exist_ok=True)
            (directory / "fixture_test.go").write_text(
                'package fixture; import "testing"\n'
                'func TestSource(t *testing.T){ t.Run("postgres:17",func(t *testing.T){}) }\n'
            )
        (self.checkout / "backend" / "test-slow-packages.txt").write_text(SLOW_PACKAGE_LIST)

        self.lock_directory = self.workspace / "locks"
        self.lock_directory.mkdir()
        self.calls_path = self.workspace / "calls"
        self.calls_path.touch()

        self.stubs_directory = self.workspace / "stubs"
        self.stubs_directory.mkdir()
        for name, source in STUB_SOURCES.items():
            stub_path = self.stubs_directory / name
            stub_path.write_text("#!/usr/bin/env bash\n" + textwrap.dedent(source))
            stub_path.chmod(0o755)

        script = self.checkout / "scripts/run_tests.py"
        script.write_text(script.read_text().replace("sys.executable,", '"python",'))

        tools = self.checkout / "scripts/desktop_tools.py"
        tools.rename(tools.with_name("bundle_tools.py"))
        tools.write_text(
            "import os, sys\nfrom bundle_tools import TOOL_DIRECTORIES, require_file\n"
            'if __name__ == "__main__":\n    os.execvp("python", ["python", *sys.argv])\n'
        )

        self.environment = {
            "REAL_GO": shutil.which("go") or "go",
            **get_environment(self.lock_directory),
            "PATH": f"{self.stubs_directory}:{os.environ['PATH']}",
            "STUB_CALLS": str(self.calls_path),
            "REAL_NODE": shutil.which("node") or "node",
            "REAL_PNPM": shutil.which("pnpm") or "pnpm",
            "REAL_PYTHON": sys.executable,
        }

    def start_script(
        self, extra_environment: dict[str, str] | None = None, arguments: Sequence[str] = ()
    ) -> subprocess.Popen[str]:
        script = subprocess.Popen(
            [
                *DEFAULT_INTERRUPT_COMMAND,
                sys.executable,
                str(self.checkout / "scripts" / "run_tests.py"),
                *arguments,
            ],
            env={**self.environment, **(extra_environment or {})},
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            start_new_session=True,
        )
        self.addCleanup(self.stop_script, script)

        return script

    def write_plan(self, *selection_lines: str, change_name: str = CHANGE_NAME) -> None:
        for line in selection_lines:
            if line.startswith("frontend "):
                (self.checkout / "frontend" / line.split()[1]).mkdir(parents=True, exist_ok=True)
        change_directory = self.checkout / "openspec" / "changes" / change_name
        change_directory.mkdir(parents=True, exist_ok=True)
        (change_directory / "tests.md").write_text(make_plan(*selection_lines))

    def start_change_script(
        self, extra_environment: dict[str, str] | None = None, change_name: str = CHANGE_NAME
    ) -> subprocess.Popen[str]:
        return self.start_script(extra_environment, ["--change", change_name])

    def finish_change_run(
        self, *selection_lines: str, extra_environment: dict[str, str] | None = None
    ) -> tuple[int, str, str]:
        self.write_plan(*selection_lines)
        return self.finish_script(self.start_change_script(extra_environment))

    def stop_script(self, script: subprocess.Popen[str]) -> None:
        if script.poll() is None:
            os.killpg(script.pid, signal.SIGKILL)
        script.communicate()

    def hold_lock(self, lock_name: str, lock_operation: int) -> TextIO:
        lock_file = open(self.lock_directory / lock_name, "a")
        self.addCleanup(lock_file.close)
        fcntl.flock(lock_file, lock_operation)

        return lock_file

    def test_standalone_agent_e2e_does_not_wait_for_the_runner(self) -> None:
        self.hold_lock(TEST_RUN_LOCK_NAME, fcntl.LOCK_EX)
        task = Path("mise-tasks/agent/e2e")
        (self.checkout / task).parent.mkdir(parents=True)
        shutil.copy2(REPOSITORY_ROOT / task, self.checkout / task)
        (self.checkout / "mise.toml").write_text("[settings]\n")
        go = self.stubs_directory / "go"
        go.write_text('#!/bin/sh\necho "$PWD $*" > "$STUB_CALLS"\n')
        result = subprocess.run(
            [shutil.which("mise") or "mise", "run", "agent:e2e"],
            cwd=self.checkout,
            env={**self.environment, "MISE_TRUSTED_CONFIG_PATHS": str(self.checkout)},
            capture_output=True,
            text=True,
            timeout=10,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            self.calls_path.read_text().strip(),
            str(self.checkout / "backend") + " test -count=1 -timeout 30m ./internal/agent/e2e/...",
        )

    def read_calls(self) -> list[tuple[float, str]]:
        recorded_calls = []
        for line in self.calls_path.read_text().splitlines():
            called_at, call = line.split(" ", 1)
            call = re.sub(r"databasus-test-run:[a-f0-9]{32}", "databasus-test-run:local", call)
            call = re.sub(r"--iidfile [^ ]+ ", "", call)
            call = (
                call.replace(" ./", " databasus-backend/")
                if call.startswith("go selection")
                else call
            )
            recorded_calls.append((float(called_at), call))

        return recorded_calls

    def find_call(self, prefix: str) -> tuple[float, str] | None:
        return next(
            (
                recorded_call
                for recorded_call in self.read_calls()
                if recorded_call[1].startswith(prefix)
            ),
            None,
        )

    def wait_for_call(self, prefix: str) -> tuple[float, str]:
        deadline = time.monotonic() + WAIT_TIMEOUT_SECONDS
        while time.monotonic() < deadline:
            recorded_call = self.find_call(prefix)
            if recorded_call is not None:
                return recorded_call
            time.sleep(0.05)

        self.fail(f"no call starting with {prefix!r}; calls: {self.read_calls()}")

    def wait_for_output_line(self, script: subprocess.Popen[str], text: str) -> None:
        deadline = time.monotonic() + WAIT_TIMEOUT_SECONDS
        while time.monotonic() < deadline:
            assert script.stdout is not None
            line = script.stdout.readline()
            if text in line:
                return
            if not line and script.poll() is not None:
                break

        self.fail(f"the script did not print {text!r}")

    def finish_script(self, script: subprocess.Popen[str]) -> tuple[int, str, str]:
        stdout, stderr = script.communicate(timeout=WAIT_TIMEOUT_SECONDS)

        return script.returncode, stdout, stderr

    def test_desktop_replays_both_package_commands(self) -> None:
        app = create_desktop_app(self.checkout)
        link = self.workspace / "supplied"
        link.symlink_to(app)
        self.environment.update(
            DATABASUS_DESKTOP_APP=str(link), GITHUB_JOB="job", RUNNER_TEMP=str(self.workspace)
        )
        self.write_plan("suite desktop")

        prepare = ["--prepare-job", "desktop"]

        status, _, error = self.finish_script(self.start_script(arguments=prepare))

        self.assertEqual(status, 0, error)

        group = ["--group", "desktop"]
        ci = {"CI": "true", "GITHUB_ACTIONS": "true"}
        for args, env in ((["--change", CHANGE_NAME], {}), (group, {}), (group, ci)):
            self.calls_path.write_text("")

            status, _, error = self.finish_script(self.start_script(env, args))

            self.assertEqual(status, 0, error)

            calls = [call for _, call in self.read_calls() if call.startswith("desktop ")]
            self.assertEqual(
                [call.rsplit(" ", 1)[0] for call in calls],
                [f"desktop test {app}", f"desktop test:offline {app}"],
            )
            self.assertIsNone(self.find_call("pnpm --dir desktop install"))
            self.assertIsNone(self.find_call("docker"))

        exclude_suites(self.checkout / "backend")

        status, _, error = self.finish_script(self.start_script(ci, prepare))

        self.assertNotEqual(status, 0)
        self.assertIn("required CI group excluded: desktop", error)

    def test_desktop_rejects_an_invalid_build_without_fallback(self) -> None:
        self.environment["CI"] = "true"

        for field in ("missing", "invalid", "target", "revision", "file", "entry"):
            app = create_desktop_app(self.checkout / field)
            record = app / "build.json"
            identity = json.loads(record.read_text())

            if field == "file":
                (app / "electron").unlink()

            if field == "entry":
                identity["version"] = "0.0.2"
                (app / "resources/app/package.json").write_text(
                    '{"version":"0.0.2","main":"missing.cjs"}'
                )

            build = {**identity, field: "other"} if field in identity else identity
            record.write_text("{" if field == "invalid" else json.dumps(build))
            env = {} if field == "missing" else {"DATABASUS_DESKTOP_APP": str(app)}

            status, _, error = self.finish_change_run("suite desktop", extra_environment=env)

            self.assertNotEqual(status, 0)
            self.assertIn("Desktop preparation failed", error)
            self.assertIn("not started: desktop desktop-offline", error)
            self.assertIsNone(self.find_call("pnpm --dir desktop"))
            self.assertIsNone(self.find_call("pnpm --dir frontend build"))

    def test_desktop_failures_keep_independent_results(self) -> None:
        status, output, error = self.finish_change_run(
            "suite desktop", "suite browser-ui", extra_environment={"STUB_BUILD_STATUS": "1"}
        )

        self.assertNotEqual(status, 0)
        self.assertIn("browser-ui passed", output)
        self.assertIn("not started: desktop desktop-offline", error)

        for failure in ("pnpm --dir desktop test", ""):
            status, output, error = self.finish_change_run(
                "suite desktop",
                extra_environment={"STUB_FAIL_COMMAND": failure, "BREAK_CLEANUP": "1"},
            )

            self.assertNotEqual(status, 0)

            if failure:
                self.assertIn("failed: desktop with exit code", error)
            else:
                self.assertIn("desktop passed", output)

            self.assertIn("desktop-offline passed", output)
            self.assertIn("Desktop cleanup failed", error)
            log = Path(output.splitlines()[0].removeprefix("log: "))
            self.assertIn("Desktop cleanup failed", log.read_text())

    def test_desktop_steps_require_distinct_completed_cases(self) -> None:
        desktop = self.checkout / "desktop"
        (desktop / "tests").mkdir(parents=True)
        for file in ("package.json", "pnpm-lock.yaml", "pnpm-workspace.yaml", "tests/reporter.js"):
            shutil.copy2(REPOSITORY_ROOT / "desktop" / file, desktop / file)

        self.environment["DATABASUS_DESKTOP_APP"] = str(create_desktop_app(self.checkout))
        self.environment["PYTHONIOENCODING"] = "ascii"

        general = 'test("general", () => console.log("ran-general"));'
        restore = 'test("offline restore example", () => console.log("ran-restore"));'
        skipped = (
            'test("offline unrelated", () => {}); test.skip("offline restore example", () => {});'
        )
        for source, empty in (
            (general, "desktop-offline"),
            (general + skipped, "desktop-offline"),
            (restore, "desktop"),
            (general + restore, ""),
        ):
            (desktop / "tests/window.test.js").write_text('import test from "node:test";' + source)

            status, output, error = self.finish_change_run("suite desktop")

            self.assertNotIn("UnicodeEncodeError", error)
            self.assertFalse((desktop / "node_modules").exists())
            self.assertEqual(status == 0, not empty, output + error)

            for step, marker in (("desktop", "ran-general"), ("desktop-offline", "ran-restore")):
                self.assertEqual(output.count(marker), int(step != empty), output)

                if step == empty:
                    self.assertIn(f"[{step}] No applicable Desktop test ran", output)
                    self.assertNotIn(f"{step} passed", output)
                else:
                    self.assertIn(f"[{step}] {marker}", output)
                    self.assertIn(f"{step} passed", output)

    def test_a_full_run_waits_for_another_run_and_says_so(self) -> None:
        self.assert_waits_for_another_run(self.start_script)

    def test_a_plan_run_waits_for_another_run_and_says_so(self) -> None:
        self.write_plan("backend ./internal/lib/ordinary")
        self.assert_waits_for_another_run(self.start_change_script)
        self.assertIsNone(self.find_call("pnpm --dir desktop"))

    def assert_waits_for_another_run(self, start_run: Callable[[], subprocess.Popen[str]]) -> None:
        other_run_lock = self.hold_lock(TEST_RUN_LOCK_NAME, fcntl.LOCK_EX)
        script = start_run()

        self.wait_for_output_line(script, "waiting for another test run to finish")
        released_at = time.time()
        other_run_lock.close()
        exit_status, _, stderr = self.finish_script(script)

        self.assertEqual(exit_status, 0, stderr)
        test_call = self.find_call("go test")
        assert test_call is not None
        self.assertGreater(test_call[0], released_at)

    def get_go_selections(self) -> list[list[str]]:
        return [
            call[len("go selection ") :].split()
            for _, call in self.read_calls()
            if call.startswith("go selection ")
        ]

    def get_selected_packages(self) -> list[str]:
        return [
            argument
            for selection in self.get_go_selections()
            for argument in selection
            if argument.startswith("databasus-backend/")
        ]

    def get_selection_of(self, package: str) -> list[str]:
        return next(selection for selection in self.get_go_selections() if package in selection)

    def test_the_run_starts_the_shared_test_postgresql_server_without_recreating_it(self) -> None:
        exit_status, _, stderr = self.finish_script(self.start_script())
        self.assertEqual(exit_status, 0, stderr)

        compose_calls = [call for _, call in self.read_calls() if call.startswith("docker compose")]
        self.assertEqual(
            compose_calls,
            ["docker compose up -d --no-recreate --wait --wait-timeout 60 backend-db-test"],
        )

    def count_calls(self, prefix: str) -> int:
        return sum(1 for _, call in self.read_calls() if call.startswith(prefix))

    def get_required_call(self, prefix: str) -> tuple[float, str]:
        recorded_call = self.find_call(prefix)
        assert recorded_call is not None, f"no call starting with {prefix!r}: {self.read_calls()}"

        return recorded_call

    def test_browser_probes_do_not_wait_for_scripts_or_image(self) -> None:
        barrier = self.workspace / "release"
        script = self.start_script({"STUB_BARRIER": str(barrier)})
        try:
            self.wait_for_call("uv sync")
            self.wait_for_call(IMAGE_BUILD_CALL)
            self.wait_for_call(INTERRUPTION_CHECKS_CALL)
            self.assertIsNone(self.find_call(BROWSER_SUITE_CALL))
        finally:
            barrier.touch()
        status, _, error = self.finish_script(script)
        self.assertEqual(status, 0, error)

    def test_the_full_run_starts_independent_suites_while_the_packages_run(self) -> None:
        exit_status, _, stderr = self.finish_script(
            self.start_script({"STUB_GO_TEST_SECONDS": "2"})
        )

        self.assertEqual(exit_status, 0, stderr)
        first_package_finished_at = self.get_required_call("go finished")[0]
        for command in TIME_ZERO_CALLS:
            self.assertLess(self.get_required_call(command)[0], first_package_finished_at, command)

    def test_the_image_suites_do_not_wait_for_the_crashed_run_probes(self) -> None:
        exit_status, _, stderr = self.finish_script(
            self.start_script({"STUB_CRASHED_RUN_PROBES_SECONDS": "2"})
        )

        self.assertEqual(exit_status, 0, stderr)
        crashed_run_probes_finished_at = self.get_required_call(
            f"mise finished {CRASHED_RUN_PROBES_CALL[5:]}"
        )[0]
        self.assertLess(
            self.get_required_call(UPGRADE_TEST_CALL)[0], crashed_run_probes_finished_at
        )

    def test_no_other_browser_run_starts_until_the_interruption_checks_end(self) -> None:
        exit_status, _, stderr = self.finish_script(
            self.start_script({"STUB_CRASHED_RUN_PROBES_SECONDS": "1"})
        )

        self.assertEqual(exit_status, 0, stderr)
        crashed_run_probes_finished_at = self.get_required_call(
            f"mise finished {CRASHED_RUN_PROBES_CALL[5:]}"
        )[0]
        interruption_checks_started_at = self.get_required_call(INTERRUPTION_CHECKS_CALL)[0]
        interruption_checks_finished_at = self.get_required_call(
            f"uv finished {INTERRUPTION_CHECKS_CALL[3:]}"
        )[0]
        self.assertLess(crashed_run_probes_finished_at, interruption_checks_started_at)
        for command in BROWSER_RUN_CALLS:
            self.assertLess(interruption_checks_finished_at, self.get_required_call(command)[0])

    def test_the_interruption_checks_run_after_failed_crashed_run_probes(self) -> None:
        exit_status, _, stderr = self.finish_script(
            self.start_script({"STUB_FAIL_COMMAND": CRASHED_RUN_PROBES_CALL})
        )

        self.assertNotEqual(exit_status, 0)
        self.assertIn("failed: lifecycle-crashed-runs", stderr)
        self.assertIsNotNone(self.find_call(f"uv finished {INTERRUPTION_CHECKS_CALL[3:]}"))

    def test_a_failed_extra_suite_stops_no_other_suite(self) -> None:
        for failed_command in SUITE_CALLS:
            if failed_command == IMAGE_BUILD_CALL:
                continue
            with self.subTest(command=failed_command):
                self.calls_path.write_text("")

                exit_status, _, stderr = self.finish_script(
                    self.start_script({"STUB_FAIL_COMMAND": failed_command})
                )

                self.assertNotEqual(exit_status, 0)
                self.assertIn("failed: ", stderr)
                for command in SUITE_CALLS:
                    self.assertEqual(self.count_calls(command), 1, command)

    def test_a_package_failure_lets_the_upgrade_test_run_to_its_end(self) -> None:
        exit_status, _, stderr = self.finish_script(
            self.start_script({"STUB_GO_TEST_EXIT_STATUS": "1"})
        )

        self.assertNotEqual(exit_status, 0)
        self.assertIn("backend-other", stderr)
        self.assertIsNotNone(self.find_call(IMAGE_BUILD_CALL))
        self.assertIsNotNone(self.find_call(f"mise finished {UPGRADE_TEST_CALL[5:]}"))

    def test_a_frontend_failure_still_builds_the_image_and_runs_the_upgrade_test(self) -> None:
        exit_status, _, stderr = self.finish_script(
            self.start_script({"STUB_PNPM_EXIT_STATUS": "1"})
        )

        self.assertNotEqual(exit_status, 0)
        self.assertIn("frontend", stderr)
        self.assertIsNotNone(self.find_call(IMAGE_BUILD_CALL))
        self.assertIsNotNone(self.find_call(f"mise finished {UPGRADE_TEST_CALL[5:]}"))

    def test_a_failed_build_leaves_only_the_image_suites_not_started(self) -> None:
        exit_status, _, stderr = self.finish_script(
            self.start_script({"STUB_DOCKER_BUILD_EXIT_STATUS": "1"})
        )

        self.assertNotEqual(exit_status, 0)
        self.assertIn("failed: image-build", stderr)
        self.assertIn("not started: upgrade e2e-browser", stderr)
        self.assertIsNone(self.find_call(UPGRADE_TEST_CALL))
        self.assertIsNone(self.find_call(BROWSER_SUITE_CALL))
        for command in (*LIFECYCLE_SHARD_CALLS, CRASHED_RUN_PROBES_CALL, INTERRUPTION_CHECKS_CALL):
            self.assertIsNotNone(self.find_call(command), command)

    def test_the_full_run_tests_and_removes_the_image_it_built(self) -> None:
        for extra_environment in ({}, {"STUB_UPGRADE_TEST_EXIT_STATUS": "1"}):
            with self.subTest(environment=extra_environment):
                self.calls_path.write_text("")

                self.finish_script(self.start_script(extra_environment))

                build_call = self.get_required_call(IMAGE_BUILD_CALL)
                self.assertEqual(build_call[1], f"{IMAGE_BUILD_CALL} {self.checkout}")
                for command in (UPGRADE_TEST_CALL, BROWSER_SUITE_CALL):
                    self.assertIsNotNone(
                        self.find_call(f"image {TEST_RUN_IMAGE} for {command[5:]}"), command
                    )
                removal_call = self.get_required_call(f"docker image rm {TEST_RUN_IMAGE}")
                self.assertLess(
                    self.get_required_call(f"mise finished {UPGRADE_TEST_CALL[5:]}")[0],
                    removal_call[0],
                )

    def test_a_named_image_is_tested_without_a_build_and_kept(self) -> None:
        exit_status, stdout, stderr = self.finish_script(
            self.start_script({"DATABASUS_IMAGE": "named:image"})
        )

        self.assertEqual(exit_status, 0, stderr)
        self.assertIsNone(self.find_call("docker build"))
        self.assertIsNone(self.find_call("docker image rm"))
        for command in (UPGRADE_TEST_CALL, BROWSER_SUITE_CALL):
            self.assertIsNotNone(self.find_call(f"image named:image for {command[5:]}"), command)
        self.assertRegex(stdout, r"(?m)^  image-build +skipped *$")
        for suite_name in ("backend-slow", "upgrade", "e2e-browser", "lifecycle-crashed-runs"):
            self.assertRegex(stdout, rf"(?m)^  {suite_name} +passed +\d+s$", suite_name)
        self.assertRegex(stdout, r"(?m)^total: \d+s$")

    def test_the_summary_lists_each_suite_with_its_duration_and_the_total(self) -> None:
        exit_status, stdout, stderr = self.finish_script(
            self.start_script({"STUB_DOCKER_BUILD_SECONDS": "1"})
        )

        self.assertEqual(exit_status, 0, stderr)
        for command in SUITE_CALLS:
            self.assertEqual(self.count_calls(command), 1, command)
        self.assertIsNone(self.find_call("mise run test-filesystem"))
        self.assertIsNone(self.find_call("mise run agent:e2e-podman"))

        self.assertEqual(self.count_calls("pnpm --dir frontend install"), 1)
        self.assertEqual(
            self.count_calls("pnpm --dir desktop install --frozen-lockfile --ignore-scripts"), 1
        )
        self.assertEqual(self.count_calls("desktop test "), 1)
        self.assertEqual(self.count_calls("desktop test:offline "), 1)
        self.assertEqual(self.count_calls("python3 scripts/desktop_tools.py "), 1)

        self.assertIsNotNone(self.find_call("pnpm --dir frontend test"))
        self.assertIn("[backend-slow] output of go test", stdout)
        self.assertIn("[backend-other] output of go test", stdout)
        self.assertIn("[frontend] output of pnpm", stdout)

        for suite_name in (
            "backend-slow",
            "backend-other",
            "frontend",
            "desktop",
            "desktop-offline",
            "scripts",
            "review-hooks",
            "e2e-unit",
            "browser-ui",
            *(
                f"lifecycle-{shard}-of-{LIFECYCLE_SHARD_COUNT}"
                for shard in range(1, LIFECYCLE_SHARD_COUNT + 1)
            ),
            "upgrade",
            "e2e-browser",
            "lifecycle-crashed-runs",
            "lifecycle-interruption-checks",
        ):
            self.assertRegex(stdout, rf"(?m)^  {suite_name} +passed +\d+s$", suite_name)
        self.assertRegex(stdout, r"(?m)^  image-build +passed +[1-9]\d*s$")
        self.assertRegex(stdout, r"(?m)^total: \d+s$")

    def test_the_full_run_fails_when_the_browser_suite_fails(self) -> None:
        exit_status, _, _ = self.finish_script(
            self.start_script({"STUB_BROWSER_SUITE_EXIT_STATUS": "1"})
        )

        self.assertNotEqual(exit_status, 0)

    def test_default_selection_covers_new_directories_of_the_module_except_the_upgrade_test(
        self,
    ) -> None:
        script = self.start_script()
        exit_status, _, stderr = self.finish_script(script)
        self.assertEqual(exit_status, 0, stderr)

        self.assertIsNotNone(self.find_call("go list -deps"))
        selected_packages = self.get_selected_packages()
        self.assertIn("databasus-backend/migrations", selected_packages)
        self.assertIn("databasus-backend/tools/archlint", selected_packages)
        self.assertIn("databasus-backend/newdirectory/fresh", selected_packages)
        self.assertIn("databasus-backend/internal/lib/e2e/upgrade", selected_packages)
        self.assertNotIn("databasus-backend/e2e/upgrade", selected_packages)
        self.assertNotIn("databasus-backend/e2e/upgrade/upgradecheck", selected_packages)

    def test_full_selection_preserves_package_order_limits_and_coverage(self) -> None:
        status, _, error = self.finish_script(self.start_script())
        self.assertEqual(status, 0, error)
        packages = self.get_selected_packages()
        self.assertEqual(len(packages), len(set(packages)))
        self.assertNotIn("databasus-backend/internal/lib/removed", packages)
        self.assertIn("databasus-backend/internal/agent/e2e", packages)
        self.assertIn("databasus-backend/internal/modules/backups/e2e/mysql", packages)
        self.assertIn("databasus-backend/internal/modules/instancebackups/e2e", packages)
        self.assertNotIn("databasus-backend/e2e/upgrade", packages)

        self.assertEqual(len(self.get_go_selections()), 2)
        slow = self.get_selection_of("databasus-backend/internal/lib/slow")
        ordinary = self.get_selection_of("databasus-backend/internal/lib/ordinary")
        self.assertLess(
            slow.index("databasus-backend/internal/lib/slower"),
            slow.index("databasus-backend/internal/lib/slow"),
        )
        self.assertIn("databasus-backend/newdirectory/fresh", ordinary)
        self.assertNotIn("databasus-backend/internal/lib/ordinary", slow)
        for suite in ("patroni", "cnpg"):
            self.assertIn(
                f"databasus-backend/internal/modules/backups/e2e/postgresqlphysical/{suite}", slow
            )
        self.assertLess(get_package_limit(slow), get_package_limit(ordinary))
        self.assertIn("-p=3", slow)
        self.assertIn("-parallel=8", slow)
        self.assertFalse(any(argument.startswith("-parallel") for argument in ordinary))
        for selection, timeout in ((slow, "60m"), (ordinary, "15m")):
            self.assertEqual(selection[selection.index("-timeout") + 1], timeout)
            self.assertNotIn("-failfast", selection)

    def test_upgrade_uses_local_and_ci_limits(self) -> None:
        subprocess.run(
            ["git", "tag", "v1.0.0"], cwd=self.checkout, env=self.environment, check=True
        )
        task = REPOSITORY_ROOT / "mise-tasks/backend/test-upgrade"
        for ci, timeout in (("", "30m"), ("true", "45m")):
            with self.subTest(ci=ci):
                result = subprocess.run(
                    ["bash", str(task)],
                    cwd=self.checkout,
                    env={**self.environment, "CI": ci, "DATABASUS_IMAGE": "candidate"},
                    capture_output=True,
                    text=True,
                )
                self.assertEqual(result.returncode, 0, result.stderr)
                arguments = self.get_go_selections()[-1]
                self.assertEqual(arguments[arguments.index("-timeout") + 1], timeout)
                self.assertIn("databasus-backend/e2e/upgrade/...", arguments)
                self.assertEqual("-race" in arguments, bool(ci))

    def test_the_backend_runs_with_the_race_detector_only_under_ci(self) -> None:
        script = self.start_script()
        exit_status, _, stderr = self.finish_script(script)
        self.assertEqual(exit_status, 0, stderr)

        for selection in self.get_go_selections():
            self.assertNotIn("-race", selection)

        self.calls_path.write_text("")
        script = self.start_script(
            {
                "CI": "true",
                "DATABASUS_IMAGE": "candidate",
                "DATABASUS_DESKTOP_APP": str(create_desktop_app(self.checkout)),
            }
        )
        exit_status, _, stderr = self.finish_script(script)
        self.assertEqual(exit_status, 0, stderr)

        for selection in self.get_go_selections():
            self.assertIn("-race", selection)

    def test_frontend_dependencies_are_installed_from_the_lockfile_before_the_suites(self) -> None:
        script = self.start_script()
        exit_status, _, stderr = self.finish_script(script)
        self.assertEqual(exit_status, 0, stderr)

        install_call = self.find_call("pnpm --dir frontend install --frozen-lockfile")
        assert install_call is not None
        browser_call = self.find_call("pnpm --dir frontend test:browser --project=ui")
        assert browser_call is not None
        self.assertLess(install_call[0], browser_call[0])
        frontend_call = self.find_call("pnpm --dir frontend test")
        assert frontend_call is not None
        self.assertLess(install_call[0], frontend_call[0])

    def test_full_selection_ignores_removed_and_upgrade_entries(self) -> None:
        with (self.checkout / "backend/test-slow-packages.txt").open("a") as entries:
            entries.write("\ndatabasus-backend/missing\ndatabasus-backend/e2e/upgrade\n")
        status, _, error = self.finish_script(self.start_script())
        self.assertEqual(status, 0, error)
        for package in ("missing", "e2e/upgrade"):
            self.assertNotIn("databasus-backend/" + package, self.get_selected_packages())

    def test_a_failed_install_blocks_only_frontend_consumers(self) -> None:
        script = self.start_script({"STUB_PNPM_INSTALL_EXIT_STATUS": "1"})
        exit_status, _, _ = self.finish_script(script)

        self.assertNotEqual(exit_status, 0)
        self.assertIsNotNone(self.find_call("go test"))
        self.assertIsNotNone(self.find_call("mise run e2e:browser"))
        self.assertIsNone(self.find_call("pnpm --dir frontend test"))
        self.assertIsNone(self.find_call("pnpm --dir desktop"))

    def test_the_suites_run_at_the_same_time(self) -> None:
        script = self.start_script({"STUB_GO_TEST_SECONDS": "1", "STUB_PNPM_SECONDS": "1"})
        exit_status, _, stderr = self.finish_script(script)
        self.assertEqual(exit_status, 0, stderr)

        started_at = [
            called_at
            for called_at, call in self.read_calls()
            if call.startswith("go selection") or call == "pnpm --dir frontend test"
        ]
        finished_at = [
            called_at
            for called_at, call in self.read_calls()
            if call.startswith(("go finished", "pnpm finished"))
        ]
        self.assertEqual(len(started_at), 3)
        self.assertLess(max(started_at), min(finished_at))

    def test_a_backend_failure_lets_the_frontend_finish_and_names_the_suite(self) -> None:
        script = self.start_script({"STUB_GO_SLOW_TEST_EXIT_STATUS": "1", "STUB_PNPM_SECONDS": "1"})

        exit_status, _, stderr = self.finish_script(script)

        self.assertNotEqual(exit_status, 0)
        self.assertIn("backend-slow", stderr)
        self.assertNotIn("backend-other", stderr)
        self.assertIsNotNone(self.find_call("pnpm finished"))

    def test_browser_cleanup_can_outlast_the_ordinary_stop_deadline(self) -> None:
        self.write_plan("suite e2e-browser")
        (self.stubs_directory / "mise").write_text("""#!/bin/bash
if [[ "$1" != supervisor ]]; then
    "$0" supervisor </dev/null >/dev/null 2>&1 &
    wait
    exit
fi
trap 'trap "" TERM; sleep 16; echo "$(date +%s.%N) project removed" >> "$STUB_CALLS"; exit 1' TERM
echo "$(date +%s.%N) project ready" >> "$STUB_CALLS"
while true; do sleep 1; done
""")
        script = self.start_change_script({"DATABASUS_IMAGE": "candidate"})
        self.wait_for_call("project ready")
        script.terminate()
        status, _, _ = self.finish_script(script)
        self.assertEqual(status, 143)
        self.assertIsNotNone(self.find_call("project removed"))

    def test_an_interrupt_stops_every_suite_and_removes_what_the_run_started(self) -> None:
        script = self.start_script(
            {
                "STUB_GO_TEST_SECONDS": "60",
                "STUB_PNPM_SECONDS": "60",
                "STUB_LIFECYCLE_SECONDS": "60",
                "STUB_UPGRADE_TEST_SECONDS": "60",
                "STUB_BROWSER_SUITE_SECONDS": "60",
            }
        )
        run_id = self.wait_for_call("go test")[1].split("run_id=", 1)[1]
        for command in (UPGRADE_TEST_CALL, *BROWSER_RUN_CALLS):
            self.wait_for_call(command)

        directory = Path(self.wait_for_call("desktop test ")[1].split()[-1])
        self.assertTrue(directory.is_dir())

        while len(self.get_go_selections()) < 2:
            time.sleep(0.05)

        script.terminate()
        exit_status, _, _ = self.finish_script(script)

        self.assertEqual(exit_status, 143)
        self.assertFalse(directory.exists())
        self.assertIsNone(self.find_call("pnpm --dir desktop test:offline"))

        for finished_call in (
            "go finished",
            "pnpm finished",
            *(
                f"mise finished {command[5:]}"
                for command in (UPGRADE_TEST_CALL, *BROWSER_RUN_CALLS)
            ),
        ):
            self.assertIsNone(self.find_call(finished_call), finished_call)
        remaining_stubs = subprocess.run(
            ["pgrep", "-f", str(self.stubs_directory)], capture_output=True, text=True
        ).stdout
        self.assertEqual(remaining_stubs, "")
        docker_calls = [call for _, call in self.read_calls() if call.startswith("docker")]
        self.assertIn(f"docker ps -aq --filter {RUN_LABEL_FILTER}{run_id}", docker_calls)
        self.assertIn("docker rm -f container-of-run", docker_calls)
        self.assertIn("docker network rm network-of-run", docker_calls)
        self.assertIn("docker volume rm -f volume-of-run", docker_calls)
        self.assertIn(f"docker image rm {TEST_RUN_IMAGE}", docker_calls)
        self.assertIsNone(self.find_call("docker compose down"))

    def test_only_backend_stops_when_go_list_fails_after_partial_output(self) -> None:
        script = self.start_script({"STUB_GO_LIST_EXIT_STATUS": "7"})
        exit_status, _, _ = self.finish_script(script)
        self.assertNotEqual(exit_status, 0)
        self.assertIsNone(self.find_call("go test"))
        self.assertIsNotNone(self.find_call(UPGRADE_TEST_CALL))

    def test_the_run_fails_when_the_upgrade_test_fails(self) -> None:
        script = self.start_script({"STUB_UPGRADE_TEST_EXIT_STATUS": "1"})

        exit_status, _, _ = self.finish_script(script)

        self.assertNotEqual(exit_status, 0)
        self.assertIsNotNone(self.find_call("go test"))
        self.assertIsNotNone(self.find_call(UPGRADE_TEST_CALL))

    def test_an_interrupt_during_the_upgrade_test_removes_its_containers_networks_and_volumes(
        self,
    ) -> None:
        script = self.start_script({"STUB_UPGRADE_TEST_SECONDS": "60"})
        test_call = self.wait_for_call("go test")
        run_id = test_call[1].split("run_id=", 1)[1]
        self.wait_for_call(UPGRADE_TEST_CALL)

        os.killpg(script.pid, signal.SIGINT)
        exit_status, _, _ = self.finish_script(script)

        self.assertNotEqual(exit_status, 0)
        docker_calls = [
            recorded_call[1]
            for recorded_call in self.read_calls()
            if recorded_call[1].startswith("docker")
        ]
        self.assertIn(f"docker ps -aq --filter {RUN_LABEL_FILTER}{run_id}", docker_calls)
        self.assertIn(f"docker network ls -q --filter {RUN_LABEL_FILTER}{run_id}", docker_calls)
        self.assertIn(f"docker volume ls -q --filter {RUN_LABEL_FILTER}{run_id}", docker_calls)
        self.assertIn("docker rm -f container-of-run", docker_calls)
        self.assertIn("docker network rm network-of-run", docker_calls)
        self.assertIn("docker volume rm -f volume-of-run", docker_calls)
        self.assertIn(f"docker image rm {TEST_RUN_IMAGE}", docker_calls)
        self.assertIsNone(self.find_call("docker compose down"))

    def test_an_interrupt_removes_only_the_containers_networks_and_volumes_of_its_run(self) -> None:
        script = self.start_script({"STUB_GO_TEST_SECONDS": "60"})
        test_call = self.wait_for_call("go test")
        run_id = test_call[1].split("run_id=", 1)[1]
        self.assertTrue(run_id)

        os.killpg(script.pid, signal.SIGINT)
        exit_status, _, _ = self.finish_script(script)

        self.assertNotEqual(exit_status, 0)
        docker_calls = [
            recorded_call[1]
            for recorded_call in self.read_calls()
            if recorded_call[1].startswith("docker")
        ]
        listing_calls = [
            docker_call
            for docker_call in docker_calls
            if " ps " in docker_call or " ls " in docker_call
        ]

        self.assertIn(f"docker ps -aq --filter {RUN_LABEL_FILTER}{run_id}", listing_calls)
        self.assertIn(f"docker network ls -q --filter {RUN_LABEL_FILTER}{run_id}", listing_calls)
        self.assertIn(f"docker volume ls -q --filter {RUN_LABEL_FILTER}{run_id}", listing_calls)
        for listing_call in listing_calls:
            self.assertTrue(
                any(
                    f"{label_filter}{run_id}" in listing_call
                    for label_filter in (RUN_LABEL_FILTER, ROOT_RUN_LABEL_FILTER)
                ),
                listing_call,
            )
        self.assertIn("docker rm -f container-of-run", docker_calls)
        self.assertIn("docker network rm network-of-run", docker_calls)
        self.assertIn("docker volume rm -f volume-of-run", docker_calls)

    def test_an_interrupt_delivered_to_a_worker_stops_the_run(self) -> None:
        self.write_plan("backend ./internal/lib/ordinary")
        script = self.start_change_script({"STUB_GO_TEST_SECONDS": "60"})
        self.wait_for_call("go selection")

        threads = Path(f"/proc/{script.pid}/task")
        worker = min(int(path.name) for path in threads.iterdir() if int(path.name) != script.pid)
        self.assertEqual(ctypes.CDLL(None).tgkill(script.pid, worker, signal.SIGINT), 0)

        exit_status, _, stderr = self.finish_script(script)
        self.assertEqual(exit_status, 130, stderr)
        self.assertIsNone(self.find_call("go finished"))
        self.assertIsNotNone(self.find_call("docker rm -f container-of-run"))

    def test_an_interrupt_removes_descendant_resources_with_the_root_run_label(self) -> None:
        script = self.start_script(
            {"STUB_GO_TEST_SECONDS": "60", "STUB_DOCKER_CHILD_RESOURCES": "1"}
        )
        test_call = self.wait_for_call("go test")
        run_id = test_call[1].split("run_id=", 1)[1]

        os.killpg(script.pid, signal.SIGINT)
        exit_status, _, _ = self.finish_script(script)

        self.assertNotEqual(exit_status, 0)
        docker_calls = [call for _, call in self.read_calls() if call.startswith("docker")]
        self.assertIsNotNone(self.find_call(f"root-run {run_id}"))
        for listing in ("ps -aq", "network ls -q", "volume ls -q"):
            self.assertIn(
                f"docker {listing} --filter {ROOT_RUN_LABEL_FILTER}{run_id}", docker_calls
            )
        self.assertIn("docker rm -f child-container-of-run container-of-run", docker_calls)
        self.assertIn("docker network rm child-network-of-run network-of-run", docker_calls)
        self.assertIn("docker volume rm -f child-volume-of-run volume-of-run", docker_calls)

    def test_preparation_does_not_reset_sources_beside_an_active_package_run(self) -> None:
        package_run = subprocess.Popen(
            ["go", "test", "./fixture"],
            env={**self.environment, "STUB_GO_TEST_SECONDS": "60"},
            start_new_session=True,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
        )
        self.addCleanup(self.stop_script, package_run)

        self.wait_for_call("go test")
        script = self.start_script()
        exit_status, _, stderr = self.finish_script(script)
        self.assertEqual(exit_status, 0, stderr)

        self.assertIsNone(package_run.poll())
        self.assertIsNone(self.find_call("go run"))
        self.assertFalse(any("cleanup_test_db" in call for _, call in self.read_calls()))

    def test_all_ci_preparations_use_only_the_internal_test_database_wait(self) -> None:
        workflow = (REPOSITORY_ROOT / ".github/workflows/ci-release.yml").read_text()
        workflow = "\n".join(get_jobs(workflow).values())
        self.assertNotIn("cleanup_test_db", workflow)
        self.assertNotIn("Reset the shared", workflow)
        self.assertEqual(workflow.count("docker exec backend-db-test pg_isready"), 2)
        self.assertNotRegex(workflow, r"nc -z[^\n]*5004")

    def test_ci_starts_only_the_test_postgresql_server(self) -> None:
        workflow = (REPOSITORY_ROOT / ".github/workflows/ci-release.yml").read_text()
        workflow = "\n".join(get_jobs(workflow).values())
        compose_starts = re.findall(
            r"docker compose (?:-f docker-compose\.yml )?up -d[^\n]*", workflow
        )
        self.assertEqual(len(compose_starts), 2)
        for compose_start in compose_starts:
            self.assertRegex(compose_start, r"up -d backend-db-test$")
        self.assertNotIn("docker exec backend-db pg_isready", workflow)

    def test_a_plan_run_runs_every_selector_when_one_fails(self) -> None:
        exit_status, _, stderr = self.finish_change_run(
            "backend ./internal/lib/ordinary",
            "frontend src/features/edit-notifier",
            extra_environment={"STUB_PNPM_EXIT_STATUS": "1"},
        )

        self.assertNotEqual(exit_status, 0)
        self.assertIn("failed: frontend", stderr)
        self.assertIsNotNone(self.find_call("go finished"))

    def test_a_plan_that_selects_nothing_runs_nothing_and_takes_no_lock(self) -> None:
        self.hold_lock(TEST_RUN_LOCK_NAME, fcntl.LOCK_EX)

        exit_status, stdout, stderr = self.finish_change_run("none")

        self.assertEqual(exit_status, 0, stderr)
        self.assertIn(f"the test plan of {CHANGE_NAME} selects no tests", stdout)
        self.assertNotIn("waiting for another test run", stdout)
        self.assertEqual(self.read_calls(), [])

    def test_a_change_without_a_plan_runs_nothing(self) -> None:
        for change_name in ("unknown-change", "./internal/lib/..."):
            with self.subTest(change_name=change_name):
                script = self.start_change_script(change_name=change_name)
                exit_status, _, stderr = self.finish_script(script)

                self.assertEqual(exit_status, 1)
                self.assertIn("no test ran", stderr)
                self.assertEqual(self.read_calls(), [])
                if change_name == "unknown-change":
                    self.assertIn("has no test plan", stderr)
                    self.assertIn(f"openspec/changes/{change_name}/tests.md", stderr)
                else:
                    self.assertIn(f"no OpenSpec change is named `{change_name}`", stderr)

    def test_planned_packages_get_the_limits_of_their_group(self) -> None:
        exit_status, _, stderr = self.finish_change_run(
            "backend ./internal/lib/slow", "backend ./internal/lib/ordinary"
        )

        self.assertEqual(exit_status, 0, stderr)
        slow_selection = self.get_selection_of("databasus-backend/internal/lib/slow")
        other_selection = self.get_selection_of("databasus-backend/internal/lib/ordinary")
        self.assertNotIn("databasus-backend/internal/lib/ordinary", slow_selection)
        self.assertIn("-parallel=8", slow_selection)
        self.assertIn("-p=3", slow_selection)
        self.assertEqual(slow_selection[slow_selection.index("-timeout") + 1], "60m")
        self.assertLess(get_package_limit(slow_selection), get_package_limit(other_selection))
        self.assertEqual(other_selection[other_selection.index("-timeout") + 1], "15m")
        self.assertIn("-json", other_selection)

    def test_a_filtered_selector_runs_in_a_process_of_its_own(self) -> None:
        exit_status, stdout, stderr = self.finish_change_run(
            "backend ./internal/lib/ordinary",
            "backend ./internal/lib/slow -run '^TestSource$/^postgres:17$'",
        )

        self.assertEqual(exit_status, 0, stderr)
        self.assertEqual(len(self.get_go_selections()), 2)
        filtered_selection = self.get_selection_of("databasus-backend/internal/lib/slow")
        self.assertEqual(
            filtered_selection[filtered_selection.index("-run") + 1], "^TestSource$/^postgres:17$"
        )
        self.assertIn("-parallel=8", filtered_selection)
        self.assertNotIn("databasus-backend/internal/lib/ordinary", filtered_selection)
        self.assertNotIn("-run", self.get_selection_of("databasus-backend/internal/lib/ordinary"))
        self.assertRegex(stdout, r"(?m)^  backend-selector-2 +passed +\d+s$")

    def test_a_pattern_that_matches_no_package_fails_without_running(self) -> None:
        exit_status, _, stderr = self.finish_change_run(
            "backend ./internal/lib/missing/...", "backend ./internal/lib/ordinary"
        )

        self.assertNotEqual(exit_status, 0)
        self.assertIn("selector backend ./internal/lib/missing/... matched no package", stderr)
        self.assertEqual(self.get_selected_packages(), ["databasus-backend/internal/lib/ordinary"])

    def test_frontend_selectors_pass_only_their_path_and_name_to_the_runner(self) -> None:
        exit_status, _, stderr = self.finish_change_run(
            "frontend src/features/edit-notifier",
            "frontend src/entities/database -t 'shows the error'",
        )

        self.assertEqual(exit_status, 0, stderr)
        frontend_calls = [
            call for _, call in self.read_calls() if call.startswith("pnpm --dir frontend test ")
        ]
        self.assertEqual(len(frontend_calls), 2)
        unnamed_call = next(call for call in frontend_calls if " -t " not in call)
        named_call = next(call for call in frontend_calls if " -t " in call)
        self.assertTrue(unnamed_call.endswith(" src/features/edit-notifier/"), unnamed_call)
        self.assertTrue(
            named_call.endswith(" src/entities/database/ -t shows the error"), named_call
        )

    def test_a_frontend_path_without_tests_fails(self) -> None:
        exit_status, _, stderr = self.finish_change_run(
            "frontend src/features/edit-notifier", extra_environment={"STUB_VITEST_EMPTY": "1"}
        )

        self.assertNotEqual(exit_status, 0)
        self.assertIn("selector frontend src/features/edit-notifier ran no test", stderr)

    def test_planned_image_suites_share_one_build(self) -> None:
        exit_status, _, stderr = self.finish_change_run("suite upgrade", "suite e2e-browser")

        self.assertEqual(exit_status, 0, stderr)
        self.assertEqual(self.count_calls("docker build"), 1)
        for command in (UPGRADE_TEST_CALL, BROWSER_SUITE_CALL):
            self.assertIsNotNone(self.find_call(f"image {TEST_RUN_IMAGE} for {command[5:]}"))
        self.assertIsNotNone(self.find_call(f"docker image rm {TEST_RUN_IMAGE}"))
        for command in (CRASHED_RUN_PROBES_CALL, *LIFECYCLE_SHARD_CALLS, INTERRUPTION_CHECKS_CALL):
            self.assertIsNone(self.find_call(command), command)

    def test_planned_lifecycle_probes_keep_the_browser_runs_apart(self) -> None:
        exit_status, stdout, stderr = self.finish_change_run(
            "suite lifecycle",
            "suite e2e-browser",
            extra_environment={"STUB_CRASHED_RUN_PROBES_SECONDS": "1"},
        )

        self.assertEqual(exit_status, 0, stderr)
        crashed_run_probes_finished_at = self.get_required_call(
            f"mise finished {CRASHED_RUN_PROBES_CALL[5:]}"
        )[0]
        for command in BROWSER_RUN_CALLS:
            self.assertLess(crashed_run_probes_finished_at, self.get_required_call(command)[0])
        self.assertRegex(stdout, r"(?m)^  lifecycle-crashed-runs +passed +\d+s$")
        for shard in range(1, LIFECYCLE_SHARD_COUNT + 1):
            self.assertRegex(
                stdout, rf"(?m)^  lifecycle-{shard}-of-{LIFECYCLE_SHARD_COUNT} +passed +\d+s$"
            )

    def test_a_frontend_plan_starts_no_database_and_pulls_no_image(self) -> None:
        exit_status, _, stderr = self.finish_change_run("frontend src/features/edit-notifier")

        self.assertEqual(exit_status, 0, stderr)
        self.assertIsNone(self.find_call("docker compose"))
        self.assertIsNone(self.find_call("mise run backend:pull-testcontainers"))
        self.assertIsNone(self.find_call("go test"))
        self.assertIsNone(self.find_call("pnpm --dir desktop"))

    def test_a_plan_with_scripts_prepares_the_browser_environment_first(self) -> None:
        exit_status, _, stderr = self.finish_change_run("suite scripts")

        self.assertEqual(exit_status, 0, stderr)
        sync_call = self.get_required_call("uv sync --locked --project e2e/browser")
        scripts_call = self.get_required_call("python3 -m unittest discover -s scripts")
        self.assertLess(sync_call[0], scripts_call[0])
        self.assertIsNone(self.find_call("python3 -m unittest discover -s .agent-hooks"))

    def test_an_interrupted_plan_run_removes_only_what_it_started(self) -> None:
        self.write_plan("backend ./internal/lib/ordinary", "suite e2e-browser")
        script = self.start_change_script(
            {"STUB_GO_TEST_SECONDS": "60", "STUB_BROWSER_SUITE_SECONDS": "60"}
        )
        run_id = self.wait_for_call("go test")[1].split("run_id=", 1)[1]
        self.wait_for_call(BROWSER_SUITE_CALL)

        os.killpg(script.pid, signal.SIGINT)
        exit_status, _, _ = self.finish_script(script)

        self.assertNotEqual(exit_status, 0)
        self.assertIsNone(self.find_call("go finished"))
        self.assertIsNone(self.find_call(f"mise finished {BROWSER_SUITE_CALL[5:]}"))
        remaining_stubs = subprocess.run(
            ["pgrep", "-f", str(self.stubs_directory)], capture_output=True, text=True
        ).stdout
        self.assertEqual(remaining_stubs, "")
        docker_calls = [call for _, call in self.read_calls() if call.startswith("docker")]
        listing_calls = [call for call in docker_calls if " ps " in call or " ls " in call]
        self.assertIn(f"docker ps -aq --filter {RUN_LABEL_FILTER}{run_id}", listing_calls)
        for listing_call in listing_calls:
            self.assertTrue(
                any(
                    f"{label_filter}{run_id}" in listing_call
                    for label_filter in (RUN_LABEL_FILTER, ROOT_RUN_LABEL_FILTER)
                ),
                listing_call,
            )
        self.assertIn("docker rm -f container-of-run", docker_calls)
        self.assertIn("docker network rm network-of-run", docker_calls)
        self.assertIn("docker volume rm -f volume-of-run", docker_calls)
        self.assertIn(f"docker image rm {TEST_RUN_IMAGE}", docker_calls)
        self.assertIsNone(self.find_call("docker compose down"))
        self.assertFalse(
            any("backend-db-test" in call and " stop" in call for call in docker_calls)
        )

    def test_a_pattern_that_go_cannot_list_fails_without_running(self) -> None:
        exit_status, _, stderr = self.finish_change_run(
            "backend ./internal/lib/ordinary", extra_environment={"STUB_GO_LIST_EXIT_STATUS": "7"}
        )

        self.assertNotEqual(exit_status, 0)
        self.assertIn("backend dependency discovery failed", stderr)
        self.assertIn("./internal/lib/ordinary", stderr)
        self.assertIsNone(self.find_call("go test"))

    def test_broken_import_allows_both_vitest_filters_to_finish(self) -> None:
        status, output, error = self.finish_change_run(
            "backend ./internal/lib/ordinary",
            "frontend src/features/edit-notifier -t '(?<action>shows) the error'",
            "frontend src/entities/database",
            extra_environment={"STUB_GO_LIST_EXIT_STATUS": "7"},
        )
        self.assertNotEqual(status, 0)
        self.assertIn("backend dependency discovery failed", error)
        for index in (1, 2):
            self.assertIn(f"frontend-selector-{index} passed", output)

    def test_vitest_exit_without_report_names_the_selector(self) -> None:
        for missing in (True, False):
            env = {"STUB_PNPM_EXIT_STATUS": "1"}
            if missing:
                env["STUB_NO_REPORT"] = "1"
            status, _, error = self.finish_change_run(
                "frontend src/features/edit-notifier -t 'shows the error'", extra_environment=env
            )
            self.assertNotEqual(status, 0)
            self.assertEqual(
                "selector frontend src/features/edit-notifier -t shows the error ran no test"
                in error,
                missing,
            )

    def test_a_named_frontend_selector_without_a_matching_test_fails(self) -> None:
        exit_status, _, stderr = self.finish_change_run(
            "frontend src/features/edit-notifier -t 'no such test'",
            extra_environment={"STUB_VITEST_EMPTY": "1"},
        )

        self.assertNotEqual(exit_status, 0)
        self.assertIn(
            "selector frontend src/features/edit-notifier -t no such test ran no test", stderr
        )

    def test_a_frontend_directory_does_not_count_a_sibling_with_its_prefix(self) -> None:
        (self.checkout / "frontend/src/features/edit-notifier-history").mkdir(parents=True)

        exit_status, _, stderr = self.finish_change_run(
            "frontend src/features/edit-notifier",
            extra_environment={
                "STUB_VITEST_FILES": "src/features/edit-notifier-history/History.test.tsx"
            },
        )

        self.assertNotEqual(exit_status, 0)
        self.assertIn("selector frontend src/features/edit-notifier ran no test", stderr)

    def test_a_frontend_path_that_does_not_exist_fails_without_running(self) -> None:
        self.write_plan("frontend src/features/edit-notifier")
        (self.checkout / "frontend/src/features/edit-notifier").rmdir()

        exit_status, _, stderr = self.finish_script(self.start_change_script())

        self.assertNotEqual(exit_status, 0)
        self.assertIn("selector frontend src/features/edit-notifier matched no file", stderr)
        self.assertIsNone(self.find_call("pnpm --dir frontend test"))


class NestedFixtureTest(unittest.TestCase):
    def test_platform_exclusions_precede_real_server_requests(self) -> None:
        backend = REPOSITORY_ROOT / "backend"
        groups = backend / "internal/lib/testplatform/groups.json"
        images = backend / "internal/lib/testcontainers/unavailable_images.json"
        rules = json.loads(groups.read_text())
        for rule in rules:
            if "internal/modules/backups/e2e/postgresqlphysical" in rule.get("targets", []):
                rule["platforms"] = ["windows/amd64"]
        policy = json.loads(images.read_text())
        policy["amd64"] = policy["arm64"]
        with tempfile.TemporaryDirectory() as work:
            folder = Path(work)
            marker = folder / "docker"
            overlay = folder / "overlay.json"
            (folder / groups.name).write_text(json.dumps(rules))
            (folder / images.name).write_text(json.dumps(policy))
            overlay.write_text(
                json.dumps(
                    {"Replace": {str(path): str(folder / path.name) for path in (groups, images)}}
                )
            )
            for pattern, children in (
                ("^(TestCopyDatabase|TestDatabaseSSHTunnel)$/^creates_a_physical", 2),
                (
                    "^TestSource$/^(MySQL_5[.]7|MariaDB_5[.]5)$/^test_connection_succeeds_with_the_backup_grants_on_the_schema$",
                    2,
                ),
                ("^TestSource$/^(MySQL_8[.]0|MariaDB_10[.]1)$/^unknown$", 0),
                (
                    "^TestBackupAndRestore(Mysql|Mariadb)$/^(MySQL_5[.]7|MariaDB_5[.]5)$/^restores_the_rows$",
                    2,
                ),
                (
                    "^TestBackupAndRestore(Mysql|Mariadb)$/^(MySQL_8[.]0|MariaDB_10[.]1)$/^unknown$",
                    0,
                ),
            ):
                packages = (
                    ["./internal/modules/databases"]
                    if "TestCopy" in pattern
                    else [
                        "./internal/modules/backups/e2e/" + engine
                        for engine in ("mysql", "mariadb")
                    ]
                )
                if "TestSource" in pattern:
                    packages = ["./internal/engines/mysql", "./internal/engines/mariadb"]
                result = subprocess.run(
                    [
                        "go",
                        "test",
                        "-count=1",
                        "-v",
                        f"-overlay={overlay}",
                        *packages,
                        "-run",
                        pattern,
                    ],
                    cwd=backend,
                    env={
                        **os.environ,
                        "DOCKER_HOST": "tcp://127.0.0.1:1",
                        "DATABASUS_TEST_DOCKER_MARKER": str(marker),
                    },
                    capture_output=True,
                    text=True,
                    timeout=120,
                )
                self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertEqual(
                    result.stdout.count("platform exclusion:"), children, result.stdout
                )
                self.assertFalse(marker.exists())


if __name__ == "__main__":
    unittest.main()
