import io
import json
import os
import shlex
import shutil
import signal
import subprocess
import sys
import tempfile
import textwrap
import time
import tomllib
import unittest
from collections.abc import Mapping, Sequence
from pathlib import Path
from unittest import mock

import review_gate
from hook_configuration import HookDefinition, HookGroup, get_hook_configuration
from hook_response import HookResponse, get_hook_response
from review_state import Finding
from reviewer_call import MiseCall, ReviewerCall, is_mise_call, is_reviewer_call

HOOK_PATH = Path(__file__).resolve().parent / "review_gate.py"
REPOSITORY_ROOT = HOOK_PATH.parent.parent
CHANGE_NAME = "add-widgets"
PROPOSAL_NAME = "add-gadgets"
STUB_NAMES = ("codex", "claude", "openspec", "golangci-lint", "pnpm", "npm", "mise")

STUB_SOURCE = textwrap.dedent(
    """
    import json
    import os
    from pathlib import Path
    import sys
    import time
    import uuid

    stubs_dir = Path(os.environ["REVIEW_GATE_STUBS"])
    name = Path(sys.argv[0]).name
    arguments = sys.argv[1:]
    prompt = sys.stdin.read() if name == "claude" or (name == "codex" and "exec" in arguments) else ""
    calls_dir = stubs_dir / "calls"
    calls_dir.mkdir(exist_ok=True)
    call_path = calls_dir / f"{name}-{uuid.uuid4().hex}.json"
    call_temporary_path = call_path.with_suffix(".tmp")
    call_temporary_path.write_text(
        json.dumps(
            {
                "name": name,
                "arguments": arguments,
                "cwd": os.getcwd(),
                "prompt": prompt,
                "effort_env": (next((argument.split("=", 1)[1].strip(chr(34)) for argument in arguments
                                     if argument.startswith("model_reasoning_effort=")), None)
                               if name == "codex" else os.environ.get("CLAUDE_CODE_EFFORT_LEVEL")),
                "hook_active": os.environ.get("AGENT_REVIEW_HOOK_ACTIVE"),
                "session_env": os.environ.get("CLAUDECODE"),
                "answer_mode": (oct(Path(arguments[arguments.index("--output-last-message") + 1]).parent.stat().st_mode & 0o777)
                                if "--output-last-message" in arguments else None),
                "started_at": time.time_ns(),
            }
        )
    )

    call_temporary_path.replace(call_path)

    config_path = stubs_dir / f"{name}.json"
    config = json.loads(config_path.read_text()) if config_path.exists() else {}
    if name == "codex" and "app-server" in arguments:
        if config.get("app_server_error"):
            print("WARNING: startup warning", file=sys.stderr)
            print(config["app_server_error"], file=sys.stderr)
            sys.exit(1)
        for line in sys.stdin:
            request = json.loads(line)
            if request.get("method") == "initialize":
                print(json.dumps({"id": request["id"], "result": {}}), flush=True)
            elif request.get("method") == "hooks/list":
                print(json.dumps({"id": request["id"], "result": config.get("hooks_response", {"data": []})}), flush=True)
            elif request.get("method") == "config/read":
                print(json.dumps({"id": request["id"], "result": {"config": {"features": config.get("features", {})}}}), flush=True)
        sys.exit(0)
    if name == "openspec":
        config = config.get(arguments[0], {})
        if arguments[0] == "validate":
            config = config.get("by_change", {}).get(arguments[1], config)

    if "by_role" in config:
        role = next((line[6:] for line in prompt.splitlines() if line.startswith("Role: ")), "")
        config = config["by_role"].get(role, {})

    if config.get("reject_overrides") and any(argument.startswith("mcp_servers=") for argument in arguments):
        sys.stderr.write("managed policy rejects reviewer restrictions")
        sys.exit(2)

    if config.get("nested_snapshot") and name == "codex" and "exec" in arguments:
        import subprocess
        subprocess.run([sys.executable, config["nested_snapshot"], "snapshot", "--client", "codex"],
                       input=json.dumps({"session_id": "session-1", "prompt": "nested reviewer"}),
                       text=True, check=True, capture_output=True)

    if name == "codex" and "exec" not in arguments:
        if config.get("metadata_exit_code"):
            sys.exit(config["metadata_exit_code"])
        time.sleep(config.get("metadata_seconds", 0))
        if "mcp" in arguments:
            sys.stdout.write(json.dumps(config.get("servers", [{"name": "browser"}])))
        elif "plugin" in arguments:
            sys.stdout.write(json.dumps(config.get("plugins", {"installed": [{"pluginId": "external@market"}]})))
        sys.exit(0)

    if reviewers := config.get("wait_for_reviewers"):
        for index, heading in enumerate(reviewers):
            if heading in prompt:
                (stubs_dir / f"{index}.ready").touch()
        deadline = time.monotonic() + 5
        while len(list(stubs_dir.glob("*.ready"))) < len(reviewers):
            if time.monotonic() >= deadline:
                sys.stderr.write("reviewers did not run concurrently")
                sys.exit(1)
            time.sleep(0.01)

    time.sleep(config.get("sleep_seconds", 0))
    if config.get("exit_code"):
        sys.stderr.write(config.get("output", ""))
        sys.exit(config["exit_code"])

    is_full = "Role:" in prompt
    result = config.get("result", {"findings": []} if is_full else {"ok": True, "reason": ""})
    for heading, verdict in config.get("by_heading", {}).items():
        if heading in prompt:
            result = verdict
    if name == "claude":
        sys.stdout.write(json.dumps({"structured_output": result}))
    elif name == "codex":
        answer_path = Path(arguments[arguments.index("--output-last-message") + 1])
        if not config.get("missing_answer"):
            answer_path.write_text(config.get("answer_text", json.dumps(result)))
        sys.stdout.write('{"ok": false, "reason": "misleading progress"}')
    elif name == "openspec" and arguments[0] == "status":
        sys.stdout.write(config.get("output", json.dumps({"isPlanningComplete": True})))
    else:
        sys.stdout.write(config.get("output", ""))
    """
)
FAILING_HOOK_TEST = 'raise AssertionError("Review started the hook tests")\n'

MISE_STUB_SOURCE = textwrap.dedent(
    """
    import json
    import os
    from pathlib import Path
    import sys

    stubs_dir = Path(os.environ["REVIEW_GATE_STUBS"])
    subcommand = sys.argv[3]
    calls_path = stubs_dir / "mise-calls.json"
    calls = json.loads(calls_path.read_text()) if calls_path.exists() else []
    calls.append(
        {
            "subcommand": subcommand,
            "arguments": sys.argv[1:],
            "exec_auto_install": os.environ.get("MISE_EXEC_AUTO_INSTALL"),
            "stdin": sys.stdin.read() if subcommand == "exec" else "",
        }
    )
    calls_path.write_text(json.dumps(calls))

    config_path = stubs_dir / "mise.json"
    config = json.loads(config_path.read_text()) if config_path.exists() else {}
    answer = config.get(subcommand, {})
    sys.stdout.write(answer.get("stdout", "{}" if subcommand == "exec" else ""))
    sys.stderr.write(answer.get("stderr", ""))
    sys.exit(answer.get("exit_code", 0))
    """
)
# The check starts a child that outlives it and writes the child's pid to the path in its argument.
CHECK_WITH_CHILD_SOURCE = textwrap.dedent(
    """
    from pathlib import Path
    import subprocess
    import sys

    child = subprocess.Popen([sys.executable, "-c", "import time; time.sleep(60)"])
    Path(sys.argv[1]).write_text(str(child.pid))
    child.wait()
    """
)
# The same, but the child starts its own session, so it leaves the check's process group and keeps the output pipe open.
CHECK_WITH_ESCAPED_CHILD_SOURCE = CHECK_WITH_CHILD_SOURCE.replace(
    '"import time; time.sleep(60)"])', '"import time; time.sleep(60)"], start_new_session=True)'
)
LAUNCHER_PATH = HOOK_PATH.parent / "run.sh"
LAUNCHER_COMMANDS = ("bash", "mktemp", "tail", "tr", "rm")


DIFF_EXCLUSIONS = (":(exclude,glob)**/*.gen.*", ":(exclude)backend/api/openapi.yaml")


def quick_heading(gate: str) -> str:
    return (HOOK_PATH.parent / f"{gate}-prompt.md").read_text().splitlines()[0]


def make_test_plan(*selection_lines: str, fence: str = "tests") -> str:
    selection = "".join(f"{line}\n" for line in selection_lines)
    return f"# Test plan\n\n## Impact\n\n## Not selected\n\n## Selection\n\n```{fence}\n{selection}```\n"


DEFAULT_TEST_PLAN = make_test_plan("suite review-hooks")


class HookRepository:
    def __init__(
        self,
        test_case: unittest.TestCase,
        missing_tools: Sequence[str] = (),
        is_path_isolated: bool = False,
    ) -> None:
        temporary_dir = tempfile.TemporaryDirectory(prefix="review-gate-test-")
        test_case.addCleanup(temporary_dir.cleanup)
        base = Path(temporary_dir.name)

        self.hook_path = HOOK_PATH
        self.review_client = getattr(test_case, "review_client", "claude")

        self.root = base / "repo"
        self.stubs_dir = base / "stubs"
        bin_dir = base / "bin"
        for directory in (self.root, self.stubs_dir, bin_dir):
            directory.mkdir()

        for name in STUB_NAMES:
            if name in missing_tools:
                continue
            stub = bin_dir / name
            stub.write_text(f"#!{sys.executable}\n{STUB_SOURCE}")
            stub.chmod(0o755)

        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GIT_") and name != "AGENT_REVIEW_HOOK_ACTIVE"
        }
        if missing_tools or is_path_isolated:
            git_path = shutil.which("git")
            assert git_path is not None
            (bin_dir / "git").symlink_to(git_path)
            self.environment["PATH"] = str(bin_dir)
        else:
            self.environment["PATH"] = f"{bin_dir}{os.pathsep}{os.environ['PATH']}"

        self.environment["AGENT_REVIEW_CLIENT"] = self.review_client
        self.environment["CODEX_HOME"] = str(base / "codex-home")
        self.environment["REVIEW_GATE_STUBS"] = str(self.stubs_dir)
        self.environment["PYTHONDONTWRITEBYTECODE"] = "1"

        self.git("init", "--quiet", "-b", "widgets")
        self.git("config", "user.email", "test@example.com")
        self.git("config", "user.name", "test")

        self.write("README.md", "test repository\n")
        self.write(
            "scripts/test_plan.py", (REPOSITORY_ROOT / "scripts" / "test_plan.py").read_text()
        )
        registry = "backend/internal/lib/testplatform/groups.json"
        self.write(registry, (REPOSITORY_ROOT / registry).read_text())
        self.write_change(spec_names=("widgets",), tasks="- [x] 1.1 Build\n- [ ] 1.2 Verify\n")

        self.git("add", ".")
        self.git("commit", "--quiet", "-m", "init")

    def git(self, *arguments: str) -> str:
        output = subprocess.check_output(
            ["git", *arguments], cwd=self.root, env=self.environment, stderr=subprocess.PIPE
        )
        return output.decode().strip()

    def record_budget(self, paths: list[str], name: str = CHANGE_NAME) -> None:
        baseline = self.git("rev-parse", "HEAD")
        owned = "\n".join(f"- {path}\n" for path in paths)
        self.write(
            f"openspec/changes/{name}/proposal.md",
            f"## Impact\nChange baseline: {baseline}\nOwned paths:\n{owned}\n",
        )

    def write(self, relative_path: str, content: str) -> None:
        path = self.root / relative_path
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content)

    def write_change(
        self,
        spec_names: Sequence[str],
        tasks: str,
        name: str = CHANGE_NAME,
        test_plan: str | None = DEFAULT_TEST_PLAN,
    ) -> None:
        change_dir = f"openspec/changes/{name}"
        self.write(f"{change_dir}/proposal.md", "# Proposal\n")
        if "[x]" in tasks and "[ ]" not in tasks:
            self.record_budget(["README.md"], name)
        self.write(f"{change_dir}/design.md", "# Design\n")
        self.write(f"{change_dir}/tasks.md", f"# Tasks\n\n{tasks}")
        if test_plan is not None:
            self.write(f"{change_dir}/tests.md", test_plan)
        for spec_name in spec_names:
            self.write(f"{change_dir}/specs/{spec_name}/spec.md", f"# {spec_name}\n")

    def write_proposal(
        self,
        spec_names: Sequence[str] = ("gadgets",),
        test_plan: str | None = DEFAULT_TEST_PLAN,
    ) -> None:
        self.write_change(spec_names, "- [ ] Build", PROPOSAL_NAME, test_plan)

    def complete_tasks(self, test_plan: str | None = DEFAULT_TEST_PLAN) -> None:
        self.write(f"{CHANGE}/tasks.md", "- [x] Build\n")
        self.record_budget(["README.md"])
        test_plan_path = self.root / CHANGE / "tests.md"
        if test_plan is None:
            test_plan_path.unlink(missing_ok=True)
        else:
            test_plan_path.write_text(test_plan)

    def role_prompt(self, role: str, *, quick: bool = False) -> str:
        marker = quick_heading(role) if quick else f"Role: {role}"
        prompts = (call["prompt"] for call in self.reviewer_calls())
        [prompt] = [text for text in prompts if marker in text.splitlines()]
        return prompt

    def full_roles(self) -> list[str]:
        return [
            line.removeprefix("Role: ")
            for call in self.reviewer_calls()
            for line in call["prompt"].splitlines()
            if line.startswith("Role: ")
        ]

    def set_role_findings(self, **findings: list[Finding]) -> None:
        responses = {role: {"result": {"findings": issues}} for role, issues in findings.items()}
        self.set_stub(self.review_client, {"by_role": responses})

    def set_reviewer_result(self, result: Mapping[str, object]) -> None:
        self.set_stub(self.review_client, {"result": result})

    def set_stub(self, name: str, config: Mapping[str, object]) -> None:
        (self.stubs_dir / f"{name}.json").write_text(json.dumps(config))

    def calls(self, name: str | None = None) -> list[ReviewerCall]:
        calls_dir = self.stubs_dir / "calls"
        if not calls_dir.is_dir():
            return []
        calls: list[ReviewerCall] = []
        for path in calls_dir.iterdir():
            call: object = json.loads(path.read_text())
            if not is_reviewer_call(call):
                raise ValueError("Invalid reviewer call record")
            calls.append(call)
        calls.sort(key=lambda call: call["started_at"])
        return [call for call in calls if name is None or call["name"] == name]

    def check_calls(self) -> list[ReviewerCall]:
        return [
            call
            for call in self.calls()
            if call["name"] in ("golangci-lint", "pnpm", "npm", "mise")
        ]

    def reviewer_calls(self) -> list[ReviewerCall]:
        return [
            call
            for call in self.calls()
            if call["name"] == "claude" or (call["name"] == "codex" and "exec" in call["arguments"])
        ]

    def clear_calls(self) -> None:
        for path in (self.stubs_dir / "calls").glob("*.json"):
            path.unlink()

    def run_hook(self, action: str, payload: dict[str, object]) -> HookResponse:
        process = subprocess.run(
            [sys.executable, str(self.hook_path), action],
            cwd=self.root,
            env=self.environment,
            input=json.dumps({"cwd": str(self.root), **payload}),
            text=True,
            capture_output=True,
            check=True,
        )
        return get_hook_response(json.loads(process.stdout) if process.stdout.strip() else {})

    def run_doctor(self) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [sys.executable, str(HOOK_PATH), "doctor"],
            cwd=self.root,
            env=self.environment,
            stdin=subprocess.DEVNULL,
            text=True,
            capture_output=True,
        )

    def stop_in_process(self, action: str) -> HookResponse:
        payload = {
            "hook_event_name": "Stop",
            "session_id": "session-1",
            "last_assistant_message": "Done.",
            "cwd": str(self.root),
        }
        stdout = io.StringIO()

        with (
            mock.patch.dict(os.environ, self.environment, clear=True),
            mock.patch.object(sys, "argv", ["review_gate.py", action]),
            mock.patch.object(sys, "stdin", io.StringIO(json.dumps(payload))),
            mock.patch.object(sys, "stdout", stdout),
        ):
            review_gate.main()

        return get_hook_response(json.loads(stdout.getvalue()))

    def submit_prompt(self, prompt: str, session_id: str = "session-1", *, turn: str = "") -> None:
        self.run_hook("snapshot", {"session_id": session_id, "prompt": prompt, "turn_id": turn})

    def stop(
        self, action: str, session_id: str = "session-1", message: str = "Done."
    ) -> HookResponse:
        payload = {
            "hook_event_name": "Stop",
            "session_id": session_id,
            "last_assistant_message": message,
        }
        return self.run_hook(action, payload)


def finding(category: str, summary: str, file: str = "src/widgets.py:10") -> Finding:
    return {"category": category, "file": file, "summary": summary}


def is_process_gone(pid: int) -> bool:
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return True
    try:
        return Path(f"/proc/{pid}/stat").read_text().split(")")[-1].split()[0] == "Z"
    except OSError:
        return True


def wait_until_process_gone(pid: int, timeout_seconds: float = 5) -> bool:
    deadline = time.monotonic() + timeout_seconds
    while time.monotonic() < deadline:
        if is_process_gone(pid):
            return True
        time.sleep(0.05)
    return False


class FullReviewAssertions(unittest.TestCase):
    def assert_full_review_roles(self, repository: HookRepository) -> None:
        for call in repository.reviewer_calls():
            self.assertEqual(call["name"], repository.environment["AGENT_REVIEW_CLIENT"])
            prompt = call["prompt"]
            effort = "low" if quick_heading("code-shape") in prompt else "medium"
            self.assertEqual(call["effort_env"], effort)
            self.assertFalse("### Role: tests" in prompt and "### Role: simplification" in prompt)


class SummaryAssertions(unittest.TestCase):
    def assert_accepts_change_and_asks_for_summary(self, response: HookResponse) -> None:
        self.assertEqual(response["decision"], "block")
        self.assertIn("Full implementation review accepted the change.", response["reason"])
        guidance = review_gate.IMPLEMENTATION_REVIEW.summary_instruction
        self.assertTrue(response["reason"].endswith(guidance))
        self.assertIn("Omit review history and lists of fixes", guidance)


class Launcher:
    def __init__(self, test_case: unittest.TestCase) -> None:
        temporary_dir = tempfile.TemporaryDirectory(prefix="review-gate-launcher-test-")
        test_case.addCleanup(temporary_dir.cleanup)
        base = Path(temporary_dir.name)

        self.home = base / "home"
        self.stubs_dir = base / "stubs"
        self.bin_dir = base / "bin"
        for directory in (self.home, self.stubs_dir, self.bin_dir):
            directory.mkdir()

        # PATH holds only what the launcher needs before mise, so a mise installed on this machine stays out of reach.
        for name in LAUNCHER_COMMANDS:
            executable = shutil.which(name)
            assert executable is not None
            (self.bin_dir / name).symlink_to(executable)

        self.environment = {
            "PATH": str(self.bin_dir),
            "HOME": str(self.home),
            "REVIEW_GATE_STUBS": str(self.stubs_dir),
        }
        self.mise_answers: dict[str, dict[str, str | int]] = {}

    def install_mise(self, directory: Path) -> None:
        directory.mkdir(parents=True, exist_ok=True)
        stub = directory / "mise"
        stub.write_text(f"#!{sys.executable}\n{MISE_STUB_SOURCE}")
        stub.chmod(0o755)

    def set_mise_answer(self, subcommand: str, **answer: str | int) -> None:
        self.mise_answers[subcommand] = answer
        (self.stubs_dir / "mise.json").write_text(json.dumps(self.mise_answers))

    def mise_calls(self, subcommand: str) -> list[MiseCall]:
        calls_path = self.stubs_dir / "mise-calls.json"
        calls = json.loads(calls_path.read_text()) if calls_path.exists() else []
        if not isinstance(calls, list) or not all(is_mise_call(call) for call in calls):
            raise ValueError("Invalid mise call record")
        return [call for call in calls if is_mise_call(call) and call["subcommand"] == subcommand]

    def run(self, *arguments: str, stdin: str = "") -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [str(LAUNCHER_PATH), *arguments],
            env=self.environment,
            input=stdin,
            text=True,
            capture_output=True,
        )


MISSING_OPENSPEC_LINE = "npm:@fission-ai/openspec  1.11.0 (missing)  mise.toml  1.11.0"


class LauncherTest(unittest.TestCase):
    def assert_stops_agent(
        self, process: subprocess.CompletedProcess[str], *fragments: str
    ) -> None:
        self.assertEqual(process.returncode, 0)
        response = get_hook_response(json.loads(process.stdout))
        self.assertIs(response["continue"], False)
        for fragment in fragments:
            self.assertIn(fragment, response["stopReason"])
            self.assertIn(fragment, response["systemMessage"])

    def test_runs_hook_through_mise_from_home_local_bin_without_installs_when_path_has_no_mise(
        self,
    ) -> None:
        launcher = Launcher(self)
        launcher.install_mise(launcher.home / ".local" / "bin")
        payload = json.dumps({"hook_event_name": "Stop", "session_id": "session-1"})

        process = launcher.run("code-shape", stdin=payload)

        self.assertEqual(process.returncode, 0)
        self.assertEqual(json.loads(process.stdout), {})
        root = str(HOOK_PATH.parent.parent)
        [check] = launcher.mise_calls("ls")
        self.assertIn("--missing", check["arguments"])
        self.assertEqual(check["arguments"][-2:], ["python", "npm:@fission-ai/openspec"])
        [call] = launcher.mise_calls("exec")
        self.assertEqual(
            call["arguments"], ["-C", root, "exec", "--", "python3", str(HOOK_PATH), "code-shape"]
        )
        self.assertEqual(call["exec_auto_install"], "false")
        self.assertEqual(call["stdin"], payload)

    def test_refuses_unavailable_pins_and_escapes_hook_errors(self) -> None:
        launcher = Launcher(self)
        self.assert_stops_agent(launcher.run("diff"), "mise run doctor")
        self.assert_terminal_error(launcher.run("doctor"))
        launcher.install_mise(launcher.bin_dir)
        launcher.set_mise_answer("ls", stdout=MISSING_OPENSPEC_LINE)
        self.assert_stops_agent(launcher.run("proposal"), MISSING_OPENSPEC_LINE, "mise install")
        self.assert_terminal_error(launcher.run("review"))
        launcher.set_mise_answer("ls", stderr="not trusted", exit_code=1)
        self.assert_stops_agent(launcher.run("diff"), "not trusted", "mise run doctor")
        self.assertEqual(launcher.mise_calls("exec"), [])

        launcher.set_mise_answer("ls")
        launcher.set_mise_answer(
            "exec", stderr='KeyError: "baseline"\\ \t\x1b[31m\r\n', exit_code=3
        )
        self.assert_stops_agent(
            launcher.run("diff"), "`diff`", "exit code 3", 'KeyError: "baseline"\\'
        )

    def assert_terminal_error(self, process: subprocess.CompletedProcess[str]) -> None:
        self.assertEqual(process.returncode, 1)
        self.assertEqual(process.stdout, "")
        self.assertTrue(process.stderr.strip())

    def test_terminal_actions_preserve_output_and_exit_status(self) -> None:
        launcher = Launcher(self)
        launcher.install_mise(launcher.bin_dir)
        launcher.set_mise_answer("exec", stdout="failed\n", exit_code=2)
        for action in (("doctor",), ("review", CHANGE_NAME)):
            process = launcher.run(*action)
            self.assertEqual(process.returncode, 2)
            self.assertEqual(process.stdout, "failed\n")
            self.assertEqual(
                launcher.mise_calls("exec")[-1]["arguments"][5:], [str(HOOK_PATH), *action]
            )


class MissingToolTest(unittest.TestCase):
    def test_stops_agent_naming_openspec_and_doctor_when_openspec_is_missing(self) -> None:
        repository = HookRepository(self, missing_tools=("openspec",))
        repository.submit_prompt("Write a spec for gadgets")
        repository.write_proposal()

        response = repository.stop("proposal")

        self.assertIs(response["continue"], False)
        self.assertIn("could not find `openspec`", response["stopReason"])
        self.assertIn("mise run doctor", response["stopReason"])
        self.assertIn("mise run doctor", response["systemMessage"])
        self.assertEqual(repository.reviewer_calls(), [])


class RunChecksTest(unittest.TestCase):
    def setUp(self) -> None:
        temporary_dir = tempfile.TemporaryDirectory(prefix="review-gate-checks-test-")
        self.addCleanup(temporary_dir.cleanup)
        self.root = Path(temporary_dir.name)

    def read_pid(self, name: str) -> int:
        return int((self.root / name).read_text())

    def test_stops_check_with_every_child_process_when_check_exceeds_its_limit(self) -> None:
        check = review_gate.Check(".", (sys.executable, "-c", CHECK_WITH_CHILD_SOURCE, "child.pid"))

        [failure] = review_gate.run_checks(
            self.root, [check], check_timeout_seconds=1, total_timeout_seconds=10
        )

        self.assertIn("did not finish within its limit of 1 seconds per check", failure)
        self.assertTrue(wait_until_process_gone(self.read_pid("child.pid")))

    def test_stops_running_check_and_names_total_limit_when_checks_together_exceed_it(self) -> None:
        checks = [
            review_gate.Check(".", (sys.executable, "-c", "import time; time.sleep(1.5)")),
            review_gate.Check(".", (sys.executable, "-c", CHECK_WITH_CHILD_SOURCE, "child.pid")),
        ]

        [failure] = review_gate.run_checks(
            self.root, checks, check_timeout_seconds=2, total_timeout_seconds=3
        )

        self.assertIn("did not finish within the total limit of 3 seconds for all checks", failure)
        self.assertTrue(wait_until_process_gone(self.read_pid("child.pid")))

    def test_names_exceeded_limit_when_child_outside_process_group_keeps_output_open(self) -> None:
        check = review_gate.Check(
            ".", (sys.executable, "-c", CHECK_WITH_ESCAPED_CHILD_SOURCE, "child.pid")
        )
        self.addCleanup(
            lambda: (
                is_process_gone(self.read_pid("child.pid"))
                or os.kill(self.read_pid("child.pid"), signal.SIGKILL)
            )
        )

        with mock.patch.object(review_gate, "KILLED_CHECK_OUTPUT_TIMEOUT_SECONDS", 0.5):
            [failure] = review_gate.run_checks(
                self.root, [check], check_timeout_seconds=1, total_timeout_seconds=10
            )

        self.assertIn("did not finish within its limit of 1 seconds per check", failure)


def create_configured_repository(test_case: unittest.TestCase) -> HookRepository:
    repository = HookRepository(test_case)
    shutil.copytree(
        HOOK_PATH.parent,
        repository.root / ".agent-hooks",
        ignore=shutil.ignore_patterns("__pycache__"),
    )
    repository.git("add", ".agent-hooks")
    repository.git("commit", "--quiet", "-m", "Add hook configuration fixture")

    repository.environment.pop("CLAUDE_PROJECT_DIR", None)
    mise_stub = Path(repository.environment["PATH"].split(os.pathsep)[0]) / "mise"
    mise_stub.write_text(
        f"#!{sys.executable}\n"
        "import os, sys\n"
        "if sys.argv[3] == 'exec':\n"
        "    os.execv(sys.executable, [sys.executable, *sys.argv[6:]])\n"
    )

    return repository


class HookConfigurationTest(unittest.TestCase):
    def setUp(self) -> None:
        root = HOOK_PATH.parent.parent
        self.claude_config = json.loads((root / ".claude/settings.json").read_text())
        self.claude_hooks = get_hook_configuration(self.claude_config["hooks"])
        self.codex_hooks = get_hook_configuration(
            json.loads((root / ".codex/hooks.json").read_text())["hooks"]
        )

    def get_hooks(
        self, configuration: dict[str, list[HookGroup]], event: str
    ) -> list[HookDefinition]:
        return [hook for group in configuration.get(event, []) for hook in group["hooks"]]

    def test_clients_agree_on_actions_and_leave_time_for_full_review(self) -> None:
        for client, hooks in (("codex", self.codex_hooks), ("claude", self.claude_hooks)):
            for event in hooks:
                for hook in self.get_hooks(hooks, event):
                    self.assertEqual(shlex.split(hook["command"])[-2:], ["--client", client])

        self.assertEqual(set(self.codex_hooks), {"SessionStart", "UserPromptSubmit", "Stop"})
        [plans] = self.claude_hooks["PreToolUse"]
        self.assertEqual(plans["matcher"], "ExitPlanMode")
        self.assertEqual(
            [shlex.split(hook["command"])[-3] for hook in plans["hooks"]],
            ["plan", "necessity", "architecture"],
        )

        for event in self.codex_hooks:
            claude = self.get_hooks(self.claude_hooks, event)
            codex = self.get_hooks(self.codex_hooks, event)
            self.assertEqual(
                [shlex.split(hook["command"])[-3] for hook in claude],
                [shlex.split(hook["command"])[-3] for hook in codex],
            )
            for first, second in zip(claude, codex, strict=True):
                self.assertEqual(dict(first, command=second["command"]), second)

        stops = {
            shlex.split(hook["command"])[-3]: hook
            for hook in self.get_hooks(self.codex_hooks, "Stop")
        }
        self.assertEqual(
            set(stops),
            {
                "diff",
                "code-shape",
                "architecture",
                "necessity",
                "interface",
                "documentation",
                "proposal",
                "implementation",
            },
        )
        for gate, review in review_gate.FULL_REVIEWS.items():
            budget = review_gate.FULL_REVIEW_BUDGET_SECONDS
            self.assertLess(budget, stops[gate]["timeout"])
            self.assertGreaterEqual(
                budget, review_gate.CHECKS_TOTAL_TIMEOUT_SECONDS + review.reviewer.timeout_seconds
            )

    def test_matches_browser_launchers_without_a_helper_tag_in_project_settings(self) -> None:
        root = HOOK_PATH.parent.parent
        codex_config = tomllib.loads((root / ".codex/config.toml").read_text())
        claude_servers = json.loads((root / ".mcp.json").read_text())["mcpServers"]

        for server_name in ("chrome-devtools", "host-browser"):
            with self.subTest(server_name=server_name):
                self.assertEqual(
                    codex_config["mcp_servers"][server_name], claude_servers[server_name]
                )

        self.assertNotIn("GOFLAGS", codex_config["shell_environment_policy"]["set"])
        self.assertNotIn("GOFLAGS", self.claude_config["env"])
        self.assertEqual(
            codex_config["shell_environment_policy"]["set"]["AGENT_REVIEW_CLIENT"], "codex"
        )
        self.assertEqual(self.claude_config["env"]["AGENT_REVIEW_CLIENT"], "claude")

    def test_tracked_hooks_override_the_inherited_client_in_nested_directories(self) -> None:
        for client, hooks in (("codex", self.codex_hooks), ("claude", self.claude_hooks)):
            with self.subTest(client=client):
                self.check_entry_points(client, hooks)

    def check_entry_points(self, client: str, hooks: dict[str, list[HookGroup]]) -> None:
        repo = create_configured_repository(self)
        repo.environment["AGENT_REVIEW_CLIENT"] = "claude" if client == "codex" else "codex"
        repo.environment["CLAUDE_PROJECT_DIR"] = str(repo.root)
        nested = repo.root / "nested folder"
        nested.mkdir()

        def run(event: str, action: str, **payload: object) -> HookResponse:
            [command] = [
                hook["command"]
                for hook in self.get_hooks(hooks, event)
                if hook["command"].endswith(f" {action} --client {client}")
            ]
            process = subprocess.run(
                ["bash", "-c", command],
                cwd=nested,
                env=repo.environment,
                input=json.dumps(
                    {"session_id": "entry", "cwd": str(nested), "hook_event_name": event, **payload}
                ),
                capture_output=True,
                text=True,
                check=True,
            )
            return get_hook_response(json.loads(process.stdout.strip() or "{}"))

        for source in ("startup", "compact"):
            response = run("SessionStart", "session-start", source=source)
            self.assertIn("humanizer/SKILL.md", response["hookSpecificOutput"]["additionalContext"])
        run("UserPromptSubmit", "snapshot", prompt="Build widgets")
        repo.clear_calls()
        repo.write("src/widgets.py", "widgets = []\n")
        repo.set_stub(client, {"result": {"ok": False, "reason": "Fix the widgets"}})
        feedback = run("Stop", "diff")["reason"]
        repo.clear_calls()
        repo.set_stub(client, {})
        run("UserPromptSubmit", "snapshot", prompt=feedback)
        self.assertEqual(run("Stop", "diff"), {})
        [call] = repo.reviewer_calls()
        self.assertIn("Build widgets", call["prompt"])
        self.assertIn("src/widgets.py", call["prompt"])
        self.assertEqual(call["name"], client)
        self.assertEqual(call["effort_env"], "low")

        repo.clear_calls()
        repo.complete_tasks()
        self.assertIn("accepted the change", run("Stop", "implementation")["reason"])
        self.assertIn("correctness", repo.full_roles())
        for call in repo.reviewer_calls():
            self.assertEqual(call["name"], client)
            self.assertEqual(call["effort_env"], "medium")
            self.assertIn("opus" if client == "claude" else "gpt-6.3-astra", call["arguments"])

    def test_invalid_selection_fails_before_launch(self) -> None:
        repo = HookRepository(self)
        repo.environment["AGENT_REVIEW_CLIENT"] = "claude"
        for action in ("session-start", "snapshot", "doctor", "review"):
            process = subprocess.run(
                [sys.executable, str(HOOK_PATH), action, "--client", "invalid"],
                cwd=repo.root,
                env=repo.environment,
                capture_output=True,
                text=True,
            )
            self.assertEqual(process.returncode, 2)
            self.assertIn("--client codex or --client claude", process.stderr)
        self.assertEqual(repo.calls(), [])


SCREEN = "frontend/src/pages/Widgets.tsx"
LOCALE = "frontend/src/shared/i18n/locales/en.ts"
BROWSER = "frontend/browser/HttpFixture.ts"
SCRIPT = "desktop/scripts/prepare.mjs"
PROPOSAL = f"openspec/changes/{PROPOSAL_NAME}"
CHANGE = f"openspec/changes/{CHANGE_NAME}"


class QuickReviewTest(unittest.TestCase):
    def test_withdrawal_before_and_after_pack_steps(self) -> None:
        repo = HookRepository(self)
        repo.git("branch", "develop")
        base = repo.git("rev-parse", "HEAD")
        repo.write("earlier.md", "unrelated")
        for session in ("before", "between", "after"):
            repo.submit_prompt("Pack widgets", session, turn="pack")

        def review(session: str) -> str:
            repo.clear_calls()
            repo.stop("diff", session)
            return repo.role_prompt("diff", quick=True)

        repo.write("README.md", "packed")
        review("before")
        repo.submit_prompt("Cancel", "before", turn="pack")
        self.assertIn("Cancel", review("before"))

        repo.git("commit", "-am", "Pack")
        pack = repo.git("rev-parse", "HEAD")
        self.assertIn(pack, review("before"))
        repo.submit_prompt("Cancel", "between", turn="pack")
        review("between")

        merge = repo.git("commit-tree", "HEAD^{tree}", "-p", base, "-p", pack, "-m", "Merge")
        repo.git("update-ref", "refs/heads/develop", merge)
        repo.submit_prompt("Cancel", "after", turn="pack")

        orders = {"before": (base, base), "between": (pack, base), "after": (pack, merge)}
        for session, (head, develop) in orders.items():
            prompt = review(session)
            self.assertRegex(prompt, f"(?s)Pack.*{head}.*{develop}.*Cancel.*{pack}.*{merge}")
            self.assertIn("- README.md", prompt)
            self.assertNotIn("earlier.md", prompt)

    def test_new_requests_do_not_inherit_permission(self) -> None:
        repo = HookRepository(self)
        develop = repo.git("rev-parse", "HEAD")
        repo.git("branch", "develop")
        repo.git("switch", "--orphan", "new")
        for session, turn in (("other", "pack"), ("first", "new"), ("first", ""), ("", "pack")):
            repo.submit_prompt("Pack widgets", "first" if session else "", turn="pack")
            repo.write("before.md", session + turn)
            repo.submit_prompt("AUTOMATIC REVIEW: diff\nExplain this", session, turn=turn)
            repo.write("after.md", session + turn)

            repo.stop("diff", session)
            prompt = repo.role_prompt("diff", quick=True)
            self.assertIn("Explain this", prompt)
            self.assertIn(f"HEAD=unavailable develop={develop}", prompt)
            self.assertNotIn("Pack widgets", prompt)
            self.assertIn("after.md", prompt)
            self.assertNotIn("before.md", prompt)
            if not session or not turn:
                self.assertIn("incomplete", prompt)
            repo.clear_calls()

    def test_plan_requires_text_and_reports_rejection(self) -> None:
        repo = HookRepository(self)
        repo.submit_prompt("Plan widgets")
        payload: dict[str, object] = {
            "hook_event_name": "PreToolUse",
            "session_id": "session-1",
            "tool_name": "ExitPlanMode",
        }
        self.assertEqual(
            repo.run_hook("architecture", payload)["hookSpecificOutput"]["permissionDecision"],
            "deny",
        )
        self.assertEqual(repo.reviewer_calls(), [])

        payload["tool_input"] = {"plan": "Add widgets."}
        self.assertEqual(repo.run_hook("plan", payload), {})
        [call] = repo.reviewer_calls()
        self.assertIn("Add widgets.", call["prompt"])
        self.assertIn(quick_heading("plan"), call["prompt"])

        repo.set_reviewer_result({"ok": False, "reason": "Offer manual exports."})
        denial = repo.run_hook("necessity", payload)["hookSpecificOutput"]
        self.assertEqual(denial["permissionDecision"], "deny")
        self.assertIn("Offer manual exports.", denial["permissionDecisionReason"])

    def test_routes_only_current_edits_and_rechecks_blockers(self) -> None:
        docs = [
            "docs/testing.md",
            "backend/README.md",
            "assets/readme/README.ru.md",
            "backend/AGENTS.md",
            ".agents/skills/testing/SKILL.md",
            ".agent-hooks/diff-prompt.md",
            "README.md",
        ]
        screens = [SCREEN, LOCALE, "frontend/src/theme.module.css"]
        sources = [
            SCREEN,
            LOCALE,
            BROWSER,
            SCRIPT,
            "backend/one.go",
            "website/app/page.tsx",
            "frontend/src/Widgets.test.tsx",
            "frontend/src/widgets.fixture.tsx",
            "frontend/src/entities/list.ts",
        ]
        for gate, paths in (
            ("code-shape", sources),
            ("interface", screens),
            ("documentation", docs),
        ):
            with self.subTest(gate=gate):
                repo = HookRepository(self)
                for earlier in ("docs/earlier.md", "frontend/src/Earlier.tsx", "docs/testing.md"):
                    repo.write(earlier, "earlier\n")
                repo.submit_prompt("Update widgets")
                for path in (
                    "openspec/specs/widgets/spec.md",
                    "backend/api/generated/README.md",
                    ".agents/skills/openspec-explore/SKILL.md",
                    "frontend/vite.config.ts",
                    "backend/api/api.gen.go",
                    "frontend/src/api.gen.ts",
                ):
                    repo.write(path, "ignored\n")
                self.assertEqual(repo.stop(gate), {})
                self.assertEqual(repo.reviewer_calls(), [])

                for path in set(docs + sources + screens) - {"README.md"}:
                    repo.write(path, "changed\n")
                (repo.root / "README.md").unlink()
                repo.git("add", "docs/testing.md")
                repo.set_reviewer_result(
                    {"ok": False, "reason": "Fix widgets.\nAdvice: share setup."}
                )
                rejection = repo.stop(gate)
                self.assertEqual(rejection["decision"], "block")
                self.assertIn("Fix widgets.", rejection["reason"])
                self.assertIn("Advice: share setup.", rejection["reason"])
                [call] = repo.reviewer_calls()
                self.assertEqual(call["effort_env"], "low")
                self.assertIn(quick_heading(gate), call["prompt"])
                if gate == "interface":
                    self.assertIn("product-design/SKILL.md", call["prompt"])
                changed = call["prompt"].split("Currently changed paths:\n")[1]
                self.assertCountEqual(changed.splitlines(), [f"- {path}" for path in paths])

                repo.clear_calls()
                repo.write(paths[0], "fixed\n")
                repo.set_reviewer_result({"ok": True, "reason": "Keep setup local."})
                self.assertEqual(repo.stop(gate), {"systemMessage": "Keep setup local."})
                self.assertEqual(repo.stop(gate), {})
                self.assertEqual(len(repo.reviewer_calls()), 1)

    def test_diff_and_architecture_scope_and_stall_limit(self) -> None:
        repo = HookRepository(self)
        repo.submit_prompt("Build widgets", turn="build")
        repo.write("backend/api/openapi.yaml", "excluded\n")
        repo.write("backend/api/client.gen.go", "excluded\n")
        repo.write("backend/api/agent.yaml", "wrong error format")
        repo.write("AGENTS.md", "Module inventory")

        repo.set_reviewer_result({"ok": False, "reason": "Error format"})
        self.assertIn("Error format", repo.stop("architecture")["reason"])
        [architecture] = repo.reviewer_calls()
        self.assertIn("- backend/api/agent.yaml", architecture["prompt"])
        for reference in ("docs/architecture.md", "frontend/AGENTS.md", "api-design/SKILL.md"):
            self.assertIn(reference, architecture["prompt"])

        repo.clear_calls()
        repo.set_reviewer_result({"ok": False, "reason": "Remove inventory."})
        for attempt in range(3):
            repo.write("backend/widgets.go", str(attempt))
            response = repo.stop("diff")
            if attempt < 2:
                self.assertEqual(response["decision"], "block")
                self.assertIn("Remove inventory.", response["reason"])
                correction = "\nCancel changes" if attempt == 0 else ""
                repo.submit_prompt(response["reason"] + correction, turn="build")
            else:
                self.assertIs(response["continue"], False)
        call = repo.reviewer_calls()[-1]
        self.assertRegex(call["prompt"], "(?s)Build widgets.*Cancel changes")
        self.assertEqual(call["prompt"].count("AUTOMATIC REVIEW:"), 1)
        self.assertIn("develop=unavailable", call["prompt"])
        self.assertIn("backend/AGENTS.md", call["prompt"])
        self.assertIn("- backend/widgets.go", call["prompt"])
        self.assertIn("- AGENTS.md", call["prompt"])
        self.assertIn("inventories", call["prompt"])
        self.assertNotIn("- backend/api/openapi.yaml", call["prompt"])
        self.assertNotIn("- backend/api/client.gen.go", call["prompt"])
        for pathspec in DIFF_EXCLUSIONS:
            self.assertIn(pathspec, call["prompt"])
        arguments = call["arguments"]
        self.assertEqual(arguments[arguments.index("--permission-mode") + 1], "plan")
        self.assertTrue(json.loads(arguments[arguments.index("--settings") + 1])["disableAllHooks"])


class FullReviewTest(FullReviewAssertions, SummaryAssertions):
    def test_only_reviews_ready_changes(self) -> None:
        repo = HookRepository(self)
        base = repo.git("rev-parse", "HEAD")
        repo.git("branch", "develop")
        repo.submit_prompt("Build gadgets", session_id="ordinary")
        repo.submit_prompt("/opsx:propose gadgets", turn="plan")
        repo.write_change(("old",), "- [x] old", name="archive/done")
        repo.write_change(("old",), "- [ ] old", name="archive/draft")
        repo.write(f"{CHANGE}/specs/widgets/spec.md", "edited")
        repo.write(f"{PROPOSAL}/proposal.md", "draft")
        self.assertEqual(repo.stop("implementation", "ordinary"), {})
        for tasks in ("", "# No tasks"):
            if tasks:
                repo.write(f"{PROPOSAL}/tasks.md", tasks)
            self.assertEqual(repo.stop("proposal"), {})
        self.assertEqual(repo.calls(), [])

        repo.write_proposal()
        for status in ({"exit_code": 1}, {"output": '{"isPlanningComplete":false}'}):
            repo.set_stub("openspec", {"status": status})
            self.assertEqual(repo.stop("proposal"), {})
            self.assertEqual(repo.reviewer_calls(), [])
        repo.set_stub("openspec", {})
        repo.git("add", PROPOSAL)
        repo.git("commit", "-m", "Plan")
        plan = repo.git("rev-parse", "HEAD")
        repo.complete_tasks()
        repo.submit_prompt("Clarify gadgets", turn="plan")
        repo.git("commit", "-am", "Complete")
        tip = repo.git("rev-parse", "HEAD")
        repo.git("update-ref", "refs/heads/develop", plan)

        self.assertEqual(repo.stop("implementation"), {})
        self.assertEqual(repo.reviewer_calls(), [])
        repo.stop("implementation", "ordinary")
        self.assertIn("correctness", repo.full_roles())

        issue = finding("mismatch", "Conflicting rules")
        repo.set_role_findings(requirements=[issue], **{"repeat review": [issue]})
        for role in ("requirements", "repeat review"):
            repo.clear_calls()
            feedback = repo.stop("proposal")["reason"]
            prompt = repo.role_prompt(role)
            self.assertRegex(
                prompt,
                f"(?s){base}.*{base}.*opsx:propose.*{plan}.*{base}.*Clarify gadgets.*{tip}.*{plan}",
            )
            self.assertNotIn("AUTOMATIC REVIEW:", prompt)
            repo.submit_prompt(feedback, turn="plan")

    def test_starts_all_assigned_reviews_together_without_running_verification(self) -> None:
        for selector in ("frontend src/pages/widgets", "suite browser-ui", ""):
            gate = "proposal" if selector else "implementation"
            repo = HookRepository(self, missing_tools=("codex",))
            repo.submit_prompt("/opsx:propose add-gadgets" if gate == "proposal" else "Implement")
            if gate == "proposal":
                repo.write_proposal((), test_plan=make_test_plan(selector))
                reviewers = ["Role: tests", "Role: simplification", "Role: clarity"]
            else:
                repo.write_change(("widgets", "parts"), "- [x] done")
                repo.write_change(("gizmos",), "- [x] done", "add-gizmos")
                repo.record_budget([SCREEN, "backend/api/openapi.yaml", "frontend/src/api.gen.ts"])
                repo.write(SCREEN, "export {};")
                repo.write("backend/api/openapi.yaml", "excluded")
                repo.write("frontend/src/api.gen.ts", "excluded")
                repo.write(".agent-hooks/review_test.py", FAILING_HOOK_TEST)

                reviewers = [f"{CHANGE}\nRole: tests", "add-gizmos\nRole: simplification"]
            repo.set_stub(repo.review_client, {"wait_for_reviewers": reviewers})
            response = repo.stop(gate)
            if gate == "proposal":
                self.assertEqual(response, {})
                self.assertIn("--strict", repo.calls("openspec")[-1]["arguments"])
                self.assertIn("docs/glossary.md", repo.role_prompt("requirements"))
            else:
                self.assert_accepts_change_and_asks_for_summary(response)
                prompts = "\n".join(call["prompt"] for call in repo.reviewer_calls())
                for spec in ("widgets", "parts", "gizmos"):
                    self.assertIn(f"/specs/{spec}/spec.md", prompts)
            self.assertEqual(repo.check_calls(), [])
            self.assert_full_review_roles(repo)
            self.assertIn("product-design/SKILL.md", repo.role_prompt("interface"))
            for call in repo.reviewer_calls():
                self.assertNotIn("- backend/api/openapi.yaml", call["prompt"])
                self.assertNotIn("- frontend/src/api.gen.ts", call["prompt"])
                for pathspec in DIFF_EXCLUSIONS:
                    self.assertIn(pathspec, call["prompt"])

    def test_committed_rules_and_repairs_stay_with_their_change(self) -> None:
        repo = HookRepository(self)
        api = "backend/api/agent.yaml"
        repo.record_budget([api, "AGENTS.md"])
        repo.write(api, "error: incorrect format")
        repo.write("AGENTS.md", "Modules include orders and users.")

        repo.git("add", ".")
        repo.git("commit", "-qm", "contracts")
        repo.submit_prompt("Finish")
        repo.write(f"{CHANGE}/tasks.md", "- [x] done")
        repo.set_role_findings(
            architecture=[finding("architecture", "Error format", api)],
            **{"documentation and tasks": [finding("docs", "Inventory", "AGENTS.md")]},
        )
        first = repo.stop("implementation")["reason"]
        self.assertIn("[architecture]", first)
        self.assertIn("[docs]", first)
        for detail in (f"- {api}", "api-design/SKILL.md"):
            self.assertIn(detail, repo.role_prompt("architecture"))
        self.assertIn("- AGENTS.md", repo.role_prompt("documentation and tasks"))
        repo.set_stub(repo.review_client, {})

        def finish(role: str = "correctness") -> str:
            repo.clear_calls()
            repo.git("add", ".")
            repo.git("commit", "-qm", role)
            self.assert_accepts_change_and_asks_for_summary(repo.stop("implementation"))
            return repo.role_prompt(role)

        repo.submit_prompt("Other")
        repo.write_change((), "- [x] done", PROPOSAL_NAME)
        self.assertIn(PROPOSAL, finish())
        self.assertNotIn("repeat review", repo.full_roles())

        repo.clear_calls()
        repo.submit_prompt("Before acceptance", "second")
        repo.submit_prompt("Repair")
        spec = f"{CHANGE}/specs/widgets/spec.md"
        (repo.root / spec).unlink()
        repo.write(api, "error: valid")
        repo.write("AGENTS.md", "Ask before resetting an installation.")
        for gate in ("architecture", "diff", "necessity"):
            repo.stop(gate)
        self.assertEqual(repo.reviewer_calls(), [])
        prior, edits = finish("repeat review").split("Paths changed after the previous review:")
        for detail in ("Error format", "Inventory"):
            self.assertIn(detail, prior)
        for path in (spec, api, "AGENTS.md"):
            self.assertIn(path, edits)

        for path in ("README.md", api, f"{CHANGE}/design.md"):
            repo.submit_prompt("Edit " + path)
            (repo.root / path).chmod(0o755)
            self.assertIn(PROPOSAL if path == "README.md" else CHANGE, finish())
            self.assertEqual(repo.stop("implementation", "second"), {})

    def test_reviews_committed_comments_when_only_final_task_changes(self) -> None:
        repo = HookRepository(self)
        path = "backend/widgets.go"
        repo.record_budget([path])
        revision = repo.git("rev-parse", "HEAD")
        repo.write(path, "// Build builds.\nfunc Build() {}")
        repo.git("add", ".")
        repo.git("commit", "-qm", "build")
        repo.submit_prompt("Check last task")
        repo.write(f"{CHANGE}/tasks.md", "- [x] Build")
        rejection = {"ok": False, "reason": "Redundant"}
        repo.set_stub(repo.review_client, {"by_heading": {quick_heading("code-shape"): rejection}})
        first = repo.stop("implementation")["reason"]
        self.assertRegex(first, "(?s)did not accept.*Redundant")
        assignment = rf"(?s){revision}.*Currently changed paths:\n- {path}"
        self.assertRegex(repo.role_prompt("code-shape", quick=True), assignment)
        self.assertIn("+// Build", repo.git("diff", revision, "--", path))

        repo.clear_calls()
        repo.write(path, "func Build() {}")
        repo.set_stub(repo.review_client, {"by_role": {"": {"exit_code": 1}}})
        self.assertIn("Redundant", repo.stop("implementation", message="Evidence")["reason"])
        self.assertIn("Evidence", repo.role_prompt("code-shape", quick=True))
        self.assertRegex(repo.role_prompt("code-shape", quick=True), assignment)
        self.assertNotIn("+// Build", repo.git("diff", revision, "--", path))

        repo.clear_calls()
        repo.set_stub(repo.review_client, {})
        self.assert_accepts_change_and_asks_for_summary(repo.stop("implementation"))
        self.assertEqual(repo.full_roles(), [])

    def test_deadlines_and_reviewer_categories(self) -> None:
        for gate in ("proposal", "implementation"):
            repo = HookRepository(self)
            repo.submit_prompt("Work on widgets")
            if gate == "proposal":
                repo.write_proposal()
            else:
                repo.complete_tasks()
            with mock.patch.object(review_gate, "FULL_REVIEW_BUDGET_SECONDS", 5):
                response = repo.stop_in_process(gate)
            self.assertEqual(response["decision"], "block")
            self.assertIn(review_gate.BUDGET_EXHAUSTED_ERROR, response["reason"])
            self.assertEqual(repo.reviewer_calls(), [])

            repo.set_reviewer_result(
                {"findings": [finding("bug" if gate == "proposal" else "gap", "Wrong category")]}
            )
            self.assertIn("schema", repo.stop(gate)["reason"])

    def test_invalid_or_missing_plan_stops_before_checks_or_reviewers(self) -> None:
        for gate in ("proposal", "implementation"):
            repo = HookRepository(self)
            repo.submit_prompt("Work on widgets")
            if gate == "proposal":
                repo.write_proposal(test_plan=None)
            else:
                repo.complete_tasks(test_plan=None)
            self.assertIn("no test plan", repo.stop(gate)["reason"])

            change = PROPOSAL if gate == "proposal" else CHANGE
            repo.write(f"{change}/tests.md", make_test_plan("mise run test"))
            response = repo.stop(gate)
            self.assertEqual(response["decision"], "block")
            self.assertIn("not a selector", response["reason"])
            self.assertFalse(
                any(call["arguments"][0] == "validate" for call in repo.calls("openspec"))
            )
            self.assertEqual(repo.check_calls(), [])
            self.assertEqual(repo.reviewer_calls(), [])

    def test_counts_progress_across_proposals_fences_duplicate_errors_and_validation(self) -> None:
        repo = HookRepository(self)
        repo.submit_prompt("Write proposals")
        names = (PROPOSAL_NAME, "add-gizmos", "add-screens")
        failures = {
            name: {"exit_code": 1, "output": f"Missing scenario in {name}"} for name in names
        }
        for name in names:
            repo.write_change((name,), "- [ ] Build", name, make_test_plan("none", fence="sh"))
        self.assertIn("Fix the test plan", repo.stop("proposal")["reason"])

        for name, selector in zip(names, ("none", "suite unknown", "none"), strict=True):
            path = f"openspec/changes/{name}/tests.md"
            for count in (3, 2, 1):
                repo.write(path, make_test_plan("none", *([selector] * count)))
                report = repo.stop("proposal")["reason"]
                error = (
                    "names an unknown suite"
                    if selector != "none"
                    else "`none` must be the only line"
                )
                self.assertEqual(report.count(error), count)
            repo.write(path, DEFAULT_TEST_PLAN)

        for name in names:
            repo.set_stub("openspec", {"validate": {"by_change": failures}})
            report = repo.stop("proposal")["reason"]
            for failed in failures:
                self.assertIn(f"openspec validate {failed} --strict", report)
                self.assertIn(f"Missing scenario in {failed}", report)
            failures.pop(name)
        self.assertEqual(repo.reviewer_calls(), [])
        repo.set_stub("openspec", {})
        self.assertIn("accepted the proposal", repo.stop("proposal")["reason"])

    def test_reordering_or_regressing_validation_does_not_count_as_progress(self) -> None:
        bad = make_test_plan("suite first", "suite second")
        for plans in (
            (
                bad,
                make_test_plan("suite second", "suite first"),
                make_test_plan("suite  second", "suite first"),
            ),
            (DEFAULT_TEST_PLAN, bad, DEFAULT_TEST_PLAN),
        ):
            repo = HookRepository(self)
            repo.submit_prompt("Write proposal")
            repo.set_stub("openspec", {"validate": {"exit_code": 1, "output": "Missing scenario"}})
            for plan in plans:
                repo.write_proposal(test_plan=plan)
                response = repo.stop("proposal")
            self.assertIs(response["continue"], False)
            self.assertIn("2 repeats without progress", response["stopReason"])


class RepeatReviewTest(SummaryAssertions):
    review_client = "codex"

    def test_clarity_receives_only_its_own_context_on_initial_and_repeat_review(self) -> None:
        repo = HookRepository(self)
        repo.submit_prompt("The cleanup runs before inspection")
        repo.write_proposal()
        proposal = f"{PROPOSAL}/proposal.md"
        repo.write(f"{PROPOSAL}/design.md", "The cleanup removes leftover files")
        repo.set_role_findings(
            clarity=[finding("gap", "Missing cause", proposal)],
            requirements=[finding("mismatch", "Conflicting rules")],
        )

        report = repo.stop("proposal", message="Cleanup masks deletion errors")["reason"]
        self.assertIn("[gap]", report)
        initial_prompt = repo.role_prompt("clarity")
        self.assertNotIn(f"{PROPOSAL}/design.md", initial_prompt)

        repo.clear_calls()
        repo.write(proposal, "Cleanup can hide files that the deletion test missed.")
        repo.set_role_findings(clarity=[finding("minor", "Prefer active voice", proposal)])

        response = repo.stop("proposal", message="Cleanup masks deletion errors")
        self.assertIn("accepted the proposal", response["reason"])

        repeat_prompt = repo.role_prompt("clarity")
        self.assertIn("Missing cause", repeat_prompt)
        self.assertNotIn("Missing cause", repo.role_prompt("repeat review"))

        for prompt in (initial_prompt, repeat_prompt):
            self.assertIn(proposal, prompt)
            self.assertNotIn("The cleanup runs before inspection", prompt)
            self.assertNotIn("Cleanup masks deletion errors", prompt)
            self.assertNotIn("The cleanup removes leftover files", prompt)
            self.assertNotIn("Conflicting rules", prompt)

    def test_confines_recheck_to_findings_and_subsequent_edits_then_reopens_after_acceptance(
        self,
    ) -> None:
        for gate, category, path in (
            ("proposal", "test_design", f"{PROPOSAL}/tasks.md"),
            ("implementation", "bug", "src/widgets.py"),
        ):
            repo = HookRepository(self, missing_tools=("claude",))
            repo.submit_prompt("Work on widgets")
            if gate == "proposal":
                repo.write_proposal()
                role, invalid = "architecture", "test_design"
            else:
                role, invalid = "simplification", "missing_test"
                repo.write("src/earlier.py", "earlier")
                repo.complete_tasks()
                repo.record_budget([path, "src/earlier.py"])
            issue = finding(category, "Missing setup")
            issues = [issue, issue, finding(category, "Leaked process")]
            blockers = {"tests": issues}
            if gate == "proposal":
                blockers["requirements"] = [finding("mismatch", "Conflicting rules")]
            else:
                blockers["correctness"] = [issue]
                blockers["documentation and tasks"] = [finding("docs", "Unverified")]

            repo.set_role_findings(**blockers, **{role: [finding(invalid, "Invalid demand")]})
            first = repo.stop(gate)["reason"]
            self.assertIn(f"invalid category for {role}", first)
            self.assertNotIn("Invalid demand", first)
            if gate == "implementation":
                self.assertIn("[docs]", first)
                docs = repo.role_prompt("documentation and tasks")
                self.assertRegex(docs.partition("OpenSpec change:")[0], "tasks.md.*verification")

            repo.clear_calls()
            if gate == "proposal":
                blockers["architecture"] = blockers["requirements"]
            repo.set_role_findings(**blockers)
            recovered = repo.stop(gate)["reason"]
            prompts = "".join(call["prompt"] for call in repo.reviewer_calls())
            self.assertEqual(prompts.count("Missing setup"), 1)
            self.assertIn(f"[{category}]", recovered)
            if gate == "implementation":
                repo.set_reviewer_result({"findings": [*issues, finding("bug", "New leak")]})
                recovered = repo.stop(gate)["reason"]
                self.assertIn("New leak", recovered)

            repo.clear_calls()
            repo.submit_prompt(recovered)
            repo.write(path, "- [ ] Verify setup\n")
            advice = finding("scope" if gate == "proposal" else "minor", "Leave setup manual")
            repo.set_role_findings(**{"repeat review": [advice]})

            response = repo.stop(gate, message="Shared setup")
            calls = repo.reviewer_calls()

            if gate == "proposal":
                self.assertIn(path, repo.role_prompt("clarity"))
                self.assertCountEqual(repo.full_roles(), ["clarity", "repeat review"])
                calls = [call for call in calls if "Role: repeat review" in call["prompt"]]

            [call] = calls
            self.assertEqual(call["name"], "codex")
            self.assertEqual(call["effort_env"], "medium")
            for evidence in ("Role: repeat review", "Missing setup", "Shared setup"):
                self.assertIn(evidence, call["prompt"])
            for report in (first, recovered, call["prompt"]):
                self.assertEqual(report.count("Missing setup"), 1)
                self.assertEqual(report.count("Leaked process"), 1)
                self.assertEqual(report.count("Conflicting rules"), int(gate == "proposal"))
            changed = call["prompt"].split("Paths changed after the previous review:")[1]
            self.assertIn(path, changed)
            self.assertNotIn("design.md" if gate == "proposal" else "src/earlier.py", changed)
            self.assertIn("Leave setup manual", response["reason"])
            if gate == "implementation":
                self.assert_accepts_change_and_asks_for_summary(response)

            repo.clear_calls()
            self.assertEqual(repo.stop(gate), {})
            self.assertEqual(repo.calls(), [])
            repo.write(path, "- [ ] Verify setup again\n")
            repo.stop(gate)
            self.assertIn("tests", repo.full_roles())

    def test_partial_failures_keep_confirmed_issues_and_each_roles_last_reviewed_files(
        self,
    ) -> None:
        repo = HookRepository(self)
        repo.submit_prompt("Continue")
        repo.complete_tasks()
        repo.write("src/widgets.py", "earlier")
        repo.record_budget(["src/widgets.py", "src/gadgets.py"])
        issues = [finding("architecture", f"Issue {index}") for index in range(4)]
        rejected = {"result": {"findings": issues}}
        unavailable = {"exit_code": 1, "output": "Model unavailable"}
        repo.set_stub(
            "codex", {"by_role": {"architecture": rejected, "simplification": unavailable}}
        )
        first = repo.stop("implementation")["reason"]
        self.assertIn("Issue 3", first)
        self.assertIn("Model unavailable", first)

        repo.write("src/gadgets.py", "later")
        repo.set_stub("codex", {"by_role": {"architecture": unavailable}})
        for attempt in range(2):
            repo.clear_calls()
            report = repo.stop("implementation")["reason"]
            self.assertIn("Confirmed blockers pending recheck", report)
            self.assertIn("Issue 3", report)
            self.assertIn("Model unavailable", report)
            prompt = repo.role_prompt("architecture")
            self.assertIn("Issue 3", prompt)
            self.assertIn("### Role: repeat review", prompt)
            self.assertIn("### Role: architecture", prompt)
            self.assertNotIn("### Role: tests", prompt)
            paths = prompt.split("Paths changed after the previous review:")[1]
            self.assertIn("src/gadgets.py", paths)
            self.assertNotIn("src/widgets.py", paths)
            if attempt:
                self.assertEqual(repo.full_roles(), ["architecture"])
            else:
                self.assertNotIn("Previous review findings:", repo.role_prompt("simplification"))

        repo.set_stub("codex", {"by_role": {"architecture": rejected}})
        recovery = repo.stop("implementation")["reason"]
        self.assertIn("Issue 3", recovery)
        self.assertNotIn("Model unavailable", recovery)

    def test_stops_on_stalled_or_worse_findings_and_retries_after_progress(self) -> None:
        for remaining in (None, 4, 3, 2):
            repo = HookRepository(self)
            repo.submit_prompt("Continue")
            repo.complete_tasks()
            issues = [finding("bug", f"Issue {index}") for index in range(4)]
            repo.set_role_findings(tests=issues[:3])
            self.assertIn("Issue 2", repo.stop("implementation")["reason"])
            repo.set_stub("codex", {"exit_code": 1, "output": "Model unavailable"})
            self.assertIn("Retry the unavailable review", repo.stop("implementation")["reason"])

            if remaining:
                repo.set_reviewer_result({"findings": issues[:remaining]})
            response = repo.stop("implementation")
            if remaining in (2, 3):
                self.assertIn(f"Issue {remaining - 1}", response["reason"])
                repo.set_reviewer_result({"findings": issues[:1]})
                self.assertIn("Issue 0", repo.stop("implementation")["reason"])
            else:
                self.assertIs(response["continue"], False)
                self.assertIn("2 repeats without progress", response["stopReason"])
                self.assertIn("Issue 3" if remaining else "Issue 2", response["stopReason"])


class ReviewCommand(unittest.TestCase):
    def run_review(
        self, repository: HookRepository, *arguments: str
    ) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [sys.executable, str(HOOK_PATH), "review", *arguments],
            cwd=repository.root,
            env=repository.environment,
            stdin=subprocess.DEVNULL,
            text=True,
            capture_output=True,
        )


class ChangeBudgetTest(SummaryAssertions, ReviewCommand):
    def test_blocks_turn_before_reviewers_when_the_test_plan_is_malformed(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.complete_tasks(test_plan=make_test_plan("suite unknown", "mise run agent:test"))
        repository.write("README.md", "text\n" * 301)
        self.assertRegex(
            repository.stop("implementation")["reason"],
            r"301 additions.*Simplify.*remeasure.*Size rationale",
        )

        repository.write("README.md", "text\n" * 300)
        self.assertIn("suite unknown", repository.stop("implementation")["reason"])
        repository.write(
            f"openspec/changes/{CHANGE_NAME}/tests.md", make_test_plan("mise run agent:test")
        )
        response = repository.stop("implementation")

        self.assertEqual(response["decision"], "block")
        self.assertIn("`mise run agent:test` is not a selector", response["reason"])
        self.assertEqual(repository.check_calls(), [])
        self.assertEqual(repository.reviewer_calls(), [])

    def test_measures_the_same_patch_across_commits_and_retries(self) -> None:
        repo = HookRepository(self)
        repo.write("service", "old\n" * 250)
        repo.write("old", "moved\n" * 501)
        repo.write("obsolete", "unused\n" * 2000)
        repo.git("add", ".")
        repo.git("commit", "-qm", "base")
        repo.submit_prompt("Implement widgets")
        repo.complete_tasks()
        excluded = [
            "api.gen.go",
            "backend/api/openapi.yaml",
            "uv.lock",
            ".mise/locks/npm/package.json",
        ]
        files = ["service", "obsolete", "fixture", "package.json", "image", "old", "new name"]
        repo.record_budget([*files, *excluded])
        proposal = repo.root / f"openspec/changes/{CHANGE_NAME}/proposal.md"
        original = proposal.read_text()

        def check(lines: int, *, accepted: bool, detail: str = "") -> None:
            index = repo.git("write-tree")
            repo.clear_calls()
            automatic = repo.stop("implementation")
            if accepted:
                self.assert_accepts_change_and_asks_for_summary(automatic)
            else:
                self.assertEqual(repo.reviewer_calls(), [])

            manual = self.run_review(repo, CHANGE_NAME)
            self.assertEqual(manual.returncode, 0 if accepted else 1, manual.stdout)
            self.assertEqual(repo.git("write-tree"), index)
            for report in (automatic["reason"], manual.stdout):
                self.assertIn(f"{CHANGE_NAME}: {lines} additions", report)
                if detail:
                    self.assertRegex(report.lower(), detail)

        repo.write("service", "new\n" * 250)
        repo.git("rm", "obsolete")
        repo.git("commit", "-qam", "replace")
        repo.write("fixture", "# setup\n" * 40)
        repo.git("add", "fixture")
        repo.submit_prompt("Finish verification")
        repo.write("fixture", "# setup\n" * 50)
        (repo.root / "old").rename(repo.root / "new name")
        repo.write("image", "\0bytes")
        for path in [*excluded, "unrelated"]:
            repo.write(path, "excluded\n" * 600)
        check(300, accepted=True, detail="image")

        repo.git("add", "old", "new name")
        repo.write("package.json", "entry\n" * 50)
        check(350, accepted=False, detail="simplify.*remeasure.*size rationale")
        proposal.write_text(
            original
            + "Size rationale: Reused setup. Cutting the restore check would hide data loss.\n"
        )
        repo.write("package.json", "entry\n" * 201)
        check(501, accepted=False, detail="simplify.*remeasure.*split.*still above 500")
        repo.write("package.json", "entry\n" * 200)
        check(500, accepted=True)
        proposal.write_text(original)
        check(500, accepted=False, detail="simplify.*remeasure.*size rationale")

        repo.write("package.json", "entry\n" * 201)
        proposal.write_text(original + "Behavior-preserving refactor: yes\n")
        repo.git("add", ".")
        repo.git("commit", "-qm", "refactor")
        check(501, accepted=True)


class ManualReviewTest(ReviewCommand, FullReviewAssertions):
    def test_committed_ui_and_unrelated_pending_edits_stay_separate(self) -> None:
        repo = HookRepository(self)
        component = "frontend/src/List.tsx"
        image = "frontend/browser/references/widgets.png"
        unrelated = "frontend/src/Other.tsx"
        repo.record_budget([SCREEN, component, image])
        repo.write(SCREEN, "first")
        repo.write(image, "reference")
        repo.git("add", ".")
        repo.git("commit", "-qm", "first")
        repo.write(component, "old label")
        repo.submit_prompt("Edit copy")
        repo.write(component, "copy")
        repo.stop("interface")
        quick = repo.role_prompt("interface", quick=True)
        self.assertIn("-old label", quick)
        self.assertIn("+copy", quick)
        self.assertNotIn(SCREEN, quick)

        repo.clear_calls()
        repo.submit_prompt("Finish")
        repo.write(f"{CHANGE}/tasks.md", "- [x] done")
        repo.write(component, "final")
        repo.write(unrelated, "other")
        repo.set_role_findings(interface=[finding("interface", "Duplicate button")])
        self.assertIn("[interface]", repo.stop("implementation")["reason"])
        repo.stop("interface")
        self.assertIn(unrelated, repo.role_prompt("interface", quick=True))
        self.assertNotIn(component, repo.role_prompt("interface", quick=True))
        for path in (SCREEN, component):
            self.assertIn(path, repo.role_prompt("interface"))

        categories = ("interface", "test_design", "simplify")
        issues = [finding(category, f"Manual {category}") for category in categories]
        repo.set_role_findings(**{"repeat review": issues})
        self.assertEqual(self.run_review(repo).returncode, 1)
        repo.clear_calls()
        repo.set_stub(repo.review_client, {})
        repo.write(component, "one button")
        self.assertIn("accepted the change", repo.stop("implementation")["reason"])
        for issue in issues:
            self.assertIn(issue["summary"], repo.role_prompt("repeat review"))
        repo.clear_calls()
        self.assertIn("interface accepted", self.run_review(repo, CHANGE_NAME).stdout)
        self.assertIn(image, repo.role_prompt("interface"))
        self.assertNotIn(unrelated, repo.role_prompt("interface"))

    def test_reviews_with_only_the_selected_client_and_skips_unrelated_checks(self) -> None:
        for client, other in (("claude", "codex"), ("codex", "claude")):
            with self.subTest(client=client):
                repository = HookRepository(self, missing_tools=(other,))
                repository.environment["AGENT_REVIEW_CLIENT"] = client
                repository.complete_tasks()
                repository.record_budget([BROWSER])
                repository.write(BROWSER, "export {}")
                repository.set_stub(
                    client, {"wait_for_reviewers": [quick_heading("code-shape"), "Role: tests"]}
                )
                process = self.run_review(repository)

                self.assertEqual(process.returncode, 0, process.stdout + process.stderr)
                self.assertIn(f"Review client: {client}", process.stdout)
                self.assert_full_review_roles(repository)
                self.assertIn("interface skipped", process.stdout)

    def test_reports_selected_client_when_reviewer_cannot_run(self) -> None:
        for client, other in (("claude", "codex"), ("codex", "claude")):
            for failure in ("missing", "authentication failed"):
                with self.subTest(client=client, failure=failure):
                    repository = HookRepository(
                        self, missing_tools=(client,) if failure == "missing" else ()
                    )
                    repository.environment["AGENT_REVIEW_CLIENT"] = client
                    repository.complete_tasks()
                    if failure != "missing":
                        repository.set_stub(client, {"exit_code": 1, "output": failure})

                    process = self.run_review(repository)

                    self.assertEqual(process.returncode, 1, process.stdout + process.stderr)
                    self.assertIn(f"Review client: {client}", process.stdout)
                    self.assertEqual(repository.calls(other), [])
                    if failure != "missing":
                        self.assertTrue(repository.reviewer_calls())
                        self.assertIn(failure, process.stdout)

    def test_manual_review_needs_a_finished_change_and_skips_nested_calls(self) -> None:
        repo = HookRepository(self)
        repo.submit_prompt("Implement widgets")
        for selection in ((), ("missing",)):
            process = self.run_review(repo, *selection)
            self.assertEqual(process.returncode, 2)
            self.assertIn("missing" if selection else CHANGE_NAME, process.stdout)

        repo.complete_tasks()
        snapshot = repo.root / ".git/agent-review-hooks/session-1.json"
        original = snapshot.read_bytes()
        repo.environment["AGENT_REVIEW_HOOK_ACTIVE"] = "1"
        process = self.run_review(repo)
        self.assertEqual(process.returncode, 0)
        self.assertIn("skipped", process.stdout)
        self.assertEqual(snapshot.read_bytes(), original)
        self.assertEqual(repo.calls(), [])
