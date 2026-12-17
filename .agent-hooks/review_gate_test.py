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
from dataclasses import replace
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

# The stub stands in for every external command: it takes its answer from <stubs>/<name>.json
# and records each call in <stubs>/calls, so a test sees the arguments, the working directory
# and the prompt. openspec answers by its first argument (openspec.json["status"]),
# npm by its script name (npm.json["build"]). sleep_seconds delays the answer.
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
    elif name == "npm":
        config = config.get(arguments[-1], {})

    if "by_role" in config:
        role = next((line[6:] for line in prompt.splitlines() if line.startswith("Role: ")), "")
        config = config["by_role"].get(role, {})

    if name == "codex" and any(argument.startswith('mcp_servers."') for argument in arguments):
        sys.stderr.write("invalid transport: CLI dotted keys preserve quote characters")
        sys.exit(1)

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
        (stubs_dir / (call_path.stem + ".ready")).touch()
        deadline = time.monotonic() + 5
        while len(list(stubs_dir.glob("*.ready"))) < reviewers:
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
    result = config.get("full_result" if is_full else "quick_result", result)
    if "## Code shape review" in prompt:
        result = config.get("code_shape_result", result)
    if name == "claude":
        sys.stdout.write(json.dumps({"structured_output": result}))
    elif name == "codex":
        answer_path = Path(arguments[arguments.index("--output-last-message") + 1])
        if not config.get("missing_answer"):
            answer_path.write_text(config.get("answer_text", json.dumps(result)))
        sys.stdout.write(config.get("progress", '{"ok": false, "reason": "misleading progress"}'))
    elif name == "openspec" and arguments[0] == "status":
        sys.stdout.write(config.get("output", json.dumps({"isPlanningComplete": True})))
    else:
        sys.stdout.write(config.get("output", ""))
    """
)
FAILING_HOOK_TEST = textwrap.dedent(
    """
    import unittest


    class SampleTest(unittest.TestCase):
        def test_reports_broken_gate(self):
            self.fail("gate returned block for an accepted turn")
    """
)


# The stub stands in for mise in the launcher tests: it records the subcommand, its arguments,
# the environment variable that forbids installs and its stdin to <stubs>/mise-calls.json, then
# answers from <stubs>/mise.json by subcommand (mise.json["ls"]). Like real mise, `ls --missing`
# prints nothing when every pinned version is installed, and `exec` runs even when one is missing.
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


def make_test_plan(*selection_lines: str, fence: str = "tests") -> str:
    selection = "".join(f"{line}\n" for line in selection_lines)
    return f"# Test plan\n\n## Impact\n\n## Not selected\n\n## Selection\n\n```{fence}\n{selection}```\n"


DEFAULT_TEST_PLAN = make_test_plan("suite review-hooks")


class HookRepository:
    # A missing tool or an isolated PATH takes the machine's PATH away, so a copy installed there
    # stays out of reach; only git is linked in.
    def __init__(
        self,
        test_case: unittest.TestCase,
        missing_tools: Sequence[str] = (),
        is_path_isolated: bool = False,
    ) -> None:
        temporary_dir = tempfile.TemporaryDirectory(prefix="review-gate-test-")
        test_case.addCleanup(temporary_dir.cleanup)
        base = Path(temporary_dir.name)

        self.review_client = getattr(test_case, "review_client", "claude")
        self.full_effort = "medium"
        self.quick_effort = "low"
        if hasattr(test_case, "review_client"):
            missing_tools = (*missing_tools, "claude" if self.review_client == "codex" else "codex")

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
            system_dir = base / "system-bin"
            system_dir.mkdir()
            git_path = shutil.which("git")
            assert git_path is not None
            (system_dir / "git").symlink_to(git_path)
            self.environment["PATH"] = f"{bin_dir}{os.pathsep}{system_dir}"
        else:
            self.environment["PATH"] = f"{bin_dir}{os.pathsep}{os.environ['PATH']}"

        self.environment["AGENT_REVIEW_CLIENT"] = self.review_client
        self.environment["CODEX_HOME"] = str(base / "codex-home")
        self.environment["REVIEW_GATE_STUBS"] = str(self.stubs_dir)
        self.environment["PYTHONDONTWRITEBYTECODE"] = "1"

        self.git("init", "--quiet")
        self.git("config", "user.email", "test@example.com")
        self.git("config", "user.name", "test")

        self.write("README.md", "test repository\n")
        self.write(
            "scripts/test_plan.py", (REPOSITORY_ROOT / "scripts" / "test_plan.py").read_text()
        )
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
        tasks: str = "- [ ] 1.1 Build\n- [ ] 1.2 Verify\n",
        test_plan: str | None = DEFAULT_TEST_PLAN,
    ) -> None:
        self.write_change(
            spec_names=spec_names, tasks=tasks, name=PROPOSAL_NAME, test_plan=test_plan
        )

    def complete_tasks(
        self, name: str = CHANGE_NAME, test_plan: str | None = DEFAULT_TEST_PLAN
    ) -> None:
        self.write(
            f"openspec/changes/{name}/tasks.md", "# Tasks\n\n- [x] 1.1 Build\n- [x] 1.2 Verify\n"
        )
        self.record_budget(["README.md"], name)
        test_plan_path = self.root / "openspec" / "changes" / name / "tests.md"
        if test_plan is None:
            test_plan_path.unlink(missing_ok=True)
        else:
            self.write(f"openspec/changes/{name}/tests.md", test_plan)

    def role_instructions(self, role: str) -> str:
        [prompt] = [
            call["prompt"]
            for call in self.reviewer_calls()
            if f"\nRole: {role}\n" in call["prompt"]
        ]
        return prompt.split(f"### Role: {role}\n", 1)[1].split("### Role:", 1)[0]

    def set_role_findings(self, **findings: list[Finding]) -> None:
        responses = {
            role: {"full_result": {"findings": issues}} for role, issues in findings.items()
        }
        self.set_stub(self.review_client, {"by_role": responses})

    def set_reviewer_result(self, result: Mapping[str, object]) -> None:
        if "ok" in result and "findings" in result:
            self.set_stub(
                self.review_client,
                {
                    "quick_result": {"ok": result["ok"], "reason": result["reason"]},
                    "full_result": {"findings": result["findings"]},
                },
            )
        else:
            self.set_stub(self.review_client, {"result": result})

    def set_reviewer_failure(self, output: str) -> None:
        self.set_stub(self.review_client, {"exit_code": 1, "output": output})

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
            [sys.executable, str(HOOK_PATH), action],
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

    # Runs the hook in this process, so a test can shrink the time limits.
    def stop_in_process(
        self,
        action: str,
        budget_seconds: float,
        reviewer_timeout_seconds: int,
    ) -> HookResponse:
        payload = {
            "hook_event_name": "Stop",
            "session_id": "session-1",
            "last_assistant_message": "Done.",
            "cwd": str(self.root),
        }
        full_review = review_gate.FULL_REVIEWS[action]
        shrunk_review = replace(
            full_review,
            reviewer=replace(full_review.reviewer, timeout_seconds=reviewer_timeout_seconds),
        )
        stdout = io.StringIO()

        with (
            mock.patch.dict(os.environ, self.environment, clear=True),
            mock.patch.dict(review_gate.FULL_REVIEWS, {action: shrunk_review}),
            mock.patch.object(review_gate, "FULL_REVIEW_BUDGET_SECONDS", budget_seconds),
            mock.patch.object(sys, "argv", ["review_gate.py", action]),
            mock.patch.object(sys, "stdin", io.StringIO(json.dumps(payload))),
            mock.patch.object(sys, "stdout", stdout),
        ):
            review_gate.main()

        return get_hook_response(json.loads(stdout.getvalue()))

    def submit_prompt(self, prompt: str, session_id: str = "session-1") -> None:
        self.run_hook(
            "snapshot",
            {"hook_event_name": "UserPromptSubmit", "session_id": session_id, "prompt": prompt},
        )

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


FIXED_ROLES = {
    "proposal": (
        "necessity",
        "architecture",
        "names",
        "proposal and design",
        "tasks",
        "tests",
        "test simplification",
    ),
    "implementation": (
        "architecture",
        "documentation and tasks",
        "tests",
        "test simplification",
        "simplification",
    ),
}


def reviewer_count(gate: str, *, specs: int = 1, has_interface: bool = False) -> int:
    return len(FIXED_ROLES[gate]) + specs + int(has_interface)


class FullReviewAssertions(unittest.TestCase):
    def assert_review_rule(self, instructions: str, *concepts: str) -> None:
        rules = instructions.casefold().split("\n- ")
        self.assertTrue(
            any(all(concept.casefold() in rule for concept in concepts) for rule in rules),
            f"No review rule connects {concepts}",
        )

    def assert_full_review_roles(self, repository: HookRepository, roles: list[str]) -> None:
        calls = repository.reviewer_calls()
        self.assertEqual(len(calls), len(roles))
        reduction = (HOOK_PATH.parent / "test-simplification-prompt.md").read_text().strip()
        for call in calls:
            self.assertEqual(call["name"], repository.review_client)
            self.assertEqual(call["effort_env"], repository.full_effort)
            prompt = call["prompt"]
            role = prompt.split("\nRole: ")[1].splitlines()[0].split(" `")[0]
            self.assertNotIn("In quick reviews of finished work", prompt)
            self.assert_review_rule(prompt, "safe retry", "low impact", "data loss")
            self.assertEqual(reduction in prompt, role == "test simplification")
            self.assertEqual(
                [line for line in prompt.splitlines() if line.startswith("### Role:")],
                [f"### Role: {role}"],
            )
        self.assertCountEqual(
            [
                line
                for call in calls
                for line in call["prompt"].splitlines()
                if line.startswith("Role:")
            ],
            roles,
        )

    def assert_asks_for_short_reply(self, reason: str) -> None:
        self.assertIn(
            "one short line about your fixes that names every rejected finding with the reason",
            reason,
        )
        self.assertIn("Do not write the summary for the user yet", reason)


class SummaryAssertions(unittest.TestCase):
    def assert_asks_for_summary_without_review(self, reason: str) -> None:
        self.assertIn("as if there had been no review", reason)
        self.assertIn("Leave out review rounds, findings and the fixes made for them.", reason)
        self.assertNotIn("each round", reason)

    def assert_accepts_change_and_asks_for_summary(self, response: HookResponse) -> None:
        self.assertEqual(response["decision"], "block")
        self.assertIn("Full implementation review accepted the change.", response["reason"])
        self.assertIn(
            "the automatic review passed and accepted the change in its current state",
            response["reason"],
        )
        self.assertIn("End with a short list of what the review made you fix", response["reason"])


class SessionStartTest(unittest.TestCase):
    def test_tells_agent_to_load_communication_skill_on_start_and_compaction(self) -> None:
        for client in ("codex", "claude"):
            for source in ("startup", "compact"):
                with self.subTest(client=client, source=source):
                    repository = HookRepository(self)
                    repository.environment["AGENT_REVIEW_CLIENT"] = client
                    response = repository.run_hook(
                        "session-start",
                        {
                            "hook_event_name": "SessionStart",
                            "session_id": "session-1",
                            "source": source,
                        },
                    )
                    self.assertIn(
                        ".agents/skills/humanizer/SKILL.md",
                        response["hookSpecificOutput"]["additionalContext"],
                    )


class ReviewClientSelectionTest(unittest.TestCase):
    def test_resolves_client_through_session_start_and_snapshot(self) -> None:
        for action in ("session-start", "snapshot"):
            for inherited, explicit, is_valid in (
                (None, None, False),
                ("invalid", None, False),
                ("claude", None, True),
                ("codex", None, True),
                ("invalid", "codex", True),
                ("codex", "claude", True),
                ("claude", "invalid", False),
            ):
                with self.subTest(action=action, inherited=inherited, explicit=explicit):
                    repository = HookRepository(self)
                    repository.environment.pop("AGENT_REVIEW_CLIENT", None)
                    if inherited is not None:
                        repository.environment["AGENT_REVIEW_CLIENT"] = inherited

                    arguments = [sys.executable, str(HOOK_PATH), action]
                    if explicit is not None:
                        arguments.extend(["--client", explicit])

                    process = subprocess.run(
                        arguments,
                        cwd=repository.root,
                        env=repository.environment,
                        input=json.dumps({"session_id": "selection"}),
                        text=True,
                        capture_output=True,
                    )

                    self.assertEqual(process.returncode, 0 if is_valid else 2, process.stderr)
                    if not is_valid:
                        self.assertIn("--client codex or --client claude", process.stderr)
                    self.assertEqual(repository.reviewer_calls(), [])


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
    ) -> HookResponse:
        self.assertEqual(process.returncode, 0)
        response = get_hook_response(json.loads(process.stdout))
        self.assertIs(response["continue"], False)
        for fragment in fragments:
            self.assertIn(fragment, response["stopReason"])
            self.assertIn(fragment, response["systemMessage"])
        return response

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
        [missing_check] = launcher.mise_calls("ls")
        self.assertEqual(
            missing_check["arguments"],
            [
                "-C",
                root,
                "ls",
                "--current",
                "--missing",
                "--no-truncate",
                "python",
                "npm:@fission-ai/openspec",
            ],
        )
        [call] = launcher.mise_calls("exec")
        self.assertEqual(
            call["arguments"], ["-C", root, "exec", "--", "python3", str(HOOK_PATH), "code-shape"]
        )
        self.assertEqual(call["exec_auto_install"], "false")
        self.assertEqual(call["stdin"], payload)

    def test_stops_agent_without_running_hook_when_pinned_version_is_missing(self) -> None:
        launcher = Launcher(self)
        launcher.install_mise(launcher.bin_dir)
        launcher.set_mise_answer("ls", stdout=f"{MISSING_OPENSPEC_LINE}\n")

        process = launcher.run("proposal")

        self.assert_stops_agent(
            process, "not installed", MISSING_OPENSPEC_LINE, "mise install", "mise run doctor"
        )
        self.assertEqual(launcher.mise_calls("exec"), [])

    def test_stops_agent_without_running_hook_when_missing_tools_check_fails(self) -> None:
        launcher = Launcher(self)
        launcher.install_mise(launcher.bin_dir)
        launcher.set_mise_answer(
            "ls", stdout="", stderr="mise ERROR Config file mise.toml is not trusted\n", exit_code=1
        )

        process = launcher.run("diff")

        self.assert_stops_agent(
            process, "mise exited with code 1", "is not trusted", "mise run doctor"
        )
        self.assertEqual(launcher.mise_calls("exec"), [])

    def test_stops_agent_when_version_manager_is_missing(self) -> None:
        launcher = Launcher(self)

        process = launcher.run("diff")

        self.assert_stops_agent(
            process,
            "could not find the version manager mise",
            "Install mise first.",
            "mise run doctor",
        )

    def test_stops_agent_with_action_and_exit_code_when_hook_crashes(self) -> None:
        launcher = Launcher(self)
        launcher.install_mise(launcher.bin_dir)
        launcher.set_mise_answer("exec", stdout="", stderr="Traceback: KeyError\n", exit_code=3)

        process = launcher.run("implementation")

        self.assert_stops_agent(process, "`implementation`", "exit code 3", "mise run doctor")

    def test_keeps_stop_message_valid_json_when_error_output_has_quotes_and_control_characters(
        self,
    ) -> None:
        launcher = Launcher(self)
        launcher.install_mise(launcher.bin_dir)
        launcher.set_mise_answer(
            "exec", stdout="", stderr='KeyError: "baseline"\\ \t\x1b[31m\r\n', exit_code=1
        )

        process = launcher.run("diff")

        response = self.assert_stops_agent(process)
        self.assertIn('KeyError: "baseline"\\', response["stopReason"])

    def test_doctor_exits_with_code_of_environment_check(self) -> None:
        launcher = Launcher(self)
        launcher.install_mise(launcher.bin_dir)
        launcher.set_mise_answer("exec", stdout="openspec: not found\n", exit_code=1)

        process = launcher.run("doctor")

        self.assertEqual(process.returncode, 1)
        self.assertEqual(process.stdout, "openspec: not found\n")
        [call] = launcher.mise_calls("exec")
        self.assertEqual(call["arguments"][-2:], [str(HOOK_PATH), "doctor"])

    def test_doctor_exits_with_code_1_when_pinned_version_is_missing(self) -> None:
        launcher = Launcher(self)
        launcher.install_mise(launcher.bin_dir)
        launcher.set_mise_answer("ls", stdout=f"{MISSING_OPENSPEC_LINE}\n")

        process = launcher.run("doctor")

        self.assertEqual(process.returncode, 1)
        self.assertIn(MISSING_OPENSPEC_LINE, process.stderr)
        self.assertEqual(launcher.mise_calls("exec"), [])

    def test_review_passes_change_and_exits_with_code_of_manual_review(self) -> None:
        launcher = Launcher(self)
        launcher.install_mise(launcher.bin_dir)
        launcher.set_mise_answer(
            "exec", stdout="Result: the review did not accept the change.\n", exit_code=1
        )

        process = launcher.run("review", "add-widgets")

        self.assertEqual(process.returncode, 1)
        self.assertEqual(process.stdout, "Result: the review did not accept the change.\n")
        [call] = launcher.mise_calls("exec")
        self.assertEqual(call["arguments"][-3:], [str(HOOK_PATH), "review", "add-widgets"])

    def test_review_exits_with_code_1_when_version_manager_is_missing(self) -> None:
        launcher = Launcher(self)

        process = launcher.run("review")

        self.assertEqual(process.returncode, 1)
        self.assertIn("could not find the version manager mise", process.stderr)

    def test_doctor_exits_with_code_1_when_version_manager_is_missing(self) -> None:
        launcher = Launcher(self)

        process = launcher.run("doctor")

        self.assertEqual(process.returncode, 1)
        self.assertIn("could not find the version manager mise", process.stderr)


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


class DoctorTest(unittest.TestCase):
    def test_reports_path_of_every_tool_and_exits_with_code_0(self) -> None:
        repository = HookRepository(self, is_path_isolated=True)
        bin_dir = repository.root.parent / "bin"

        process = repository.run_doctor()

        self.assertEqual(process.returncode, 0, process.stdout)
        self.assertEqual(
            process.stdout.splitlines(),
            [
                "Review client: claude",
                f"python: {sys.executable}",
                f"git: {repository.root.parent / 'system-bin' / 'git'}",
                f"openspec: {bin_dir / 'openspec'}",
                f"claude: {bin_dir / 'claude'}",
            ],
        )

    def test_reports_missing_reviewer_cli_and_exits_with_nonzero_code(self) -> None:
        repository = HookRepository(self, missing_tools=("claude",))

        process = repository.run_doctor()

        self.assertNotEqual(process.returncode, 0)
        self.assertIn("claude: not found", process.stdout.splitlines())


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
        self.assertIn("child.wait()", failure)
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
        self.assertIn("End of output:\n(no output)", failure)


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

    def test_matches_actions_timeouts_and_status_messages_when_both_clients_finish_turns(
        self,
    ) -> None:
        self.assertEqual(set(self.codex_hooks), {"SessionStart", "UserPromptSubmit", "Stop"})
        for event in self.codex_hooks:
            claude_hooks = self.get_hooks(self.claude_hooks, event)
            codex_hooks = self.get_hooks(self.codex_hooks, event)

            self.assertEqual(
                [shlex.split(hook["command"])[-3] for hook in claude_hooks],
                [shlex.split(hook["command"])[-3] for hook in codex_hooks],
                event,
            )

            for claude_hook, codex_hook in zip(claude_hooks, codex_hooks, strict=True):
                action = shlex.split(claude_hook["command"])[-3]
                with self.subTest(event=event, action=action):
                    self.assertEqual(
                        codex_hook["command"],
                        f'"$(git rev-parse --show-toplevel)/.agent-hooks/run.sh" {action} --client codex',
                    )
                    self.assertEqual(
                        {key: value for key, value in claude_hook.items() if key != "command"},
                        {key: value for key, value in codex_hook.items() if key != "command"},
                    )

    def test_intercepts_plans_only_when_client_is_claude_code(self) -> None:
        [plan_group] = self.claude_hooks["PreToolUse"]
        self.assertEqual(plan_group["matcher"], "ExitPlanMode")
        self.assertEqual(
            [shlex.split(hook["command"])[-3] for hook in plan_group["hooks"]],
            ["plan", "necessity", "architecture"],
        )
        self.assertNotIn("PreToolUse", self.codex_hooks)
        self.assertNotIn(
            "plan",
            [shlex.split(hook["command"])[-3] for hook in self.get_hooks(self.codex_hooks, "Stop")],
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

    def create_repository(self) -> HookRepository:
        return create_configured_repository(self)

    def run_client_hook(
        self,
        repository: HookRepository,
        action: str,
        payload: dict[str, object],
        client: str = "codex",
        event_override: str | None = None,
    ) -> HookResponse | None:
        event = event_override or {
            "session-start": "SessionStart",
            "snapshot": "UserPromptSubmit",
        }.get(action, "Stop")
        configuration = self.codex_hooks if client == "codex" else self.claude_hooks
        hook = next(
            hook
            for hook in self.get_hooks(configuration, event)
            if hook["command"].endswith(f" {action} --client {client}")
        )

        repository.environment["CLAUDE_PROJECT_DIR"] = str(repository.root)
        subdirectory = repository.root / "nested folder"
        subdirectory.mkdir(exist_ok=True)

        process = subprocess.run(
            ["bash", "-c", hook["command"]],
            cwd=subdirectory,
            env=repository.environment,
            input=json.dumps(
                {
                    "hook_event_name": event,
                    "session_id": "codex-session",
                    "cwd": str(subdirectory),
                    **payload,
                }
            ),
            text=True,
            capture_output=True,
            check=True,
        )

        return get_hook_response(json.loads(process.stdout)) if process.stdout.strip() else None

    def test_runs_every_tracked_hook_from_nested_directory_with_inherited_other_client(
        self,
    ) -> None:
        for client, configuration in (("codex", self.codex_hooks), ("claude", self.claude_hooks)):
            repository = self.create_repository()
            repository.environment["AGENT_REVIEW_CLIENT"] = (
                "claude" if client == "codex" else "codex"
            )
            for event in ("SessionStart", "UserPromptSubmit", "Stop", "PreToolUse"):
                for hook in self.get_hooks(configuration, event):
                    action = shlex.split(hook["command"])[-3]
                    with self.subTest(client=client, event=event, action=action):
                        response = self.run_client_hook(
                            repository,
                            action,
                            {
                                "prompt": "Read the repository",
                                "tool_input": {"plan": "Inspect the repository"},
                            },
                            client,
                            event,
                        )
                        if action == "session-start":
                            assert response is not None
                            self.assertIn(
                                ".agents/skills/humanizer/SKILL.md",
                                response["hookSpecificOutput"]["additionalContext"],
                            )
                        elif action == "snapshot":
                            self.assertIsNone(response)
                        else:
                            self.assertEqual(response, {})

            self.assertTrue(
                (repository.root / ".git/agent-review-hooks/codex-session.json").is_file()
            )

    def test_runs_codex_reviewers_with_required_profile_when_codex_finishes_changes(self) -> None:
        for gate, effort, count in (
            ("diff", "low", 1),
            ("implementation", "medium", reviewer_count("implementation")),
        ):
            with self.subTest(gate=gate):
                repository = self.create_repository()
                self.run_client_hook(
                    repository, "snapshot", {"prompt": "Continue implementing widgets"}
                )
                repository.write("src/widgets.py", "WIDGETS = []\n")
                if gate == "implementation":
                    repository.complete_tasks()

                response = self.run_client_hook(
                    repository, gate, {"last_assistant_message": "Done."}
                )

                if gate == "implementation":
                    assert response is not None
                    self.assertIn(
                        "Full implementation review accepted the change.", response["reason"]
                    )
                else:
                    self.assertEqual(response, {})
                reviewer_calls = repository.reviewer_calls()
                self.assertEqual(len(reviewer_calls), count)
                for reviewer_call in reviewer_calls:
                    self.assertEqual(reviewer_call["name"], "codex")
                    arguments = reviewer_call["arguments"]
                    self.assertEqual(arguments[arguments.index("--model") + 1], "gpt-6.3-astra")
                    self.assertIn(f'model_reasoning_effort="{effort}"', arguments)

    def test_preserves_user_request_baseline_when_codex_submits_automatic_review_continuation(
        self,
    ) -> None:
        repository = self.create_repository()
        repository.write("existing.md", "Existing user edit\n")
        self.run_client_hook(repository, "snapshot", {"prompt": "Add widgets"})

        request_path = repository.root / ".git/agent-review-hooks/codex-session.json"
        original_request = json.loads(request_path.read_text())

        repository.write("src/widgets.py", "WIDGETS = []\n")
        self.run_client_hook(
            repository,
            "snapshot",
            {"prompt": f"{review_gate.AUTOMATIC_REVIEW_PREFIX} Fix the widgets"},
        )

        self.assertEqual(json.loads(request_path.read_text()), original_request)
        response = self.run_client_hook(repository, "diff", {"last_assistant_message": "Fixed."})

        self.assertEqual(response, {})
        [reviewer_call] = repository.reviewer_calls()
        self.assertIn("src/widgets.py", reviewer_call["prompt"])
        self.assertIn("Add widgets", reviewer_call["prompt"])


class FullReviewBudgetTest(unittest.TestCase):
    def get_hook_timeouts(self, gate: str, config_path: str) -> list[int]:
        config = json.loads((HOOK_PATH.parent.parent / config_path).read_text())
        return [
            hook["timeout"]
            for groups in config["hooks"].values()
            for group in groups
            for hook in group["hooks"]
            if shlex.split(hook["command"])[-3] == gate
        ]

    def test_budget_fits_validation_and_parallel_review(self) -> None:
        for full_review in review_gate.FULL_REVIEWS.values():
            self.assertGreaterEqual(
                review_gate.FULL_REVIEW_BUDGET_SECONDS,
                review_gate.CHECKS_TOTAL_TIMEOUT_SECONDS + full_review.reviewer.timeout_seconds,
            )

    def test_budget_ends_before_full_review_hook_timeouts(self) -> None:
        for config_path in (".claude/settings.json", ".codex/hooks.json"):
            for gate in review_gate.FULL_REVIEWS:
                with self.subTest(configuration=config_path, gate=gate):
                    [timeout_seconds] = self.get_hook_timeouts(gate, config_path)
                    self.assertLess(review_gate.FULL_REVIEW_BUDGET_SECONDS, timeout_seconds, gate)


class TestPlanCheckTest(unittest.TestCase):
    def setUp(self) -> None:
        temporary_dir = tempfile.TemporaryDirectory(prefix="review-gate-test-plan-test-")
        self.addCleanup(temporary_dir.cleanup)
        self.change_dir = Path(temporary_dir.name) / CHANGE_NAME
        self.change_dir.mkdir()

    def check(self, test_plan: str) -> list[review_gate.TestPlanSelector]:
        (self.change_dir / "tests.md").write_text(test_plan)
        return review_gate.get_checked_test_plan_selectors(REPOSITORY_ROOT, self.change_dir)

    def assert_rejected(self, test_plan: str | None, reason: str) -> None:
        with self.assertRaises(review_gate.TestPlanError) as context:
            if test_plan is None:
                review_gate.get_checked_test_plan_selectors(REPOSITORY_ROOT, self.change_dir)
            else:
                self.check(test_plan)
        message = str(context.exception)
        self.assertIn(f"The test plan of `{CHANGE_NAME}` is not valid", message)
        self.assertIn(reason, message)
        self.assertIn("Allowed selectors", message)

    def test_returns_accepted_selectors_and_nothing_for_none(self) -> None:
        selectors = self.check(
            make_test_plan(
                "backend ./internal/modules/notifiers/...",
                "frontend src/features/edit-notifier -t 'shows the error'",
                "suite e2e-browser",
            )
        )

        self.assertEqual(
            selectors,
            [
                ("backend", "./internal/modules/notifiers/...", ""),
                ("frontend", "src/features/edit-notifier", "shows the error"),
                ("suite", "e2e-browser"),
            ],
        )
        self.assertEqual(self.check(make_test_plan("none")), [])

    def test_rejects_a_missing_plan(self) -> None:
        self.assert_rejected(None, "the change has no test plan")

    def test_rejects_a_selection_of_the_whole_test_set(self) -> None:
        self.assert_rejected(make_test_plan("backend ./..."), "selects the whole test set")

    def test_rejects_commands_without_running_them(self) -> None:
        marker = self.change_dir / "ran"
        self.assert_rejected(make_test_plan(f"mise run test && touch {marker}"), "never commands")
        self.assertFalse(marker.exists())

    def test_rejects_a_selection_fenced_as_shell(self) -> None:
        self.assert_rejected(make_test_plan("suite scripts", fence="sh"), "has no selection")


class PlanGateTest(unittest.TestCase):
    def exit_plan_mode(self, repository: HookRepository, gate: str, plan: str) -> HookResponse:
        payload = {
            "hook_event_name": "PreToolUse",
            "session_id": "session-1",
            "tool_name": "ExitPlanMode",
            "tool_input": {"plan": plan},
        }
        return repository.run_hook(gate, payload)

    def test_allows_plan_when_reviewer_approves(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Plan the widgets")

        response = self.exit_plan_mode(repository, "plan", "# Plan\n\nAdd widgets.\n")

        self.assertEqual(response, {})
        [call] = repository.reviewer_calls()
        self.assertIn("## Plan review", call["prompt"])
        self.assertIn("Add widgets.", call["prompt"])
        self.assertIn("safe retry", call["prompt"])

    def test_returns_plan_for_disclosure_of_a_simpler_option_with_a_tradeoff(self) -> None:
        repository = HookRepository(self)
        tradeoff = "Offer manual exports as a simpler option that gives up automatic delivery."
        repository.set_reviewer_result({"ok": False, "reason": tradeoff})
        repository.submit_prompt("Plan the widgets")

        response = self.exit_plan_mode(repository, "necessity", "# Plan\n")

        output = response["hookSpecificOutput"]
        self.assertEqual(output["permissionDecision"], "deny")
        self.assertIn(tradeoff, output["permissionDecisionReason"])
        self.assertIn("Revise the plan and show it again", output["permissionDecisionReason"])
        [call] = repository.reviewer_calls()
        self.assertIn("In finished-work reviews", call["prompt"])
        self.assertIn(
            "In quick reviews of finished work, include any advisory observations", call["prompt"]
        )
        self.assertIn("what is lost with it", call["prompt"])

    def test_denies_exit_plan_mode_without_plan_text(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Plan the widgets")

        response = self.exit_plan_mode(repository, "architecture", "")

        self.assertEqual(response["hookSpecificOutput"]["permissionDecision"], "deny")
        self.assertEqual(repository.reviewer_calls(), [])


class StopReviewLimitTest(unittest.TestCase):
    def test_resets_stall_count_when_the_number_of_blockers_drops(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            gate_path = Path(directory) / "implementation.json"
            for unresolved in (2, 2, 1, 1):
                progress = review_gate.ReviewProgress(unresolved)
                self.assertEqual(review_gate.record_stop_block(gate_path, progress, 15), "")

            stop_reason = review_gate.record_stop_block(
                gate_path, review_gate.ReviewProgress(1), 15
            )

        self.assertIn("after 2 repeats without progress", stop_reason)


class DiffGateTest(unittest.TestCase):
    def test_accepts_turn_when_reviewer_approves(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Add a widget")
        repository.write("src/widgets.py", "WIDGETS = []\n")

        response = repository.stop("diff")

        self.assertEqual(response, {})
        self.assertEqual(len(repository.reviewer_calls()), 1)

    def test_blocks_turn_with_reviewer_reason_when_reviewer_rejects(self) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result({"ok": False, "reason": "No test for an empty list."})
        repository.submit_prompt("Add a widget")
        repository.write("src/widgets.py", "WIDGETS = []\n")

        response = repository.stop("diff")

        self.assertEqual(response["decision"], "block")
        self.assertIn("No test for an empty list.", response["reason"])
        self.assertIn(
            "a summary of the final state, without retelling this review", response["reason"]
        )
        self.assertNotIn("Fix the result", response["reason"])

    def test_diff_reviewer_prompt_checks_agent_instructions(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Fix the docs")
        repository.write("AGENTS.md", "# AGENTS.md\n")

        repository.stop("diff")

        [call] = repository.reviewer_calls()
        self.assertIn("Check edits to agent instructions per the same section.", call["prompt"])
        self.assertIn("safe retry", call["prompt"])

    def test_reviewer_prompt_leaves_out_generated_files_and_user_api_contract(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Add a widget operation")
        repository.write("backend/api/openapi.yaml", "openapi: 3.0.3\n")
        repository.write("backend/internal/lib/apiclient/client.gen.go", "package apiclient\n")
        repository.write("backend/internal/modules/widgets/service.go", "package widgets\n")

        repository.stop("diff")

        [call] = repository.reviewer_calls()
        self.assertIn("- backend/internal/modules/widgets/service.go", call["prompt"])
        self.assertNotIn("- backend/api/openapi.yaml", call["prompt"])
        self.assertNotIn("- backend/internal/lib/apiclient/client.gen.go", call["prompt"])
        self.assertIn(
            "Run `git diff` with `-- . ':(exclude,glob)**/*.gen.*' ':(exclude)backend/api/openapi.yaml'`.",
            call["prompt"],
        )

    def test_reviewer_prompt_maps_paths_to_module_docs(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Add a widget")
        repository.write("src/widgets.py", "WIDGETS = []\n")

        repository.stop("diff")

        [call] = repository.reviewer_calls()
        self.assertNotIn("| `agent/**` |", call["prompt"])
        self.assertIn("| `backend/**` | `backend/AGENTS.md` |", call["prompt"])

    def test_runs_selected_quick_profile(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Add a widget")
        repository.write("src/widgets.py", "WIDGETS = []\n")

        repository.stop("diff")

        [call] = repository.reviewer_calls()
        self.assertEqual(call["name"], repository.review_client)
        self.assertEqual(get_effort(call), repository.quick_effort)
        self.assertEqual(call["effort_env"], repository.quick_effort)

    def test_stops_agent_after_revision_limit(self) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result({"ok": False, "reason": "No test for an empty list."})
        repository.submit_prompt("Add a widget")

        responses = []
        for attempt in range(review_gate.MAX_STALLED_REPEATS + 1):
            repository.write("src/widgets.py", f"WIDGETS = [{attempt}]\n")
            responses.append(repository.stop("diff"))

        self.assertEqual(
            [response.get("decision") for response in responses[:-1]],
            ["block"] * review_gate.MAX_STALLED_REPEATS,
        )
        self.assertIs(responses[-1]["continue"], False)


class ArchitectureGateTest(unittest.TestCase):
    def test_architecture_prompt_reads_authoritative_frontend_architecture(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Improve a screen")
        repository.write("frontend/src/pages/Settings.tsx", "export {};\n")

        repository.stop("architecture")

        [call] = repository.reviewer_calls()
        self.assertIn('`docs/architecture.md`: "Frontend"', call["prompt"])
        self.assertIn("`frontend/AGENTS.md`: the applicable frontend conventions", call["prompt"])

    def test_architecture_prompt_checks_http_contract_against_api_design_skill(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Add a widget")
        repository.write("src/widgets.py", "WIDGETS = []\n")

        repository.stop("architecture")

        [call] = repository.reviewer_calls()
        self.assertIn(
            "When a plan adds or changes an HTTP operation, or a finished change edits `backend/api/agent.yaml`, "
            "also read `.agents/skills/api-design/SKILL.md` and check the operation or the edit against it.",
            call["prompt"],
        )

    def test_architecture_prompt_leaves_split_inside_package_to_code_shape_check(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Add a widget")
        repository.write("src/widgets.py", "WIDGETS = []\n")

        repository.stop("architecture")

        [call] = repository.reviewer_calls()
        self.assertIn(
            "leave the split of code into files and functions inside a package to the code-shape check.",
            call["prompt"],
        )


class FullReviewSchemaTest(unittest.TestCase):
    def test_reviewer_schemas_allow_exactly_the_categories_of_their_full_review(self) -> None:
        for full_review in (review_gate.IMPLEMENTATION_REVIEW, review_gate.PROPOSAL_REVIEW):
            with self.subTest(full_review.gate):
                schema = json.loads(full_review.reviewer.schema_path.read_text())
                category_enum = schema["properties"]["findings"]["items"]["properties"]["category"][
                    "enum"
                ]
                self.assertEqual(tuple(category_enum), full_review.categories)


class CodeShapeGateTest(unittest.TestCase):
    def test_runs_reviewer_when_turn_changes_backend_go_file(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Add a widget")
        repository.write("backend/internal/features/widgets/service.go", "package widgets\n")

        response = repository.stop("code-shape")

        self.assertEqual(response, {})
        [call] = repository.reviewer_calls()
        self.assertIn("## Code shape review", call["prompt"])

    def test_skips_reviewer_when_turn_changes_only_generated_code(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Regenerate the API")
        repository.write(
            "backend/internal/modules/widgets/internal/httpapi/api.gen.go", "package httpapi\n"
        )
        repository.write("frontend/src/shared/api/schema.gen.ts", "export {};\n")

        response = repository.stop("code-shape")

        self.assertEqual(response, {})
        self.assertEqual(repository.reviewer_calls(), [])

    def test_runs_reviewer_when_turn_changes_agent_go_file(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Add a heartbeat field")
        repository.write("backend/internal/agent/heartbeat/heartbeat.go", "package heartbeat\n")

        repository.stop("code-shape")

        self.assertEqual(len(repository.reviewer_calls()), 1)

    def test_runs_reviewer_when_turn_changes_frontend_tsx_file(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Add a widget")
        repository.write("frontend/src/pages/widgets/ui/WidgetsPage.tsx", "export {};\n")

        repository.stop("code-shape")

        self.assertEqual(len(repository.reviewer_calls()), 1)

    def test_blocks_browser_test_changes_when_code_shape_fails(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Add a browser fixture")
        repository.write("frontend/browser/HttpFixture.ts", "export class HttpFixture {}\n")
        repository.set_reviewer_result({"ok": False, "reason": "Split the fixture."})

        self.assertEqual(repository.stop("code-shape").get("decision"), "block")

    def test_runs_reviewer_when_turn_changes_website_tsx_file(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Add a page")
        repository.write("website/app/[lang]/pricing/page.tsx", "export {};\n")

        repository.stop("code-shape")

        self.assertEqual(len(repository.reviewer_calls()), 1)

    def test_blocks_missing_blank_line_until_the_script_is_fixed(self) -> None:
        repository = HookRepository(self)
        path = "desktop/scripts/prepare.mjs"
        reason = f"{path}:2: Separate archive verification from staging with a blank line."
        repository.write("backend/other.go", "package other\n")
        repository.submit_prompt("Prepare the Desktop distribution")
        repository.write("desktop/README.md", "# Packaging\n")
        repository.write(path, "verifyArchive()\ncreateStage()\n")
        repository.set_reviewer_result({"ok": False, "reason": reason})

        response = repository.stop("code-shape")

        self.assertEqual(response.get("decision"), "block")
        self.assertIn(reason, response["reason"])
        [call] = repository.reviewer_calls()
        self.assertIn("`ok: false`", call["prompt"].split("## Code shape review")[1])
        changed_paths = call["prompt"].split("Currently changed paths:\n", 1)[1]
        self.assertEqual(changed_paths.strip(), f"- {path}")

        repository.write(path, "verifyArchive()\n\ncreateStage()\n")
        repository.set_reviewer_result({"ok": True, "reason": ""})

        self.assertEqual(repository.stop("code-shape"), {})
        self.assertEqual(len(repository.reviewer_calls()), 2)

    def test_skips_turn_that_changes_only_markdown(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Fix the docs")
        repository.write("backend/AGENTS.md", "# AGENTS.md\n")

        response = repository.stop("code-shape")

        self.assertEqual(response, {})
        self.assertEqual(repository.reviewer_calls(), [])

    def test_skips_turn_that_changes_only_frontend_config(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Bump Vite")
        repository.write("frontend/vite.config.ts", "export default {};\n")

        repository.stop("code-shape")

        self.assertEqual(repository.reviewer_calls(), [])

    def test_skips_markdown_turn_when_go_file_was_changed_before_request(self) -> None:
        repository = HookRepository(self)
        repository.write("backend/internal/features/widgets/service.go", "package widgets\n")
        repository.submit_prompt("Fix the docs")
        repository.write("backend/AGENTS.md", "# AGENTS.md\n")

        repository.stop("code-shape")

        self.assertEqual(repository.reviewer_calls(), [])

    def test_skips_turn_that_changes_only_ready_proposal(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec")
        repository.write_proposal()

        response = repository.stop("code-shape")

        self.assertEqual(response, {})
        self.assertEqual(repository.reviewer_calls(), [])

    def test_runs_selected_quick_profile(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Add a widget")
        repository.write("backend/internal/features/widgets/service.go", "package widgets\n")

        repository.stop("code-shape")

        [call] = repository.reviewer_calls()
        self.assertEqual(call["name"], repository.review_client)
        self.assertEqual(get_effort(call), repository.quick_effort)

    def test_prompt_holds_code_to_logical_units_rule_and_reads_created_files_in_full(self) -> None:
        prompt = self.get_finished_turn_prompt()

        self.assertIn('"Code is split into logical units"', prompt)
        self.assertIn("Read every source file the turn created in full", prompt)

    def test_prompt_flags_new_units_that_mix_concepts(
        self,
    ) -> None:
        prompt = self.get_finished_turn_prompt()

        self.assertIn(
            "Flag a new file or a new function that holds more than one concept, "
            "and a concept the turn added to an existing file that holds a different one.",
            prompt,
        )

    def test_prompt_leaves_placement_across_packages_to_architecture_check(self) -> None:
        prompt = self.get_finished_turn_prompt()

        self.assertIn(
            "Do not judge which package, module, layer or role a unit belongs to; the architecture check does that.",
            prompt,
        )

    def test_prompt_accepts_additions_to_files_whose_content_architecture_fixes(self) -> None:
        prompt = self.get_finished_turn_prompt()

        self.assertIn(
            "an event or a contract type in `module.go`, an error in `errors.go`, "
            "an enum next to its entity, a method in its role file.",
            prompt,
        )

    def test_prompt_does_not_judge_concepts_mixed_before_turn(self) -> None:
        prompt = self.get_finished_turn_prompt()

        self.assertIn(
            "Do not judge concepts that were already mixed in a file before the turn.", prompt
        )

    def test_prompt_treats_comment_that_restates_code_as_naming_problem(self) -> None:
        prompt = self.get_finished_turn_prompt()

        self.assertIn("A comment that restates what the code does is a naming problem", prompt)

    def get_finished_turn_prompt(self) -> str:
        repository = HookRepository(self)
        repository.submit_prompt("Add a widget")
        repository.write("backend/internal/features/widgets/service.go", "package widgets\n")

        repository.stop("code-shape")

        [call] = repository.reviewer_calls()
        return call["prompt"]


class ImplementationGateStartTest(SummaryAssertions, unittest.TestCase):
    def test_runs_full_review_when_agent_completes_last_task(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.complete_tasks()

        response = repository.stop("implementation")

        self.assert_accepts_change_and_asks_for_summary(response)
        self.assertEqual(len(repository.reviewer_calls()), reviewer_count("implementation"))

    def test_skips_review_when_tasks_remain_unchecked(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.write("src/widgets.py", "WIDGETS = []\n")

        response = repository.stop("implementation")

        self.assertEqual(response, {})
        self.assertEqual(repository.calls(), [])

    def test_skips_review_when_workspace_is_unchanged_during_turn(self) -> None:
        repository = HookRepository(self)
        repository.complete_tasks()
        repository.submit_prompt("What is left?")

        response = repository.stop("implementation")

        self.assertEqual(response, {})
        self.assertEqual(repository.calls(), [])

    def test_skips_review_in_new_session_when_workspace_matches_accepted_state(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue", session_id="first")
        repository.submit_prompt("Look at the tasks", session_id="second")
        repository.complete_tasks()
        repository.stop("implementation", session_id="first")
        repository.clear_calls()

        response = repository.stop("implementation", session_id="second")

        self.assertEqual(response, {})
        self.assertEqual(repository.calls(), [])

    def test_runs_review_again_when_files_change_after_accepted_review(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.complete_tasks()
        repository.stop("implementation")
        repository.clear_calls()
        repository.submit_prompt("Rename it")
        repository.write("src/widgets.py", "WIDGETS = ()\n")

        repository.stop("implementation")

        self.assertEqual(len(repository.reviewer_calls()), reviewer_count("implementation"))

    def test_skips_review_when_prompt_has_openspec_planning_command(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("/opsx:propose add widgets")
        repository.complete_tasks()

        response = repository.stop("implementation")

        self.assertEqual(response, {})
        self.assertEqual(repository.calls(), [])

    def test_skips_archived_changes(self) -> None:
        repository = HookRepository(self)
        repository.git("rm", "-r", "--quiet", f"openspec/changes/{CHANGE_NAME}")
        repository.git("commit", "--quiet", "-m", "archive")
        repository.submit_prompt("Archive it")
        repository.write_change(
            spec_names=("widgets",),
            tasks="- [x] 1.1 Build\n",
            name=f"archive/2026-10-01-{CHANGE_NAME}",
        )

        response = repository.stop("implementation")

        self.assertEqual(response, {})
        self.assertEqual(repository.calls(), [])

    def test_returns_empty_response_without_payload(self) -> None:
        repository = HookRepository(self)

        process = subprocess.run(
            [sys.executable, str(HOOK_PATH), "implementation"],
            cwd=repository.root,
            env=repository.environment,
            input="",
            text=True,
            capture_output=True,
        )

        self.assertEqual(process.returncode, 0)
        self.assertEqual(json.loads(process.stdout), {})


class ImplementationGateChecksTest(FullReviewAssertions, SummaryAssertions, unittest.TestCase):
    def test_runs_no_verification_commands_when_implementation_review_starts(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.write("backend/internal/features/widgets/service.go", "package widgets\n")
        repository.set_stub("golangci-lint", {"exit_code": 1, "output": "must not run"})
        repository.complete_tasks(
            test_plan=make_test_plan("backend ./internal/features/widgets", "suite browser-ui")
        )

        response = repository.stop("implementation")

        self.assert_accepts_change_and_asks_for_summary(response)
        self.assertEqual(repository.check_calls(), [])
        self.assertEqual(len(repository.reviewer_calls()), reviewer_count("implementation"))

    def test_starts_reviewers_without_checks_when_the_plan_selects_nothing(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.write("frontend/src/pages/widgets/ui/WidgetsPage.tsx", "export {};\n")
        repository.complete_tasks(test_plan=make_test_plan("none"))

        response = repository.stop("implementation")

        self.assert_accepts_change_and_asks_for_summary(response)
        self.assertEqual(repository.check_calls(), [])
        self.assertEqual(
            len(repository.reviewer_calls()), reviewer_count("implementation", has_interface=True)
        )

    def test_runs_no_selected_test_when_two_changes_select_the_same_suite(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.complete_tasks(test_plan=make_test_plan("suite scripts"))
        repository.write_change(
            spec_names=("gizmos",),
            tasks="- [x] 1.1 Build\n",
            name="add-gizmos",
            test_plan=make_test_plan("suite scripts"),
        )

        response = repository.stop("implementation")

        self.assert_accepts_change_and_asks_for_summary(response)
        self.assertEqual(repository.check_calls(), [])
        self.assertEqual(len(repository.reviewer_calls()), 2 * reviewer_count("implementation"))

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
        self.assertIn("Allowed selectors", response["reason"])
        self.assertEqual(repository.check_calls(), [])
        self.assertEqual(repository.reviewer_calls(), [])

    def test_blocks_turn_before_reviewers_when_the_change_has_no_test_plan(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.complete_tasks(test_plan=None)

        response = repository.stop("implementation")

        self.assertEqual(response["decision"], "block")
        self.assertIn("the change has no test plan", response["reason"])
        self.assertEqual(repository.reviewer_calls(), [])

    def test_runs_no_hook_tests_when_change_touches_hooks(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.write(".agent-hooks/sample_test.py", FAILING_HOOK_TEST)
        repository.complete_tasks()

        response = repository.stop("implementation")

        self.assert_accepts_change_and_asks_for_summary(response)
        self.assertEqual(repository.check_calls(), [])
        self.assertEqual(len(repository.reviewer_calls()), reviewer_count("implementation"))

    def test_does_not_claim_checks_passed_when_reviewer_prompt_is_built(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.complete_tasks()

        repository.stop("implementation")

        for call in repository.reviewer_calls():
            self.assertNotIn("The hook already ran the linters", call["prompt"])
            self.assertIn("does not run linters, builds or tests", call["prompt"])


class ImplementationGateReviewTest(FullReviewAssertions, SummaryAssertions, unittest.TestCase):
    def test_rechecks_blockers_with_the_correction_or_reason_for_rejection(self) -> None:
        for role, category, issue, reply in (
            (
                "tests",
                "test_design",
                "Pins the exact call count.",
                "Checked remaining files instead.",
            ),
            ("tests", "missing_test", "Missing restart coverage.", "Added a restart case."),
            (
                "test simplification",
                "simplify",
                "Reuse the shared fixture.",
                "Rejected reuse because the fixture cannot simulate disconnects.",
            ),
        ):
            with self.subTest(category=category):
                repository = HookRepository(self)
                repository.submit_prompt("Implement restart recovery")
                repository.complete_tasks()
                repository.set_role_findings(**{role: [finding(category, issue)]})

                response = repository.stop("implementation")

                self.assert_asks_for_short_reply(response["reason"])
                self.assertIn("regression coverage", response["reason"])
                self.assertIn(f"[{category}]", response["reason"])

                repository.clear_calls()
                repository.write("src/recovery_test.py", "verify_remaining_files()\n")
                accepted = repository.stop("implementation", message=reply)

                self.assert_accepts_change_and_asks_for_summary(accepted)
                [repeat] = repository.reviewer_calls()
                for evidence in ("Role: repeat review", issue, "src/recovery_test.py", reply):
                    self.assertIn(evidence, repeat["prompt"])

    def test_runs_selected_full_profile_per_spec_and_implementation_role(self) -> None:
        repository = HookRepository(self)
        repository.write_change(spec_names=("widgets", "gadgets"), tasks="- [x] 1.1 Build\n")
        repository.submit_prompt("Continue")
        repository.complete_tasks()

        repository.stop("implementation")

        self.assert_full_review_roles(
            repository,
            [
                *(f"Role: {role}" for role in FIXED_ROLES["implementation"]),
                f"Role: delta spec `openspec/changes/{CHANGE_NAME}/specs/gadgets/spec.md`",
                f"Role: delta spec `openspec/changes/{CHANGE_NAME}/specs/widgets/spec.md`",
            ],
        )

        with self.subTest(role="tests"):
            tests_role = repository.role_instructions("tests")
            for contract in ("testing/SKILL.md", "Test plans", "missing_test", "test_design"):
                self.assertIn(contract, tests_role)
            self.assert_review_rule(
                tests_role, "unit test", "integration", "E2E", "observable assertion"
            )

        with self.subTest(role="simplification"):
            criteria = repository.role_instructions("simplification")
            for rule in (
                ("simplify", "concrete alternative", "verified", "maintenance"),
                ("preserves", "isolation", "regression coverage"),
                ("duplicate policies", "verify", "both paths", "shared operation"),
                ("small savings", "minor"),
                ("weaker guarantees", "scope"),
                ("unrelated", "baseline"),
            ):
                self.assert_review_rule(criteria, *rule)

    def test_implementation_reviewer_prompts_leave_out_generated_files_and_user_api_contract(
        self,
    ) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.complete_tasks()
        repository.write("backend/api/openapi.yaml", "openapi: 3.0.3\n")
        repository.write("frontend/src/shared/api/schema.gen.ts", "export {};\n")

        repository.stop("implementation")

        calls = repository.reviewer_calls()
        self.assertTrue(calls)
        for call in calls:
            self.assertNotIn("- backend/api/openapi.yaml", call["prompt"])
            self.assertNotIn("- frontend/src/shared/api/schema.gen.ts", call["prompt"])
            self.assertIn(
                "Files outside this review: `*.gen.*`, `backend/api/openapi.yaml`.", call["prompt"]
            )

    def test_implementation_architecture_and_documentation_prompts(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.complete_tasks()
        repository.stop("implementation")

        with self.subTest(role="architecture"):
            architecture_role = repository.role_instructions("architecture")
            self.assertIn("Read `docs/architecture.md` completely", architecture_role)
            self.assertIn(
                "including parts committed or written in earlier requests", architecture_role
            )
            self.assertIn(
                "When the change edits `backend/api/agent.yaml`, read `.agents/skills/api-design/SKILL.md`",
                architecture_role,
            )
            self.assertIn("Check all backend files belonging to the change", architecture_role)
            self.assertIn("including every command", architecture_role)
            self.assertIn("Frontend architecture rules remain applicable.", architecture_role)
            self.assertNotIn("keeps its existing structure", architecture_role)

        with self.subTest(role="documentation and tasks"):
            docs_role = repository.role_instructions("documentation and tasks")
            self.assertIn("Check the edits to agent instructions the change made", docs_role)

    def test_comments_reviewer_receives_only_the_comments_the_change_added(self) -> None:
        repository = HookRepository(self)
        repository.write(
            "backend/internal/storage.go",
            "package storage\n\n// Kept is an old comment.\nfunc Kept() {}\n\nfunc Edited() {}\n",
        )
        repository.git("add", ".")
        repository.git("commit", "--quiet", "-m", "storage")
        repository.write(
            "backend/internal/storage.go",
            "package storage\n\n// Kept is an old comment.\nfunc Kept() {}\n\n"
            "// Edited edits the storage.\nfunc Edited() {}\n",
        )
        repository.write(
            "frontend/src/listStorages.ts",
            "/**\n * Lists the storages.\n */\nexport const listStorages = () => [];\n",
        )
        desktop_paths = (
            "desktop/src/profile.ts",
            "desktop/tests/driver.cjs",
            "desktop/scripts/prepare.mjs",
        )
        for path in desktop_paths:
            repository.write(path, "// Port zero asks the OS for a free port.\nconst port = 0;\n")
        repository.submit_prompt("Continue")
        repository.complete_tasks()

        repository.stop("implementation")

        [call] = [
            call for call in repository.reviewer_calls() if "\nRole: comments\n" in call["prompt"]
        ]
        prompt = call["prompt"]
        self.assertIn(
            "backend/internal/storage.go:6\n// Edited edits the storage.\n> func Edited() {}",
            prompt,
        )
        self.assertIn(
            "frontend/src/listStorages.ts:1\n/**\n* Lists the storages.\n*/\n"
            "> export const listStorages = () => [];",
            prompt,
        )
        for path in desktop_paths:
            self.assertIn(f"{path}:1\n// Port zero asks the OS for a free port.", prompt)
        self.assertNotIn("Kept is an old comment", prompt)
        self.assertIn("### Role: comments", prompt)

    def test_comments_reviewer_does_not_start_without_added_comments(self) -> None:
        repository = HookRepository(self)
        repository.write("backend/internal/storage.go", "package storage\n\nfunc Edited() {}\n")
        repository.submit_prompt("Continue")
        repository.complete_tasks()

        repository.stop("implementation")

        roles = [
            line
            for call in repository.reviewer_calls()
            for line in call["prompt"].splitlines()
            if line.startswith("Role:")
        ]
        self.assertNotIn("Role: comments", roles)
        self.assertIn("Role: tests", roles)

    def test_reports_insufficient_time_before_starting_reviewers(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Review widgets")
        repository.complete_tasks()

        response = repository.stop_in_process(
            "implementation", budget_seconds=5, reviewer_timeout_seconds=6
        )

        self.assertEqual(response["decision"], "block")
        self.assertIn(review_gate.BUDGET_EXHAUSTED_ERROR, response["reason"])
        self.assertEqual(repository.reviewer_calls(), [])

    def test_runs_all_implementation_reviewers_concurrently(self) -> None:
        repository = HookRepository(self)
        specs = ("widgets", *(f"spec{index}" for index in range(7)))
        total = reviewer_count("implementation", specs=len(specs))
        repository.set_stub(repository.review_client, {"wait_for_reviewers": total})
        repository.write_change(spec_names=specs, tasks="- [x] 1.1 Build\n")
        repository.submit_prompt("Continue")
        repository.complete_tasks()

        self.assert_accepts_change_and_asks_for_summary(repository.stop("implementation"))
        self.assertEqual(repository.check_calls(), [])
        self.assertEqual(len(repository.reviewer_calls()), total)

    def test_blocks_turn_and_requires_agent_to_resolve_findings_when_reviewer_finds_bug(
        self,
    ) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result(
            {"findings": [finding("bug", "Race between the check and the write.")]}
        )
        repository.submit_prompt("Continue")
        repository.complete_tasks()

        response = repository.stop("implementation")

        self.assertEqual(response["decision"], "block")
        self.assertIn(
            "[bug] src/widgets.py:10: Race between the check and the write.", response["reason"]
        )
        self.assertIn("without asking the user", response["reason"])
        self.assert_asks_for_short_reply(response["reason"])

    def test_blocks_turn_and_asks_to_move_code_or_change_architecture_doc_when_reviewer_finds_architecture_violation(
        self,
    ) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result(
            {
                "findings": [
                    finding("architecture", "The service imports another module's repository.")
                ]
            }
        )
        repository.submit_prompt("Continue")
        repository.complete_tasks()

        response = repository.stop("implementation")

        self.assertEqual(response["decision"], "block")
        self.assertIn(
            "[architecture] src/widgets.py:10: The service imports another module's repository.",
            response["reason"],
        )
        self.assertIn(
            "On an architecture finding, move the code to follow docs/architecture.md, "
            "or change docs/architecture.md in the same change when the rule itself is wrong.",
            response["reason"],
        )
        self.assert_asks_for_short_reply(response["reason"])

    def test_marks_minor_findings_optional_when_turn_is_blocked(self) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result(
            {
                "findings": [
                    finding("docs", "The README does not mention the command."),
                    finding("minor", "Long function."),
                ]
            }
        )
        repository.submit_prompt("Continue")
        repository.complete_tasks()

        response = repository.stop("implementation")

        self.assertIn("[minor] (optional) src/widgets.py:10: Long function.", response["reason"])

    def test_accepts_change_and_asks_for_summary_with_advisory_findings_once(self) -> None:
        repository = HookRepository(self)
        advice = [
            finding("baseline", "An old contradiction."),
            finding("scope", "Dropping retries would weaken recovery."),
            finding("minor", "Merging two cases would save a line."),
        ]
        repository.set_role_findings(
            simplification=advice,
            tests=[finding("minor", "Reuse the setup.")],
            comments=[finding("comment", "Redundant comment.")],
        )
        repository.submit_prompt("Continue")
        repository.write(
            "backend/widgets.go", "package widgets\n// Build builds widgets.\nfunc Build() {}\n"
        )
        repository.complete_tasks()

        response = repository.stop("implementation")
        repository.clear_calls()
        summary_response = repository.stop("implementation")

        self.assert_accepts_change_and_asks_for_summary(response)
        self.assertIn("Reuse the setup.", response["reason"])
        self.assertIn("Merging two cases", response["reason"])
        self.assertIn("[comment] (optional)", response["reason"])
        self.assertIn("[baseline] (pre-existing, report separately)", response["reason"])
        self.assertIn("[scope] (the user decides)", response["reason"])
        self.assertEqual(summary_response, {})
        self.assertEqual(repository.calls(), [])

    def test_blocks_turn_when_reviewer_answer_does_not_match_schema(self) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result(
            {"findings": [{"category": "typo", "file": "a", "summary": "b"}]}
        )
        repository.submit_prompt("Continue")
        repository.complete_tasks()

        response = repository.stop("implementation")

        self.assertEqual(response["decision"], "block")
        self.assertIn("does not match the schema", response["reason"])

    def test_blocks_turn_with_failure_reason_when_reviewer_crashes(self) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_failure("rate limit exceeded")
        repository.submit_prompt("Continue")
        repository.complete_tasks()

        response = repository.stop("implementation")

        self.assertEqual(response["decision"], "block")
        self.assertIn("rate limit exceeded", response["reason"])


class ImplementationGateRepeatTest(SummaryAssertions, unittest.TestCase):
    def test_reports_pending_blockers_when_the_reviewer_stays_unavailable(self) -> None:
        repository = HookRepository(self)
        self.block_with_bug(repository)
        repository.set_reviewer_failure("Model unavailable")
        self.assertEqual(repository.stop("implementation").get("decision"), "block")

        response = repository.stop("implementation")

        self.assertIs(response.get("continue"), False)
        self.assertIn("Review unavailable", response["stopReason"])
        self.assertIn("Confirmed blockers pending recheck", response["stopReason"])
        self.assertIn("Race between the check and the write.", response["stopReason"])

    def test_keeps_confirmed_blockers_when_outages_move_between_reviewers(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.complete_tasks()
        repository.write("src/widgets.py", "WIDGETS = []\n")
        repository.write(
            "desktop/src/tools.ts", "// The shell supplies the path.\nconst tool = path\n"
        )
        findings = [finding("bug", f"Unresolved issue {issue}") for issue in range(4)]
        architecture_review = {"full_result": {"findings": findings}}
        unavailable = {"exit_code": 1, "output": "Model unavailable"}
        repository.set_stub(
            repository.review_client,
            {"by_role": {"architecture": architecture_review, "simplification": unavailable}},
        )
        partial_review = repository.stop("implementation")
        self.assertIn("Unresolved issue 3", partial_review["reason"])
        self.assertIn("Model unavailable", partial_review["reason"])

        repository.write("src/gadgets.py", "GADGETS = []\n")
        repository.write("desktop/src/ports.ts", "// Zero selects a free port.\nconst port = 0\n")
        repository.set_stub(repository.review_client, {"by_role": {"architecture": unavailable}})
        for attempt in range(2):
            repository.clear_calls()
            outage = repository.stop("implementation")
            self.assertEqual(outage.get("decision"), "block")
            self.assertIn("Model unavailable", outage["reason"])
            self.assertIn("Confirmed blockers pending recheck", outage["reason"])
            self.assertIn("Unresolved issue 3", outage["reason"])
            if attempt == 0:
                [comments] = [
                    call["prompt"]
                    for call in repository.reviewer_calls()
                    if "\nRole: comments\n" in call["prompt"]
                ]
                self.assertIn("### Role: repeat review", comments)
                self.assertIn(
                    "desktop/src/ports.ts:1\n// Zero selects a free port.\n> const port = 0",
                    comments,
                )
                self.assertNotIn("The shell supplies the path.", comments)

            [architecture_prompt] = [
                call["prompt"]
                for call in repository.reviewer_calls()
                if "\nRole: architecture\n" in call["prompt"]
            ]
            self.assertIn("Unresolved issue 3", architecture_prompt)
            self.assertIn("### Role: repeat review", architecture_prompt)
            self.assertIn("### Role: architecture", architecture_prompt)
            self.assertNotIn("### Role: tests", architecture_prompt)
            changed_paths = architecture_prompt.split("Paths changed after the previous review:")[1]
            self.assertIn("- src/gadgets.py", changed_paths)
            self.assertNotIn("src/widgets.py", changed_paths)
            [simplification_prompt] = [
                call["prompt"]
                for call in repository.reviewer_calls()
                if "\nRole: simplification\n" in call["prompt"]
            ]
            self.assertEqual(
                "Previous review findings:\n- none" in simplification_prompt, attempt > 0
            )

        repository.set_stub(
            repository.review_client, {"by_role": {"architecture": architecture_review}}
        )
        recovery = repository.stop("implementation")

        self.assertEqual(recovery.get("decision"), "block")
        self.assertIn("Unresolved issue 3", recovery["reason"])
        self.assertNotIn("Model unavailable", recovery["reason"])

    def test_stops_when_the_only_recovering_reviewer_reports_more_blockers(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.complete_tasks()
        findings = [finding("bug", f"Unresolved issue {issue}") for issue in range(4)]
        repository.set_reviewer_result({"findings": findings[:3]})
        self.assertEqual(repository.stop("implementation").get("decision"), "block")

        repository.set_reviewer_failure("Model unavailable")
        self.assertEqual(repository.stop("implementation").get("decision"), "block")

        repository.set_reviewer_result({"findings": findings})
        response = repository.stop("implementation")

        self.assertIs(response.get("continue"), False)
        self.assertIn("after 2 repeats without progress", response["stopReason"])
        self.assertIn("Unresolved issue 3", response["stopReason"])

    def test_counts_progress_after_a_reviewer_recovers(self) -> None:
        for recovered_count in (3, 4):
            with self.subTest(recovered_count=recovered_count):
                repository = HookRepository(self)
                repository.submit_prompt("Continue")
                repository.complete_tasks()
                findings = [finding("bug", f"Unresolved issue {issue}") for issue in range(4)]
                repository.set_reviewer_result({"findings": findings})
                self.assertEqual(repository.stop("implementation").get("decision"), "block")

                repository.set_reviewer_failure("Model unavailable")
                outage = repository.stop("implementation")
                self.assertIn("Model unavailable", outage["reason"])
                self.assertIn("Retry the unavailable review", outage["reason"])

                for remaining in (recovered_count, recovered_count - 1):
                    repository.set_reviewer_result({"findings": findings[:remaining]})
                    repository.write("src/widgets.py", f"WIDGETS = ({remaining},)\n")
                    response = repository.stop("implementation")

                    self.assertEqual(response.get("decision"), "block")
                    self.assertIn(f"Unresolved issue {remaining - 1}", response["reason"])

    def block_with_bug(self, repository: HookRepository) -> None:
        repository.set_reviewer_result(
            {"findings": [finding("bug", "Race between the check and the write.")]}
        )
        repository.submit_prompt("Continue")
        repository.write("src/widgets.py", "WIDGETS = []\n")
        repository.write("src/gadgets.py", "GADGETS = []\n")
        repository.complete_tasks()

        repository.stop("implementation")
        snapshot_path = repository.root / ".git/agent-review-hooks/session-1.json"
        original_snapshot = snapshot_path.read_bytes()

        repository.submit_prompt("AUTOMATIC REVIEW: implementation\nFix the findings")
        self.assertEqual(snapshot_path.read_bytes(), original_snapshot)
        repository.clear_calls()

    def test_repeat_runs_one_reviewer_with_previous_findings_and_paths_changed_after_review(
        self,
    ) -> None:
        repository = HookRepository(self)
        self.block_with_bug(repository)
        repository.write("src/widgets.py", "WIDGETS = ()\n")

        repository.stop("implementation")

        [call] = repository.reviewer_calls()
        self.assertIn("Role: repeat review", call["prompt"])
        self.assertIn("Race between the check and the write.", call["prompt"])
        changed_paths = call["prompt"].split("Paths changed after the previous review:")[1]
        self.assertIn("- src/widgets.py", changed_paths)
        self.assertNotIn("src/gadgets.py", changed_paths)

    def test_accepted_repeat_clears_findings(self) -> None:
        repository = HookRepository(self)
        self.block_with_bug(repository)
        repository.set_reviewer_result({"findings": []})
        repository.write("src/widgets.py", "WIDGETS = ()\n")

        repository.stop("implementation")
        repository.write("src/widgets.py", "WIDGETS = (1,)\n")
        repository.clear_calls()
        repository.stop("implementation")

        self.assertEqual(len(repository.reviewer_calls()), reviewer_count("implementation"))

    def test_asks_for_summary_with_review_fixes_once_after_repeat_accepts_change(self) -> None:
        repository = HookRepository(self)
        self.block_with_bug(repository)
        repository.set_reviewer_result({"findings": [finding("minor", "Long function.")]})
        repository.write("src/widgets.py", "WIDGETS = ()\n")

        response = repository.stop("implementation")
        repository.clear_calls()
        summary_response = repository.stop("implementation")

        self.assert_accepts_change_and_asks_for_summary(response)
        self.assertIn("Long function.", response["reason"])
        self.assertEqual(summary_response, {})
        self.assertEqual(repository.calls(), [])

    def test_stops_agent_with_remaining_findings_after_repeat_limit(self) -> None:
        repository = HookRepository(self)
        self.block_with_bug(repository)
        repeat_responses = []
        for attempt in range(review_gate.MAX_STALLED_REPEATS):
            repository.write("src/widgets.py", f"WIDGETS = ({attempt},)\n")
            repeat_responses.append(repository.stop("implementation"))

        last_response = repeat_responses[-1]

        self.assertEqual(
            [response.get("decision") for response in repeat_responses[:-1]],
            ["block"] * (review_gate.MAX_STALLED_REPEATS - 1),
        )
        self.assertIs(last_response["continue"], False)
        self.assertIn("Race between the check and the write.", last_response["stopReason"])
        self.assertIn("the change is not accepted", last_response["stopReason"])
        self.assertIn("`mise run review`", last_response["stopReason"])


def get_effort(call: ReviewerCall) -> str:
    effort = call["effort_env"]
    assert effort is not None
    return effort


class ReviewCommand(unittest.TestCase):
    review_client: str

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


class ManualReviewTest(ReviewCommand):
    def test_runs_no_verification_commands_when_manual_review_starts(self) -> None:
        repository = HookRepository(self)
        repository.write("backend/internal/features/widgets/service.go", "package widgets\n")
        repository.write("frontend/src/widgets.ts", "export {};\n")
        repository.write("website/app/widgets.tsx", "export {};\n")
        repository.write("backend/internal/agent/widgets/widgets.go", "package widgets\n")
        repository.write(".agent-hooks/sample_test.py", FAILING_HOOK_TEST)
        for name in ("golangci-lint", "pnpm", "npm", "mise"):
            repository.set_stub(name, {"exit_code": 1, "output": "must not run"})
        repository.complete_tasks(
            test_plan=make_test_plan("backend ./internal/features/widgets", "suite e2e-browser")
        )

        process = self.run_review(repository)

        self.assertEqual(process.returncode, 0, process.stdout + process.stderr)
        self.assertEqual(repository.check_calls(), [])
        self.assertEqual(len(repository.reviewer_calls()), 3 + reviewer_count("implementation"))

    def test_runs_manual_reviewers_concurrently_across_quick_and_full_reviews(self) -> None:
        repository = HookRepository(self)
        repository.write("backend/internal/features/widgets/service.go", "package widgets\n")
        specs = ("widgets", *(f"spec{index}" for index in range(7)))
        repository.write_change(spec_names=specs, tasks="- [x] 1.1 Build\n")
        total = 3 + reviewer_count("implementation", specs=len(specs))
        repository.set_stub(repository.review_client, {"wait_for_reviewers": total})

        process = self.run_review(repository)

        self.assertEqual(process.returncode, 0, process.stdout + process.stderr)
        self.assertEqual(len(repository.reviewer_calls()), total)

    def test_runs_quick_checks_and_full_review_and_exits_with_code_0_when_everything_accepts(
        self,
    ) -> None:
        repository = HookRepository(self)
        repository.write("backend/internal/features/widgets/service.go", "package widgets\n")
        repository.complete_tasks()

        process = self.run_review(repository)

        self.assertEqual(process.returncode, 0, process.stdout + process.stderr)

        efforts = sorted(get_effort(call) for call in repository.reviewer_calls())
        self.assertEqual(
            efforts,
            sorted(
                [repository.quick_effort] * 3
                + [repository.full_effort] * reviewer_count("implementation")
            ),
        )
        quick_prompts = [
            call["prompt"]
            for call in repository.reviewer_calls()
            if get_effort(call) == repository.quick_effort
        ]
        self.assertTrue(
            all("started `mise run review` by hand" in prompt for prompt in quick_prompts)
        )

        self.assertEqual(repository.check_calls(), [])
        self.assertIn("Quick check `code-shape`: accepted.", process.stdout)
        self.assertIn("Full implementation review accepted the change.", process.stdout)
        self.assertIn(
            "Result: the review accepted the change in its current state.", process.stdout
        )

    def test_code_shape_rejection_fails_manual_review_even_when_full_review_accepts(self) -> None:
        repository = HookRepository(self)
        reason = "HttpFixture.ts mixes token storage and mail rendering. Split the two units."
        repository.set_stub(
            repository.review_client, {"code_shape_result": {"ok": False, "reason": reason}}
        )
        repository.write("frontend/browser/HttpFixture.ts", "export class HttpFixture {}\n")
        repository.complete_tasks()

        process = self.run_review(repository)

        self.assertEqual(process.returncode, 1)
        self.assertIn(f"Quick check `code-shape`: not accepted.\n{reason}", process.stdout)
        self.assertIn("Full implementation review accepted the change.", process.stdout)

    def test_skips_code_shape_when_no_code_file_changed(self) -> None:
        repository = HookRepository(self)
        repository.complete_tasks()

        process = self.run_review(repository)

        self.assertEqual(process.returncode, 0, process.stdout + process.stderr)
        self.assertEqual(
            len(
                [
                    call
                    for call in repository.reviewer_calls()
                    if get_effort(call) == repository.quick_effort
                ]
            ),
            2,
        )
        self.assertIn("Quick check `code-shape`: skipped", process.stdout)

    def test_runs_whole_review_again_when_hook_already_accepted_state(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Continue")
        repository.complete_tasks()
        repository.stop("implementation")
        repository.clear_calls()

        process = self.run_review(repository, CHANGE_NAME)

        self.assertEqual(process.returncode, 0, process.stdout + process.stderr)
        full_prompts = [
            call["prompt"]
            for call in repository.reviewer_calls()
            if get_effort(call) == repository.full_effort
        ]
        self.assertEqual(len(full_prompts), reviewer_count("implementation"))
        self.assertFalse(any("\nRole: repeat review\n" in prompt for prompt in full_prompts))

    def test_exits_with_code_1_and_prints_findings_that_next_stop_hook_repeats(self) -> None:
        repository = HookRepository(self)
        repository.set_role_findings(
            tests=[finding("test_design", "Pins the exact call count.", "tests/retry.py:5")],
            **{
                "test simplification": [
                    finding("simplify", "Reuse the shared fixture.", "tests/setup.py:7")
                ]
            },
        )
        repository.complete_tasks()

        process = self.run_review(repository)
        repository.clear_calls()
        repository.submit_prompt("Run mise review and fix what it finds")
        repository.write("src/widgets.py", "WIDGETS = ()\n")
        repository.stop("implementation")

        self.assertEqual(process.returncode, 1)
        self.assertIn("Result: the review did not accept the change.", process.stdout)
        [call] = repository.reviewer_calls()
        self.assertIn("Role: repeat review", call["prompt"])
        for report in (process.stdout, call["prompt"]):
            self.assertIn("[test_design] tests/retry.py:5: Pins the exact call count.", report)
            self.assertIn("[simplify] tests/setup.py:7: Reuse the shared fixture.", report)

    def test_repeats_review_over_findings_of_previous_manual_run(self) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result(
            {
                "ok": True,
                "reason": "",
                "findings": [finding("bug", "Race between the check and the write.")],
            }
        )
        repository.complete_tasks()
        self.run_review(repository)
        repository.clear_calls()
        repository.set_reviewer_result({"ok": True, "reason": "", "findings": []})
        repository.write("src/widgets.py", "WIDGETS = ()\n")

        process = self.run_review(repository)

        self.assertEqual(process.returncode, 0, process.stdout + process.stderr)
        [full_prompt] = [
            call["prompt"]
            for call in repository.reviewer_calls()
            if get_effort(call) == repository.full_effort
        ]
        self.assertIn("\nRole: repeat review\n", full_prompt)
        self.assertIn("Race between the check and the write.", full_prompt)

    def test_exits_with_code_1_and_names_failed_quick_check(self) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result(
            {"ok": False, "reason": "README.md: the command is not documented.", "findings": []}
        )
        repository.complete_tasks()

        process = self.run_review(repository)

        self.assertEqual(process.returncode, 1)
        self.assertIn(
            "Quick check `diff`: not accepted.\nREADME.md: the command is not documented.",
            process.stdout,
        )

    def test_skips_manual_review_inside_reviewer(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Implement widgets")
        repository.complete_tasks()
        snapshot_path = repository.root / ".git/agent-review-hooks/session-1.json"
        original_snapshot = snapshot_path.read_bytes()
        repository.environment["AGENT_REVIEW_HOOK_ACTIVE"] = "1"

        process = self.run_review(repository, CHANGE_NAME)

        self.assertEqual(process.returncode, 0, process.stdout + process.stderr)
        self.assertEqual(repository.calls(), [])
        self.assertEqual(snapshot_path.read_bytes(), original_snapshot)
        self.assertIn("skipped", process.stdout)

    def test_reports_selected_client_when_reviewer_cannot_run(self) -> None:
        for failure in ("missing", "authentication failed", "model unavailable"):
            with self.subTest(failure=failure):
                repository = HookRepository(
                    self, missing_tools=(self.review_client,) if failure == "missing" else ()
                )
                repository.complete_tasks()
                if failure != "missing":
                    repository.set_reviewer_failure(failure)

                process = self.run_review(repository)

                self.assertEqual(process.returncode, 1, process.stdout + process.stderr)
                self.assertIn(f"Review client: {self.review_client}", process.stdout)
                self.assertIn(
                    self.review_client if failure == "missing" else failure, process.stdout
                )
                self.assertFalse(
                    any(call["name"] != self.review_client for call in repository.reviewer_calls())
                )

    def test_exits_with_code_2_without_reviewers_when_tasks_remain_unchecked(self) -> None:
        repository = HookRepository(self)

        process = self.run_review(repository)

        self.assertEqual(process.returncode, 2)
        self.assertIn(
            f"No active OpenSpec change has every task checked. Active changes: `{CHANGE_NAME}`.",
            process.stdout,
        )
        self.assertEqual(repository.calls(), [])

    def test_exits_with_code_2_when_named_change_does_not_exist(self) -> None:
        repository = HookRepository(self)
        repository.complete_tasks()

        process = self.run_review(repository, "add-gizmos")

        self.assertEqual(process.returncode, 2)
        self.assertIn("No active OpenSpec change is named `add-gizmos`.", process.stdout)
        self.assertEqual(repository.calls(), [])


class NecessityDuringImplementationReviewTest(unittest.TestCase):
    def block_with_spec_mismatch(
        self, repository: HookRepository, *, has_partial_review: bool = False
    ) -> None:
        mismatch = "The spec requires 409, the code answers 400."
        result = {"findings": [finding("spec_mismatch", mismatch)]}
        if has_partial_review:
            spec_role = f"delta spec `openspec/changes/{CHANGE_NAME}/specs/widgets/spec.md`"
            repository.set_stub(
                repository.review_client,
                {
                    "by_role": {
                        spec_role: {"full_result": result},
                        "tests": {"exit_code": 1, "output": "Model unavailable"},
                    }
                },
            )
        else:
            repository.set_reviewer_result(result)

        repository.submit_prompt("Continue")
        repository.complete_tasks()
        response = repository.stop("implementation")
        self.assertIn(mismatch, response["reason"])
        if has_partial_review:
            self.assertIn("Model unavailable", response["reason"])
        repository.clear_calls()

    def test_skips_necessity_when_agent_fixes_delta_spec_after_finding(self) -> None:
        for has_partial_review in (False, True):
            with self.subTest(has_partial_review=has_partial_review):
                repository = HookRepository(self)
                self.block_with_spec_mismatch(repository, has_partial_review=has_partial_review)
                repository.write(
                    f"openspec/changes/{CHANGE_NAME}/specs/widgets/spec.md",
                    "# widgets\n\nAnswers 400.\n",
                )

                response = repository.stop("necessity")

                self.assertEqual(response, {})
                self.assertEqual(repository.calls(), [])

    def test_runs_necessity_when_prompt_has_openspec_planning_command(self) -> None:
        repository = HookRepository(self)
        self.block_with_spec_mismatch(repository)
        repository.submit_prompt("/opsx:propose a new change")
        repository.write(
            f"openspec/changes/{CHANGE_NAME}/specs/widgets/spec.md", "# widgets\n\nAnswers 400.\n"
        )

        repository.stop("necessity")

        self.assertEqual(len(repository.reviewer_calls()), 1)


class ProposalGateStartTest(unittest.TestCase):
    def test_runs_full_review_when_agent_writes_all_artifacts_without_command(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec for gadgets")
        repository.write_proposal()

        response = repository.stop("proposal")

        self.assertEqual(response, {})
        self.assertEqual(len(repository.reviewer_calls()), reviewer_count("proposal"))

    def test_reviews_complete_proposal_from_command_skill_and_plain_requests(self) -> None:
        for request in (
            "/opsx:propose add-gadgets",
            "Use openspec-propose to add gadgets",
            "Write a spec for gadgets",
        ):
            with self.subTest(request=request):
                repository = HookRepository(self)
                repository.submit_prompt(request)
                repository.write_proposal()

                self.assertEqual(repository.stop("proposal"), {})
                self.assertEqual(len(repository.reviewer_calls()), reviewer_count("proposal"))
                self.assertEqual(repository.calls("openspec")[0]["arguments"][0], "status")

    def test_skips_review_without_calling_openspec_when_tasks_are_missing(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec for gadgets")
        repository.write(f"openspec/changes/{PROPOSAL_NAME}/proposal.md", "# Proposal\n")

        response = repository.stop("proposal")

        self.assertEqual(response, {})
        self.assertEqual(repository.calls(), [])

    def test_skips_review_without_calling_openspec_when_tasks_file_has_no_tasks(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec for gadgets")
        repository.write_proposal(tasks="")

        response = repository.stop("proposal")

        self.assertEqual(response, {})
        self.assertEqual(repository.calls(), [])

    def test_skips_review_when_openspec_reports_incomplete_artifacts(self) -> None:
        repository = HookRepository(self)
        repository.set_stub(
            "openspec", {"status": {"output": json.dumps({"isPlanningComplete": False})}}
        )
        repository.submit_prompt("Write a spec for gadgets")
        repository.write_proposal()

        response = repository.stop("proposal")

        self.assertEqual(response, {})
        self.assertEqual(repository.reviewer_calls(), [])

    def test_skips_review_when_openspec_status_fails(self) -> None:
        repository = HookRepository(self)
        repository.set_stub(
            "openspec", {"status": {"exit_code": 1, "output": "openspec: unknown change"}}
        )
        repository.submit_prompt("Write a spec for gadgets")
        repository.write_proposal()

        response = repository.stop("proposal")

        self.assertEqual(response, {})
        self.assertEqual(repository.reviewer_calls(), [])

    def test_skips_review_without_calling_openspec_when_task_is_checked(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Fix the widgets spec")
        repository.write(
            f"openspec/changes/{CHANGE_NAME}/specs/widgets/spec.md", "# widgets\n\nAnswers 409.\n"
        )

        response = repository.stop("proposal")

        self.assertEqual(response, {})
        self.assertEqual(repository.calls(), [])

    def test_skips_review_when_change_files_are_unchanged_during_turn(self) -> None:
        repository = HookRepository(self)
        repository.write_proposal()
        repository.submit_prompt("What is in the proposal?")

        response = repository.stop("proposal")

        self.assertEqual(response, {})
        self.assertEqual(repository.calls(), [])

    def test_skips_review_in_new_session_when_files_match_accepted_state(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec", session_id="first")
        repository.submit_prompt("Look at the spec", session_id="second")
        repository.write_proposal()
        repository.stop("proposal", session_id="first")
        repository.clear_calls()

        response = repository.stop("proposal", session_id="second")

        self.assertEqual(response, {})
        self.assertEqual(repository.calls(), [])

    def test_runs_review_again_when_design_changes_after_accepted_review(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec")
        repository.write_proposal()
        repository.stop("proposal")
        repository.clear_calls()
        repository.submit_prompt("Fix the design")
        repository.write(
            f"openspec/changes/{PROPOSAL_NAME}/design.md", "# Design\n\nIn-memory cache.\n"
        )

        repository.stop("proposal")

        self.assertEqual(len(repository.reviewer_calls()), reviewer_count("proposal"))

    def test_skips_archived_changes(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Archive it")
        repository.write_change(
            spec_names=("gadgets",),
            tasks="- [ ] 1.1 Build\n",
            name=f"archive/2026-10-01-{PROPOSAL_NAME}",
        )

        response = repository.stop("proposal")

        self.assertEqual(response, {})
        self.assertEqual(repository.calls(), [])


class ProposalGateValidationTest(unittest.TestCase):
    def test_stops_after_a_retry_regresses_to_an_invalid_test_plan(self) -> None:
        broken_plan = make_test_plan("suite review-hooks", fence="sh")
        for next_plan in (broken_plan, DEFAULT_TEST_PLAN):
            with self.subTest(restore_plan=next_plan == DEFAULT_TEST_PLAN):
                repository = HookRepository(self)
                repository.submit_prompt("Write a spec")
                repository.write_proposal()
                repository.set_stub(
                    "openspec", {"validate": {"exit_code": 1, "output": "Missing scenario"}}
                )
                response = repository.stop("proposal")
                self.assertIn("Missing scenario", response["reason"])

                plan_path = f"openspec/changes/{PROPOSAL_NAME}/tests.md"
                repository.write(plan_path, broken_plan)
                response = repository.stop("proposal")
                self.assertIn("Fix the test plan", response["reason"])

                repository.write(plan_path, next_plan)
                response = repository.stop("proposal")

                self.assertIs(response.get("continue"), False)
                self.assertIn("after 2 repeats without progress", response["stopReason"])

    def test_counts_fixed_fences_even_when_they_reveal_selector_errors(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write two specs")
        change_names = (PROPOSAL_NAME, "add-gizmos")
        for change_name in change_names:
            repository.write_change(
                name=change_name,
                spec_names=(change_name,),
                tasks="- [ ] 1.1 Build\n",
                test_plan=make_test_plan(f"suite wrong-{change_name}", fence="sh"),
            )
        self.assertEqual(repository.stop("proposal").get("decision"), "block")

        for change_name in change_names:
            invalid_selector = f"suite wrong-{change_name}"
            repository.write(
                f"openspec/changes/{change_name}/tests.md", make_test_plan(invalid_selector)
            )
            response = repository.stop("proposal")

            self.assertEqual(response.get("decision"), "block")
            self.assertIn(f"`{invalid_selector}` names an unknown suite", response["reason"])

    def test_counts_each_proposal_that_passes_strict_validation(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write three specs")
        change_names = (PROPOSAL_NAME, "add-gizmos", "add-widgets")
        for change_name in change_names:
            repository.write_change(
                name=change_name,
                spec_names=(change_name,),
                tasks="- [ ] 1.1 Build\n",
            )

        failing_validations = {
            change_name: {"exit_code": 1, "output": f"{change_name}: missing scenario"}
            for change_name in change_names
        }
        for change_name in change_names:
            repository.set_stub("openspec", {"validate": {"by_change": failing_validations}})
            response = repository.stop("proposal")

            self.assertEqual(response.get("decision"), "block")
            for failing_change in failing_validations:
                self.assertIn(f"{failing_change}: missing scenario", response["reason"])
            failing_validations.pop(change_name)

        repository.set_stub("openspec", {})
        response = repository.stop("proposal")

        self.assertIn("Full proposal review accepted the proposal", response["reason"])

    def test_counts_progress_in_a_second_invalid_plan(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write two specs")
        repository.write_proposal(test_plan=make_test_plan("suite wrong-gadgets"))
        other_change = "add-gizmos"
        selectors = ["suite scripts", "suite wrong-gizmos", "suite wrong-gizmos"]
        repository.write_change(
            name=other_change,
            spec_names=("gizmos",),
            tasks="- [ ] 1.1 Build\n",
            test_plan=make_test_plan(*selectors),
        )

        for remaining_other_errors in (2, 1, 0):
            response = repository.stop("proposal")
            self.assertEqual(response.get("decision"), "block")
            self.assertIn("`suite wrong-gadgets` names an unknown suite", response["reason"])
            self.assertEqual(
                response["reason"].count("`suite wrong-gizmos` names an unknown suite"),
                remaining_other_errors,
            )
            if remaining_other_errors:
                selectors.pop()
                repository.write(
                    f"openspec/changes/{other_change}/tests.md", make_test_plan(*selectors)
                )

        repository.write(f"openspec/changes/{PROPOSAL_NAME}/tests.md", DEFAULT_TEST_PLAN)
        response = repository.stop("proposal")

        self.assertIn("Full proposal review accepted the proposal", response["reason"])

    def test_stops_when_only_order_and_spacing_of_invalid_selectors_change(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec")
        repository.write_proposal(
            test_plan=make_test_plan("suite wrong-first", "suite wrong-second")
        )
        plan_path = f"openspec/changes/{PROPOSAL_NAME}/tests.md"

        for selectors in (
            ("suite wrong-second", "suite wrong-first"),
            ("suite  wrong-second", "suite wrong-first"),
        ):
            self.assertEqual(repository.stop("proposal").get("decision"), "block")

            repository.write(plan_path, make_test_plan(*selectors))

        response = repository.stop("proposal")

        self.assertIs(response.get("continue"), False)
        self.assertIn("after 2 repeats without progress", response["stopReason"])

    def test_keeps_reviewing_when_duplicate_none_selectors_are_removed(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec")
        selectors = ["none"] * 4
        repository.write_proposal(test_plan=make_test_plan(*selectors))
        plan_path = f"openspec/changes/{PROPOSAL_NAME}/tests.md"

        for remaining_conflicts in (3, 2, 1):
            response = repository.stop("proposal")
            self.assertEqual(response.get("decision"), "block")
            self.assertEqual(
                response["reason"].count("`none` must be the only line"), remaining_conflicts
            )

            selectors.pop()
            repository.write(plan_path, make_test_plan(*selectors))

        response = repository.stop("proposal")

        self.assertIn("Full proposal review accepted the proposal", response["reason"])

    def test_keeps_reviewing_when_identical_invalid_selectors_are_removed(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec")
        invalid_selector = "suite wrong"
        selectors = ["none"] + [invalid_selector] * 3
        repository.write_proposal(test_plan=make_test_plan(*selectors))
        plan_path = f"openspec/changes/{PROPOSAL_NAME}/tests.md"

        for remaining_errors in (3, 2, 1):
            response = repository.stop("proposal")
            self.assertEqual(response.get("decision"), "block")
            self.assertIn("`none` must be the only line", response["reason"])
            self.assertEqual(
                response["reason"].count(f"`{invalid_selector}` names an unknown suite"),
                remaining_errors,
            )

            selectors.pop()
            repository.write(plan_path, make_test_plan(*selectors))

        response = repository.stop("proposal")

        self.assertIn("Full proposal review accepted the proposal", response["reason"])

    def test_keeps_reviewing_when_the_proposal_reaches_a_new_stage(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec")
        repository.write_proposal(test_plan=make_test_plan("go test ./..."))
        self.assertIn("Fix the test plan", repository.stop("proposal")["reason"])

        repository.write(f"openspec/changes/{PROPOSAL_NAME}/tests.md", DEFAULT_TEST_PLAN)
        repository.set_stub(
            "openspec", {"validate": {"exit_code": 1, "output": "A scenario is missing."}}
        )
        self.assertIn("A scenario is missing.", repository.stop("proposal")["reason"])

        repository.write(
            f"openspec/changes/{PROPOSAL_NAME}/specs/gadgets/spec.md",
            "# Gadgets\n\nScenario added.\n",
        )
        repository.set_stub("openspec", {})
        repository.set_reviewer_result({"findings": [finding("gap", "Specify the empty result.")]})

        response = repository.stop("proposal")

        self.assertEqual(response.get("decision"), "block")
        self.assertIn("Specify the empty result.", response["reason"])

    def test_blocks_turn_with_validation_output_when_requirement_has_no_scenario(self) -> None:
        repository = HookRepository(self)
        repository.set_stub(
            "openspec",
            {
                "validate": {
                    "exit_code": 1,
                    "output": '✗ [ERROR] gadgets/spec.md: ADDED "Gadgets" must include at least one scenario\n',
                }
            },
        )
        repository.submit_prompt("Write a spec")
        repository.write_proposal()

        response = repository.stop("proposal")

        self.assertEqual(response["decision"], "block")
        self.assertIn(f"`openspec validate {PROPOSAL_NAME} --strict`", response["reason"])
        self.assertIn("must include at least one scenario", response["reason"])
        self.assertEqual(repository.reviewer_calls(), [])

    def test_blocks_turn_without_running_command_when_the_test_plan_holds_a_command(
        self,
    ) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec")
        repository.write_proposal(
            test_plan=make_test_plan("mise run backend:test-package ./internal/lib/...")
        )

        response = repository.stop("proposal")

        self.assertEqual(response["decision"], "block")
        self.assertIn(
            "`mise run backend:test-package ./internal/lib/...` is not a selector",
            response["reason"],
        )
        self.assertIn("Allowed selectors", response["reason"])
        self.assertEqual(repository.calls("mise"), [])
        self.assertEqual(
            [call["arguments"][0] for call in repository.calls("openspec")], ["status"]
        )
        self.assertEqual(repository.reviewer_calls(), [])

    def test_blocks_a_complete_proposal_without_a_test_plan_before_reviewers(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec")
        repository.write_proposal(test_plan=None)

        response = repository.stop("proposal")

        self.assertEqual(response["decision"], "block")
        self.assertIn("the change has no test plan", response["reason"])
        self.assertEqual(repository.calls("mise"), [])
        self.assertEqual(repository.reviewer_calls(), [])


class ProposalGateReviewTest(FullReviewAssertions, SummaryAssertions, unittest.TestCase):
    def test_runs_selected_full_profile_per_spec_and_proposal_role(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec")
        repository.write_proposal(spec_names=("gadgets", "gizmos"))

        repository.stop("proposal")

        self.assert_full_review_roles(
            repository,
            [
                *(f"Role: {role}" for role in FIXED_ROLES["proposal"]),
                f"Role: delta spec `openspec/changes/{PROPOSAL_NAME}/specs/gadgets/spec.md`",
                f"Role: delta spec `openspec/changes/{PROPOSAL_NAME}/specs/gizmos/spec.md`",
            ],
        )

    def test_runs_all_proposal_reviewers_concurrently(self) -> None:
        for specs, has_interface, total in ((2, False, 9), (3, True, 11), (4, True, 12)):
            with self.subTest(specs=specs):
                repository = HookRepository(self)
                repository.set_stub(repository.review_client, {"wait_for_reviewers": total})
                repository.submit_prompt("Write a spec")
                repository.write_proposal(
                    spec_names=tuple(f"spec{index}" for index in range(specs)),
                    test_plan=make_test_plan("frontend src/pages/widgets")
                    if has_interface
                    else DEFAULT_TEST_PLAN,
                )

                self.assertEqual(repository.stop("proposal"), {})
                calls = repository.reviewer_calls()
                self.assertEqual(len(calls), total)
                self.assertEqual(
                    any("\nRole: interface\n" in call["prompt"] for call in calls), has_interface
                )

    def test_requires_evidence_of_restored_data_before_accepting_plan(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Plan restore verification")
        repository.write_proposal(
            tasks="- [ ] 1.1 Verify the restore request succeeds.\n- [ ] 1.2 Seed legacy rows with SQL.\n"
        )
        defect = finding(
            "test_design",
            "A successful request can leave the restored database empty.",
            "tasks.md:1",
        )
        legacy_setup = finding("test_design", "Use the API to create the legacy row.", "tasks.md:2")
        repository.set_role_findings(tests=[defect, legacy_setup])

        response = repository.stop("proposal")

        self.assertIn("[test_design] tasks.md:1", response["reason"])
        self.assert_asks_for_short_reply(response["reason"])
        criteria = repository.role_instructions("tests")
        self.assert_review_rule(response["reason"], "preserv", "scenario")
        self.assertIn("test_design", criteria)
        self.assertIn("testing/SKILL.md", criteria)

        repository.clear_calls()
        repository.write_proposal(
            tasks="- [ ] 1.1 Read a known restored record after completion.\n- [ ] 1.2 Seed legacy rows with SQL.\n"
        )
        accepted = repository.stop(
            "proposal",
            message="Added a record check. Rejected the API setup because it cannot create legacy rows.",
        )
        self.assertIn("accepted the proposal", accepted["reason"])
        [repeat] = repository.reviewer_calls()
        self.assertIn(defect["summary"], repeat["prompt"])
        self.assertIn("cannot create legacy rows", repeat["prompt"])

    def test_proposal_role_prompts(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec")
        repository.write_proposal()
        repository.stop("proposal")

        with self.subTest(role="necessity"):
            necessity_role = repository.role_instructions("necessity")
            self.assertIn('"The best code is unwritten"', necessity_role)
            self.assertIn("Use the `simplify` and `scope` rule above.", necessity_role)

        with self.subTest(role="architecture"):
            architecture_role = repository.role_instructions("architecture")
            self.assertIn("Read `docs/architecture.md` completely", architecture_role)
            self.assertIn(
                "When the change adds or changes an HTTP operation, read `.agents/skills/api-design/SKILL.md`",
                architecture_role,
            )
            self.assertIn("Check all backend files belonging to the change", architecture_role)
            self.assertIn("including every command", architecture_role)
            self.assertIn("Frontend architecture rules remain applicable.", architecture_role)
            self.assertNotIn("keeps its existing structure", architecture_role)

        with self.subTest(role="names"):
            names_role = repository.role_instructions("names")
            self.assertIn(
                'the sections "Naming" and "Functions, methods and types" of `AGENTS.md`',
                names_role,
            )
            self.assertIn(
                'the table naming rules in the "Data" section of `docs/architecture.md`', names_role
            )
            self.assertIn(
                "is a `mismatch` finding that names the rule and suggests a name", names_role
            )
            self.assertIn(
                "`docs/glossary.md` does not define, while the change does not add it, is a `gap` finding",
                names_role,
            )

        with self.subTest(role="tasks"):
            tasks_role = repository.role_instructions("tasks")
            self.assertIn(
                "every scenario of the delta specs is covered by a task with a test", tasks_role
            )
            self.assertIn("the task order can be followed", tasks_role)
            self.assertIn("Test plans", tasks_role)
            self.assertIn("docs/testing.md", tasks_role)
            self.assertIn("`tasks`", tasks_role)

    def test_reports_insufficient_time_before_starting_reviewers(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Review widgets")
        repository.write_proposal()

        response = repository.stop_in_process(
            "proposal", budget_seconds=5, reviewer_timeout_seconds=6
        )

        self.assertEqual(response["decision"], "block")
        self.assertIn(review_gate.BUDGET_EXHAUSTED_ERROR, response["reason"])
        self.assertEqual(repository.reviewer_calls(), [])

    def test_blocks_turn_and_requires_agent_to_resolve_simplify_finding_without_asking_user(
        self,
    ) -> None:
        repository = HookRepository(self)
        repository.set_role_findings(
            **{
                "test simplification": [
                    finding("simplify", "Reuse the restore scenario.", "tests.md:12")
                ]
            }
        )
        repository.submit_prompt("Write a spec")
        repository.write_proposal()

        response = repository.stop("proposal")

        self.assertEqual(response["decision"], "block")
        self.assertIn(
            "[simplify] tests.md:12: Reuse the restore scenario.",
            response["reason"],
        )
        self.assertIn("without asking the user", response["reason"])
        self.assert_asks_for_short_reply(response["reason"])

    def test_asks_for_summary_with_scope_finding_without_requiring_fix(self) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result(
            {
                "findings": [
                    finding("scope", "The settings screen can be dropped.", file="proposal.md:5")
                ]
            }
        )
        repository.submit_prompt("Write a spec")
        repository.write_proposal()

        response = repository.stop("proposal")
        repository.clear_calls()
        summary_response = repository.stop("proposal")

        self.assertEqual(response["decision"], "block")
        self.assertIn("Full proposal review accepted the proposal.", response["reason"])
        self.assertIn(
            "[scope] (the user decides) proposal.md:5: The settings screen can be dropped.",
            response["reason"],
        )
        self.assertIn("summary of the proposal", response["reason"])
        self.assert_asks_for_summary_without_review(response["reason"])
        self.assertIn(
            "what the user gains or gives up and how the work changes", response["reason"]
        )
        self.assertEqual(summary_response, {})
        self.assertEqual(repository.calls(), [])

    def test_accepts_proposal_and_shows_minor_findings_to_user(self) -> None:
        repository = HookRepository(self)
        repository.set_role_findings(
            tests=[finding("minor", "Reuse the restore case.", file="tasks.md:3")]
        )
        repository.submit_prompt("Write a spec")
        repository.write_proposal()

        response = repository.stop("proposal")
        repository.clear_calls()
        repeated_response = repository.stop("proposal")

        self.assertNotIn("decision", response)
        self.assertIn("Reuse the restore case.", response["systemMessage"])
        self.assertEqual(repeated_response, {})
        self.assertEqual(repository.calls(), [])

    def test_blocks_turn_when_reviewer_uses_implementation_category(self) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result({"findings": [finding("bug", "Race.")]})
        repository.submit_prompt("Write a spec")
        repository.write_proposal()

        response = repository.stop("proposal")

        self.assertEqual(response["decision"], "block")
        self.assertIn("does not match the schema", response["reason"])


class ProposalGateRepeatTest(FullReviewAssertions, SummaryAssertions, unittest.TestCase):
    def block_with_gap(self, repository: HookRepository) -> None:
        repository.set_reviewer_result(
            {
                "findings": [
                    finding(
                        "gap",
                        "The answer for an empty list is missing.",
                        file="specs/gadgets/spec.md:8",
                    )
                ]
            }
        )
        repository.submit_prompt("Write a spec")
        repository.write_proposal()

        repository.stop("proposal")
        snapshot_path = repository.root / ".git/agent-review-hooks/session-1.json"
        original_snapshot = snapshot_path.read_bytes()

        repository.submit_prompt("AUTOMATIC REVIEW: proposal\nFix the findings")
        self.assertEqual(snapshot_path.read_bytes(), original_snapshot)
        repository.clear_calls()

    def test_blocks_turn_with_gap_and_asks_for_short_reply_without_summary(self) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result(
            {
                "findings": [
                    finding(
                        "gap",
                        "The answer for an empty list is missing.",
                        file="specs/gadgets/spec.md:8",
                    )
                ]
            }
        )
        repository.submit_prompt("Write a spec")
        repository.write_proposal()

        response = repository.stop("proposal")

        self.assertEqual(response["decision"], "block")
        self.assertIn(
            "[gap] specs/gadgets/spec.md:8: The answer for an empty list is missing.",
            response["reason"],
        )
        self.assertIn("without asking the user", response["reason"])
        self.assert_asks_for_short_reply(response["reason"])

    def test_repeat_runs_one_reviewer_with_previous_findings_and_files_changed_after_review(
        self,
    ) -> None:
        repository = HookRepository(self)
        self.block_with_gap(repository)
        repository.write(
            f"openspec/changes/{PROPOSAL_NAME}/specs/gadgets/spec.md", "# gadgets\n\nEmpty list.\n"
        )

        repository.stop("proposal")

        [call] = repository.reviewer_calls()
        self.assertIn("Role: repeat review", call["prompt"])
        self.assertIn("The answer for an empty list is missing.", call["prompt"])
        changed_paths = call["prompt"].split("Paths changed after the previous review:")[1]
        self.assertIn(f"- openspec/changes/{PROPOSAL_NAME}/specs/gadgets/spec.md", changed_paths)
        self.assertNotIn("design.md", changed_paths)

    def test_asks_for_summary_without_review_once_after_repeat_accepts_proposal(self) -> None:
        repository = HookRepository(self)
        self.block_with_gap(repository)
        repository.set_reviewer_result({"findings": []})
        repository.write(
            f"openspec/changes/{PROPOSAL_NAME}/specs/gadgets/spec.md", "# gadgets\n\nEmpty list.\n"
        )

        response = repository.stop("proposal")
        repository.clear_calls()
        summary_response = repository.stop("proposal")

        self.assertEqual(response["decision"], "block")
        self.assertIn("accepted the proposal", response["reason"])
        self.assertIn("summary of the proposal", response["reason"])
        self.assert_asks_for_summary_without_review(response["reason"])
        self.assertEqual(summary_response, {})
        self.assertEqual(repository.calls(), [])

    def test_lists_scope_option_in_summary_without_review_when_repeat_accepts_proposal(
        self,
    ) -> None:
        repository = HookRepository(self)
        scope_option = finding("scope", "The settings screen can be dropped.", file="proposal.md:5")
        repository.set_reviewer_result(
            {"findings": [finding("gap", "Specify the empty result."), scope_option]}
        )
        repository.submit_prompt("Write a spec")
        repository.write_proposal()
        self.assertIn("Specify the empty result.", repository.stop("proposal")["reason"])
        repository.clear_calls()

        repository.set_reviewer_result({"findings": [scope_option]})
        repository.write(
            f"openspec/changes/{PROPOSAL_NAME}/specs/gadgets/spec.md", "# gadgets\n\nEmpty list.\n"
        )

        response = repository.stop("proposal")

        [call] = repository.reviewer_calls()
        self.assertIn("Return each still-relevant `scope` option again", call["prompt"])
        self.assertIn(scope_option["summary"], call["prompt"])
        self.assertEqual(response["decision"], "block")
        self.assertIn(
            "[scope] (the user decides) proposal.md:5: The settings screen can be dropped.",
            response["reason"],
        )
        self.assertIn(
            "List each scope finding separately and explain what the user gains or gives up and how the work changes",
            response["reason"],
        )
        self.assert_asks_for_summary_without_review(response["reason"])

    def test_stops_agent_with_remaining_findings_after_repeat_limit(self) -> None:
        repository = HookRepository(self)
        self.block_with_gap(repository)
        repeat_responses = []
        for attempt in range(review_gate.MAX_STALLED_REPEATS):
            repository.write(
                f"openspec/changes/{PROPOSAL_NAME}/design.md", f"# Design\n\nAttempt {attempt}.\n"
            )
            repeat_responses.append(repository.stop("proposal"))

        last_response = repeat_responses[-1]

        self.assertEqual(
            [response.get("decision") for response in repeat_responses[:-1]],
            ["block"] * (review_gate.MAX_STALLED_REPEATS - 1),
        )
        self.assertIs(last_response["continue"], False)
        self.assertIn("Full proposal review", last_response["stopReason"])
        self.assertIn("The answer for an empty list is missing.", last_response["stopReason"])


class QuickGatesDuringProposalReviewTest(unittest.TestCase):
    def test_skips_quick_checks_when_turn_changes_only_ready_proposal(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec")
        repository.write_proposal()

        responses = [
            repository.stop(gate) for gate in ("necessity", "architecture", "diff", "code-shape")
        ]

        self.assertEqual(responses, [{}, {}, {}, {}])
        self.assertEqual(repository.reviewer_calls(), [])

    def test_skips_diff_that_blocked_earlier_in_request_when_turn_leaves_only_ready_proposal(
        self,
    ) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result({"ok": False, "reason": "An empty request fails."})
        repository.submit_prompt("Add a widget")
        repository.write("backend/internal/features/widgets/service.go", "package widgets\n")

        self.assertEqual(repository.stop("diff")["decision"], "block")
        repository.clear_calls()

        (repository.root / "backend/internal/features/widgets/service.go").unlink()
        repository.write_proposal()

        response = repository.stop("diff")

        self.assertEqual(response, {})
        self.assertEqual(repository.reviewer_calls(), [])

    def test_skips_quick_checks_in_summary_turn_after_accepted_review(self) -> None:
        repository = HookRepository(self)
        repository.set_reviewer_result(
            {"findings": [finding("scope", "The settings screen can be dropped.")]}
        )
        repository.submit_prompt("Write a spec")
        repository.write_proposal()
        repository.stop("proposal")
        repository.clear_calls()

        responses = [
            repository.stop(gate, message="Proposal summary.")
            for gate in ("necessity", "architecture", "diff", "code-shape")
        ]

        self.assertEqual(responses, [{}, {}, {}, {}])
        self.assertEqual(repository.reviewer_calls(), [])

    def test_runs_necessity_when_agent_wrote_only_proposal(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec")
        repository.write(f"openspec/changes/{PROPOSAL_NAME}/proposal.md", "# Proposal\n")

        repository.stop("necessity", message="Is the settings screen needed?")

        [call] = repository.reviewer_calls()
        self.assertIn("Under review: OpenSpec proposal", call["prompt"])

    def test_runs_quick_checks_without_calling_openspec_when_code_changes_too(self) -> None:
        repository = HookRepository(self)
        repository.submit_prompt("Write a spec and start")
        repository.write_proposal()
        repository.write("src/gadgets.py", "GADGETS = []\n")

        response = repository.stop("diff")

        self.assertEqual(response, {})
        self.assertEqual(len(repository.reviewer_calls()), 1)
        self.assertEqual(repository.calls("openspec"), [])


PARITY_TEST_CLASSES = (
    DiffGateTest,
    CodeShapeGateTest,
    ImplementationGateStartTest,
    ImplementationGateChecksTest,
    ImplementationGateReviewTest,
    ImplementationGateRepeatTest,
    ManualReviewTest,
    NecessityDuringImplementationReviewTest,
    ProposalGateStartTest,
    ProposalGateValidationTest,
    ProposalGateReviewTest,
    ProposalGateRepeatTest,
    QuickGatesDuringProposalReviewTest,
)


def load_tests(
    loader: unittest.TestLoader, standard_tests: unittest.TestSuite, pattern: str | None
) -> unittest.TestSuite:
    suite = unittest.TestSuite()
    parity_types: dict[tuple[type[unittest.TestCase], str], type[unittest.TestCase]] = {}
    for group in standard_tests:
        assert isinstance(group, unittest.TestSuite)
        for test in group:
            assert isinstance(test, unittest.TestCase)
            if type(test) not in PARITY_TEST_CLASSES:
                suite.addTest(test)
                continue
            for client in ("claude", "codex"):
                key = (type(test), client)
                if key not in parity_types:
                    parity_types[key] = type(
                        f"{type(test).__name__}_{client}", (type(test),), {"review_client": client}
                    )
                suite.addTest(parity_types[key](test._testMethodName))
    return suite


if __name__ == "__main__":
    unittest.main()
