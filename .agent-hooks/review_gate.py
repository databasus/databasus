#!/usr/bin/env python3
r"""Review hooks for Claude Code and Codex, wired in .claude/settings.json and .codex/hooks.json.

Usage: review_gate.py <action> [--client codex|claude]
       mise run doctor [--client codex|claude]
       mise run review [change] [--client codex|claude]

Both clients start it through run.sh, which runs it with the Python and OpenSpec versions pinned
in mise.toml and stops the agent with the reason when the hook cannot start or crashes.

Codex loads the project configuration only for a trusted project and runs its hooks only after
the user trusts their current definitions. Trust the project and its hooks when Codex asks.
Changing a hook command invalidates its previous approval. Run `mise run doctor --client codex`
to inspect native loading and trust; approve modified definitions with `/hooks` in Codex CLI
at the repository root. If an editor does not expose that approval, use the CLI and restart
the editor's agent session. The doctor never changes trust or starts a paid model call.
For linked worktrees, the doctor accepts hook sources from the current worktree or the repository's
main checkout, while still checking every configured command, its enabled state and its trust.
Hooks pass --client explicitly. Terminal actions use --client first, then AGENT_REVIEW_CLIENT,
and reject absent or invalid selection. Agent shell environments declare their own client.
Only the selected CLI must be installed and signed in; failure never switches clients.
Doctor checks executable availability, without a paid authentication or model probe.
Its Codex hook inspection starts `codex app-server`, which writes to the Codex home directory, so
inside the Codex sandbox it has to run outside the sandbox. Keep that directory out of the project's
writable roots: it holds the hook trust that the doctor checks.
Examples outside an agent: `mise run doctor --client claude` and
`mise run review support-codex-review-pipeline --client codex`.
Before a full review, every target change needs a valid test plan, its tests.md; scripts/test_plan.py
checks the selection without running anything it selects.
Automatic and manual implementation reviews measure each change from its proposal before
dispatching full reviewers. See openspec/config.yaml for the required Impact fields.
The plan gates intercept ExitPlanMode only in Claude Code; Codex runs the Stop gates.
Codex 0.164.0 needs persisted project trust to load a new clone's .codex/ layer; a command-line
trust override alone is insufficient. The project's chrome-devtools entry replaces the global one.
A linked worktree of this trusted repository starts without a separate project trust prompt.
Each worktree still needs its own .codex/ files: without them, Codex uses the global browser server.

Actions:
  session-start  SessionStart: tells the agent to load the communication skill in a fresh context.
  snapshot       UserPromptSubmit: remembers the request and the working tree it started from.
  plan           Reviews a plan before the user sees it.
  necessity      Checks a plan or an OpenSpec proposal: is the task needed, is there a much simpler option.
  diff           Reviews a finished change.
                 No AI review receives or reads generated files (`*.gen.*`) or the user API
                 contract `backend/api/openapi.yaml`, in the hooks and in `mise run review`: the
                 path lists leave them out, and every prompt tells the reviewer to exclude them from
                 `git diff`. Code-shape does not start for a turn that changed only them.
  architecture   Checks a plan or a change against docs/architecture.md and the architecture rules of the module docs.
  code-shape     Checks how code the request changed is split into files, functions and steps separated
                 by blank lines, and its names and comments, against AGENTS.md and the module docs.
                 Blocks violations in source, scripts and tests selected by is_code_path.
  documentation Checks changed documentation for information ownership, duplication and clarity.
                 Runs only for Markdown in docs/, repository-owned skills, hook prompts, READMEs
                 and AGENTS.md; OpenSpec and generated directories are excluded.
  interface      Checks the screens, dialogs and visible copy the request changed against the
                 product design skill (.agents/skills/product-design/SKILL.md). Runs when a .tsx file
                 other than a test or a test fixture, or a .css file under frontend/src/, or an interface dictionary,
                 changed; like documentation, it lists only the matching files this request changed.
  implementation Reviews each completed change edited in the request from its change baseline.
  proposal       Runs strict validation and reviews each completed proposal across its deltas.
                 Clarity reviews proposal.md first without the conversation. It then checks
                 wording across the change and stays separate on repeats.
                 Quick checks keep unfinished work and unrelated edits. Both full reviews
                 repeat only unresolved findings and subsequent edits. Neither runs verification.
  doctor         Reports whether Python, git, openspec and the selected reviewer CLI are found.
                 For Codex, also inspects the native hooks/list and config/read APIs without starting
                 a model: project hooks must be loaded, enabled and trusted, and features.hooks enabled.
                 Exits non-zero when a tool is missing or automatic hooks cannot run. A successful
                 manual review does not establish hook trust or prove automatic event dispatch.
  review [change]
                 Reviews the named or all completed changes, even after acceptance.
                 Uses each scoped patch, reads no hook payload and prints
                 a report for a person, and exits with 0 when everything accepted the change, 1 when
                 something did not and 2 when there is nothing to review. Its outcome is stored like the hook's, so the next Stop hook
                 repeats over its findings or skips an accepted state.

Both full reviews run within FULL_REVIEW_BUDGET_SECONDS from the hook's start.
All eligible reviewers run concurrently. Proposal validation has a total limit.
Each reviewer needs enough time left for its full timeout.

Review profiles and state:
  Claude uses Opus and Codex uses gpt-6.3-astra. Both use low effort for quick checks,
  including documentation, and medium effort for full and repeat reviews.
  Unsupported effort or unavailable models fail the review without lowering effort.
  Request snapshots and per-request counters retain their session-ID paths in the worktree's
  Git directory. Full acceptance and findings use client/profile/gate/change namespaces and are
  reusable across sessions of that profile. Identity includes model, both effort levels, prompt
  and schema digests, execution-policy version, and digests of Codex home, system and ancestor
  project configuration inputs. Digests store no configuration contents or credentials. An
  unrelated configuration edit can invalidate acceptance. Remote changes behind the same model
  alias are not detected; explicit manual review forces review even after acceptance.
  Old unscoped full-review state stays on disk and is never imported or used as a fallback.

Every review runs a separate read-only instance of its selected client. Claude uses plan
permissions, the restricted built-in tool and Git-command allowlist, disabled hooks and no session
persistence. Codex disables hooks, apps, multi-agent variants and plugins in the child, enumerates
configured MCP servers and installed plugin identities through JSON CLI listings, and disables
those servers and plugins individually. It uses read-only sandboxing, approval policy never and
an ephemeral session. The prompt goes through stdin; only its private final-answer file is parsed
and schema-validated. Metadata setup and execution share one timeout. Unsupported CLI restrictions
or managed-policy conflicts fail closed. Child restrictions never edit parent configuration.
AGENT_REVIEW_HOOK_ACTIVE=1 prevents nested hooks from replacing the initiating request snapshot.

Native read-only consultations during apply:
  Consult the active client with the full-review profile above and the same child restrictions.
  Supply the decision and relevant repository context on stdin. Advice is plain text: no review
  schema, acceptance state or consultation action is involved. The implementing agent considers
  the advice and owns the decision. Failure yields no advice and never selects the other client.

  Claude Code (run at the repository root, with the decision/context piped to stdin):
    env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID AGENT_REVIEW_HOOK_ACTIVE=1 \
      CLAUDE_CODE_EFFORT_LEVEL=medium claude --print --model opus --effort medium \
      --permission-mode plan --settings '{"disableAllHooks": true}' \
      --tools Read,Glob,Grep,Bash \
      --allowed-tools 'Read,Glob,Grep,Bash(git status *),Bash(git diff *),Bash(git log *),Bash(git show *),Bash(git ls-files *),Bash(git rev-parse *)' \
      --no-session-persistence --prompt-suggestions false

  Codex: first obtain `codex mcp list --json` and `codex plugin list --json` with hooks, apps and
  multi-agent features disabled and read-only/never settings, as get_codex_restrictions does.
  Do not print metadata, since it can contain credentials. Build an argument array named
  external_tool_overrides containing `-c 'mcp_servers={"<name>"={enabled=false},...}'` and
  `-c 'plugins={"<pluginId>"={enabled=false},...}'` with an entry for every configured server
  and installed plugin. Inline tables merge with configuration while preserving transport fields.
  Quote and escape names as TOML table keys; CLI dotted-key overrides treat quotes literally.
  At the repository root, pipe the decision/context to:
    env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID AGENT_REVIEW_HOOK_ACTIVE=1 \
      codex -c 'approval_policy="never"' -c 'sandbox_mode="read-only"' \
      --disable hooks --disable apps --disable enable_mcp_apps --disable multi_agent \
      --disable multi_agent_v2 --disable multi_agent_v2_dynamic_tools --disable plugins \
      "${external_tool_overrides[@]}" exec --sandbox read-only --ephemeral \
      --model gpt-6.3-astra -c 'model_reasoning_effort="medium"' -
  Bound metadata and the native consultation within the full-review timeout of 1800 seconds.
  If metadata or any restriction cannot be applied, stop the consultation and report that no
  advice was received. Decide from available evidence; ask only for something the user alone can
  supply. Never bypass project, hook or sandbox trust, and never modify the parent's permissions.
The review prompt lives in .agent-hooks/<action>-prompt.md, the shared part in common-prompt.md.
Quick checks also read quick-prompt.md. Full reviews send the preamble and only the assigned
role. Both stages share test-simplification-prompt.md. Partial retries include repeat instructions.
A review that could not run never accepts the result, and a missing openspec stops the agent.
"""

import argparse
import fnmatch
import hashlib
import json
import os
import re
import shutil
import signal
import subprocess
import sys
import time
from collections.abc import Callable, Iterable, Mapping, Sequence
from concurrent.futures import ThreadPoolExecutor
from dataclasses import dataclass, replace
from functools import cached_property
from pathlib import Path

from change_budget import USER_API_CONTRACT, check_change_budget, get_change_scope, get_tree
from codex_hooks import check_project_hooks
from codex_reviewer import run_codex_reviewer
from documentation import is_documentation_path
from interface import is_interface_path
from review_client import ReviewExecution, ReviewProfile, get_review_profile
from review_profile import get_review_profile_identity
from review_state import Finding, HookState, QuickReviewResult, is_finding_list, is_hook_state

AUTOMATIC_REVIEW_PREFIX = "AUTOMATIC REVIEW:"
MAX_REVISIONS = 15
MAX_FULL_REVIEW_REVISIONS = 15
MAX_STALLED_REPEATS = 2
REVIEWER_ERROR_PREFIX = "The automatic reviewer ("
CHECK_TIMEOUT_SECONDS = 900
CHECKS_TOTAL_TIMEOUT_SECONDS = 1800
KILLED_CHECK_OUTPUT_TIMEOUT_SECONDS = 10
# Both full review hooks have a 7200-second client timeout. The budget leaves 600 seconds for Git,
# openspec status, prompts and result handling, so the hook can report a timeout before the client kills it.
FULL_REVIEW_BUDGET_SECONDS = 6600
BUDGET_EXHAUSTED_ERROR = "the review time budget ran out before this reviewer started"
CHECK_OUTPUT_LINES = 80
OPENSPEC_TIMEOUT_SECONDS = 60
REVIEWER_ACTIVE_ENV = "AGENT_REVIEW_HOOK_ACTIVE"
HOOKS_DIR = Path(__file__).resolve().parent
GATES = (
    "plan",
    "necessity",
    "diff",
    "architecture",
    "code-shape",
    "documentation",
    "interface",
    "implementation",
    "proposal",
)
UNREVIEWED_FILE_PATTERNS = ("*.gen.*",)
UNREVIEWED_PATHS = (USER_API_CONTRACT,)
CODE_DIRS = ("backend/", "desktop/", "frontend/src/", "frontend/browser/", "website/")
CODE_SUFFIXES = (".go", ".ts", ".tsx", ".cjs", ".mjs")
TASK_PATTERN = re.compile(r"^\s*[-*] \[([ xX])\]", re.MULTILINE)


class MissingToolError(Exception):
    def __init__(self, tool: str) -> None:
        super().__init__(tool)
        self.tool = tool


@dataclass(frozen=True)
class Reviewer:
    is_full: bool
    schema_path: Path
    timeout_seconds: int


REVIEW_PROFILE: ReviewProfile
QUICK_REVIEWER = Reviewer(
    is_full=False,
    schema_path=HOOKS_DIR / "review-result.schema.json",
    timeout_seconds=540,
)
IMPLEMENTATION_REVIEWER = Reviewer(
    is_full=True,
    schema_path=HOOKS_DIR / "implementation-result.schema.json",
    timeout_seconds=1800,
)
PROPOSAL_REVIEWER = replace(
    IMPLEMENTATION_REVIEWER, schema_path=HOOKS_DIR / "proposal-result.schema.json"
)
OPENSPEC_PLANNING_COMMANDS = (
    "/opsx:propose",
    "/opsx:update",
)
# The repeat review reads the reply after a block, so the reply names the rejected findings,
# and the summary for the user waits until the review accepts the result.
FULL_REVIEW_REPLY_INSTRUCTION = (
    "Then finish the turn again with one short line about your fixes that names every rejected finding "
    "with the reason. Do not write the summary for the user yet: the hook asks for it once the review accepts the result. "
    "The repeat review checks the previous findings and the new edits."
)
HUMANIZER_CONTEXT = (
    "Mandatory first step: load the communication skill (.agents/skills/humanizer/SKILL.md) "
    "before any other action and apply it to all prose you write. "
    "Project rules: AGENTS.md."
)


@dataclass(frozen=True)
class Check:
    directory: str
    arguments: tuple[str, ...]


class TestPlanError(Exception):
    def __init__(self, message: str, *, selector_errors: int = 0) -> None:
        super().__init__(message)
        self.selector_errors = selector_errors


# The reviewed checkout's own parser decides, so the grammar matches the plan it reads.
TEST_PLAN_SCRIPT = Path("scripts") / "test_plan.py"
TEST_PLAN_CHECK_TIMEOUT_SECONDS = 30
# `test_plan.py list` prints this single line for a plan that selects nothing.
NOTHING_SELECTED = "none"
type TestPlanSelector = tuple[str, ...]


def get_checked_test_plan_selectors(root: Path, change_dir: Path) -> list[TestPlanSelector]:
    try:
        completed = subprocess.run(
            [sys.executable, str(root / TEST_PLAN_SCRIPT), "list", str(change_dir)],
            capture_output=True,
            text=True,
            timeout=TEST_PLAN_CHECK_TIMEOUT_SECONDS,
            check=False,
        )
    except (OSError, subprocess.TimeoutExpired) as error:
        raise TestPlanError(
            f"The test plan check of `{change_dir.name}` could not run: {error}"
        ) from None
    if completed.returncode != 0:
        try:
            selector_errors = max(0, int(completed.stdout.strip()))
        except ValueError:
            selector_errors = 0

        raise TestPlanError(
            completed.stderr.strip()
            or f"The test plan check of `{change_dir.name}` exited with {completed.returncode}",
            selector_errors=selector_errors,
        )

    lines = completed.stdout.splitlines()
    if lines == [NOTHING_SELECTED]:
        return []
    return [tuple(line.split("\t")) for line in lines if line]


def read_payload() -> dict[str, object]:
    try:
        value = json.load(sys.stdin)
    except json.JSONDecodeError, OSError:
        return {}
    return value if isinstance(value, dict) else {}


def get_field(payload: Mapping[str, object], *names: str) -> object:
    for name in names:
        value = payload.get(name)
        if value not in (None, ""):
            return value
    return None


def emit(value: Mapping[str, object]) -> None:
    json.dump(value, sys.stdout, ensure_ascii=False)
    sys.stdout.write("\n")


def run_git(root: Path, *args: str) -> bytes:
    return subprocess.run(
        ["git", *args],
        cwd=root,
        check=True,
        capture_output=True,
    ).stdout


def find_root(payload: dict[str, object]) -> Path:
    cwd = Path(str(get_field(payload, "workspaceRoot", "cwd") or Path.cwd())).resolve()
    try:
        return Path(run_git(cwd, "rev-parse", "--show-toplevel").decode().strip())
    except OSError, subprocess.CalledProcessError:
        return HOOKS_DIR.parent


def get_untracked_paths(root: Path) -> list[str]:
    try:
        output = run_git(root, "ls-files", "--others", "--exclude-standard", "-z")
    except OSError, subprocess.CalledProcessError:
        return []
    return [path for path in output.decode(errors="replace").split("\0") if path]


def get_changed_paths(root: Path, revision: str = "HEAD") -> set[str]:
    output = run_git(root, "diff", "--no-renames", "--name-only", "-z", revision, "--")
    return set(os.fsdecode(output).split("\0")[:-1]) | set(get_untracked_paths(root))


def get_request_paths(root: Path, request: HookState) -> set[str]:
    if "baseline_files" not in request or "revision" not in request:
        return set()
    pending = request["baseline_files"]
    paths = get_changed_paths(root, request["revision"])
    edited = get_paths_changed_since(pending, get_file_hashes(root, pending))
    return (paths - pending.keys()).union(edited)


def fingerprint(files: dict[str, str]) -> str:
    return hashlib.sha256(json.dumps(files, sort_keys=True).encode()).hexdigest()


def get_state_dir(root: Path) -> Path:
    try:
        git_dir = Path(run_git(root, "rev-parse", "--absolute-git-dir").decode().strip())
    except OSError, subprocess.CalledProcessError:
        git_dir = root / ".git"
    return git_dir / "agent-review-hooks"


def get_session_key(payload: dict[str, object]) -> str:
    session_id = get_field(payload, "session_id", "sessionId") or "unknown"
    return re.sub(r"[^A-Za-z0-9_.-]", "_", str(session_id))


def load_state(path: Path) -> HookState:
    try:
        value = json.loads(path.read_text())
    except OSError, json.JSONDecodeError:
        return {}
    return value if is_hook_state(value) else {}


def save_state(path: Path, state: HookState) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(".tmp")
    temporary.write_text(json.dumps(state, ensure_ascii=False))
    temporary.replace(path)


class Session:
    def __init__(self, root: Path, payload: dict[str, object]) -> None:
        self.root = root
        self.payload = payload
        reply = get_field(payload, "last_assistant_message", "lastAssistantMessage")
        self.reply = str(reply or "(not available)")
        self.state_dir = get_state_dir(root)
        self.key = get_session_key(payload)

    @property
    def request_path(self) -> Path:
        return self.state_dir / f"{self.key}.json"

    def gate_path(self, gate: str) -> Path:
        return self.state_dir / f"{self.key}.{gate}.json"

    def load_request(self) -> HookState:
        return load_state(self.request_path)

    def block(self, gate: str, reason: str) -> None:
        feedback = f"{AUTOMATIC_REVIEW_PREFIX} {gate}\n{reason}"
        path = self.gate_path(gate)
        state = load_state(path)
        state["feedback"] = hashlib.sha256(feedback.encode()).hexdigest()
        save_state(path, state)
        emit({"decision": "block", "reason": feedback})

    def consume_feedback(self, prompt: str) -> bool:
        gate = prompt.partition("\n")[0].removeprefix(AUTOMATIC_REVIEW_PREFIX).strip()
        if gate not in GATES:
            return False

        path = self.gate_path(gate)
        state = load_state(path)
        if state.pop("feedback", None) != hashlib.sha256(prompt.encode()).hexdigest():
            return False

        save_state(path, state)
        return True

    @cached_property
    def revisions(self) -> tuple[str, str]:
        def resolve(ref: str) -> str:
            return run_git(self.root, "rev-parse", "--revs-only", ref).decode().strip()

        head, develop = resolve("HEAD"), resolve("refs/heads/develop")
        return head, f"HEAD={head or 'unavailable'} develop={develop or 'unavailable'}"


def start_session() -> None:
    emit(
        {
            "hookSpecificOutput": {
                "hookEventName": "SessionStart",
                "additionalContext": HUMANIZER_CONTEXT,
            }
        }
    )


def snapshot(session: Session) -> None:
    prompt = str(get_field(session.payload, "prompt", "userPrompt") or "")
    request = session.load_request()
    session_id = get_field(session.payload, "session_id", "sessionId")
    turn = get_field(session.payload, "turn_id", "turnId")
    has_session = isinstance(session_id, str) and bool(session_id.strip())
    if not has_session or not isinstance(turn, str) or not turn.strip():
        turn = ""

    is_same_turn = has_session and request.get("turn_id") == turn
    if is_same_turn and session.consume_feedback(prompt):
        return

    revision, tips = session.revisions
    if is_same_turn and turn and "prompt" in request:
        request["prompt"] += f"\n\n{tips}\n{prompt}"
        save_state(session.request_path, request)
        return

    if not turn:
        prompt = f"Turn identity unavailable. Request context may be incomplete.\n{prompt}"

    if not revision:
        revision = run_git(session.root, "hash-object", "-t", "tree", os.devnull).decode().strip()

    pending = get_changed_paths(session.root, revision)
    save_state(
        session.request_path,
        {
            "revision": revision,
            "tree": get_tree(session.root, revision, pending) if pending else revision,
            "baseline_files": get_file_hashes(session.root, pending),
            "turn_id": turn,
            "prompt": f"{tips}\n{prompt}",
        },
    )

    for gate in GATES:
        try:
            session.gate_path(gate).unlink()
        except FileNotFoundError:
            pass


def has_command(request: HookState, commands: Sequence[str]) -> bool:
    prompt = str(request.get("prompt") or "").lower()
    return any(command in prompt for command in commands)


def get_active_changes(root: Path) -> list[Path]:
    changes_dir = root / "openspec" / "changes"
    if not changes_dir.is_dir():
        return []
    return sorted(
        path for path in changes_dir.iterdir() if path.is_dir() and path.name != "archive"
    )


def get_change_state_path(root: Path, gate: str, change_name: str) -> Path:
    identity = get_review_profile_identity(root, REVIEW_PROFILE)
    return get_state_dir(root) / REVIEW_PROFILE.client / identity / gate / f"{change_name}.json"


def read_plan(tool_input: object) -> str:
    if not isinstance(tool_input, dict):
        return ""
    plan = str(tool_input.get("plan") or "").strip()
    if plan:
        return plan
    try:
        return Path(str(tool_input.get("planFilePath") or "")).read_text().strip()
    except OSError:
        return ""


def build_review_prompt(
    session: Session, gate: str, paths: Sequence[str], revision: str = "", plan: str = ""
) -> str:
    request = session.load_request()
    instructions = "\n\n".join(
        [
            (HOOKS_DIR / "common-prompt.md").read_text(),
            (HOOKS_DIR / "quick-prompt.md").read_text(),
            (HOOKS_DIR / f"{gate}-prompt.md").read_text(),
        ]
    )
    baseline = revision or request.get("revision", "HEAD")
    patch = ""
    pending = set(paths) & request.get("baseline_files", {}).keys()
    if pending and not revision and "tree" in request:
        start = request["tree"]
        end = get_tree(session.root, start, pending)
        diff = run_git(session.root, "diff", "--no-ext-diff", "-U0", start, end)
        patch = "For pending files judge only this diff:\n" + diff.decode(errors="replace")
    changed_paths = format_paths(get_reviewed_paths(paths))
    # This builds a reviewer prompt, not an HTTP response.
    # nosemgrep: python.flask.security.audit.directly-returned-format-string.directly-returned-format-string
    return f"""{instructions}

Under review: {"plan" if plan else "scoped patch" if revision else "request edits"}
Repository root: {session.root}

User submissions in order:
<user_request>
{request.get("prompt") or "(not captured)"}
</user_request>
At review: {session.revisions[1]}

Candidate:
<candidate>
{plan or session.reply}
</candidate>

{get_unreviewed_files_note()}

Compare listed paths against {baseline} except where overridden below.
{patch}

Currently changed paths:
{changed_paths}
"""


def load_reviewer_output(text: str) -> dict[str, object]:
    value = json.loads(text)
    if isinstance(value, dict) and isinstance(value.get("structured_output"), dict):
        value = value["structured_output"]
    if not isinstance(value, dict):
        raise ValueError("the reviewer returned a non-object result")
    return value


def parse_review_result(value: dict[str, object]) -> QuickReviewResult:
    is_accepted = value.get("ok")
    reason = value.get("reason")
    if not isinstance(is_accepted, bool) or not isinstance(reason, str):
        raise ValueError("the reviewer result does not match the schema")
    return {"ok": is_accepted, "reason": reason}


def get_reviewer_environment() -> dict[str, str]:
    environment = os.environ.copy()
    environment[REVIEWER_ACTIVE_ENV] = "1"
    for name in ("CLAUDECODE", "CLAUDE_CODE_SESSION_ID"):
        environment.pop(name, None)
    return environment


def run_claude_reviewer(request: ReviewExecution) -> dict[str, object]:
    command = [
        "claude",
        "--print",
        "--model",
        request.model,
        "--effort",
        request.effort,
        "--permission-mode",
        "plan",
        # The reviewer loads this repository's hooks too, and its own turn must never be gated.
        "--settings",
        '{"disableAllHooks": true}',
        "--tools",
        "Read,Glob,Grep,Bash",
        "--allowed-tools",
        "Read,Glob,Grep,Bash(git status *),Bash(git diff *),Bash(git log *),Bash(git show *),"
        "Bash(git ls-files *),Bash(git rev-parse *)",
        "--no-session-persistence",
        "--prompt-suggestions",
        "false",
        "--output-format",
        "json",
        "--json-schema",
        request.schema_path.read_text(),
    ]
    environment = request.environment.copy()
    environment["CLAUDE_CODE_EFFORT_LEVEL"] = request.effort

    process = subprocess.run(
        command,
        cwd=request.root,
        input=request.prompt,
        text=True,
        capture_output=True,
        env=environment,
        timeout=request.timeout_seconds,
    )
    if process.returncode != 0:
        raise RuntimeError(
            process.stderr.strip()
            or process.stdout.strip()
            or f"claude exited with code {process.returncode}"
        )
    return load_reviewer_output(process.stdout)


def run_reviewer(root: Path, prompt: str, reviewer: Reviewer) -> dict[str, object]:
    request = ReviewExecution(
        root=root,
        prompt=prompt,
        client=REVIEW_PROFILE.client,
        model=REVIEW_PROFILE.model,
        effort=REVIEW_PROFILE.full_effort if reviewer.is_full else REVIEW_PROFILE.quick_effort,
        schema_path=reviewer.schema_path,
        timeout_seconds=reviewer.timeout_seconds,
        environment=get_reviewer_environment(),
    )
    answer = (
        run_codex_reviewer(request) if request.client == "codex" else run_claude_reviewer(request)
    )
    validate_review_answer(answer, json.loads(request.schema_path.read_text()))
    return answer


def validate_review_answer(answer: object, schema: object) -> None:
    if not isinstance(schema, dict):
        raise ValueError("the reviewer schema must be an object")
    kind = schema["type"]
    if kind == "object":
        if not isinstance(answer, dict) or set(answer) != set(schema["properties"]):
            raise ValueError("the reviewer result does not match the schema")
        for name, field in schema["properties"].items():
            validate_review_answer(answer[name], field)
    elif kind == "array":
        if not isinstance(answer, list):
            raise ValueError("the reviewer result does not match the schema")
        for item in answer:
            validate_review_answer(item, schema["items"])
    elif kind == "string":
        if not isinstance(answer, str) or ("enum" in schema and answer not in schema["enum"]):
            raise ValueError("the reviewer result does not match the schema")
    elif kind == "boolean" and not isinstance(answer, bool):
        raise ValueError("the reviewer result does not match the schema")


def describe_reviewer_error(error: object) -> str:
    message = str(error).strip()[-1200:] or "unknown reviewer error"
    return f"{REVIEWER_ERROR_PREFIX}{REVIEW_PROFILE.client}) could not run: {message}"


def review(root: Path, prompt: str) -> tuple[bool, str]:
    try:
        result = parse_review_result(run_reviewer(root, prompt, QUICK_REVIEWER))
    except (OSError, ValueError, RuntimeError, subprocess.TimeoutExpired) as error:
        return False, describe_reviewer_error(error)

    if result["ok"]:
        return True, result["reason"].strip()
    return False, result["reason"].strip() or "The reviewer rejected the result without a reason."


def gate_plan_tool(session: Session, gate: str) -> None:
    gate_path = session.gate_path(gate)
    state = load_state(gate_path)
    plan = read_plan(get_field(session.payload, "tool_input", "toolInput") or {})
    if plan:
        prompt = build_review_prompt(session, gate, [], plan=plan)
        is_accepted, reason = review(session.root, prompt)
    else:
        is_accepted, reason = (
            False,
            "ExitPlanMode carried no plan text, so the plan could not be reviewed.",
        )

    if is_accepted:
        save_state(gate_path, {"blocks": 0})
        emit({})
        return

    blocks = int(state.get("blocks") or 0) + 1
    save_state(gate_path, {"blocks": blocks})
    if blocks > MAX_REVISIONS:
        emit(
            {
                "continue": False,
                "stopReason": f"Automatic plan review ({gate}) still fails after {MAX_REVISIONS} revisions: {reason}",
            }
        )
        return

    denial = f"{AUTOMATIC_REVIEW_PREFIX} {gate}\n{reason}\nRevise the plan and show it again."
    emit(
        {
            "hookSpecificOutput": {
                "hookEventName": "PreToolUse",
                "permissionDecision": "deny",
                "permissionDecisionReason": denial,
            }
        }
    )


@dataclass(frozen=True)
class ReviewProgress:
    unresolved: int | str
    stage: str = ""
    unparsed_plans: int = 0
    has_replacement_outage: bool = False


def record_stop_block(gate_path: Path, progress: ReviewProgress, limit: int) -> str:
    state: HookState = load_state(gate_path)
    previous = state.get("unresolved")
    unresolved = progress.unresolved
    is_stalled = unresolved == previous
    if isinstance(unresolved, int) and isinstance(previous, int):
        is_stalled = (progress.unparsed_plans, unresolved) >= (
            state.get("unparsed_plans", 0),
            previous,
        )
        if progress.has_replacement_outage and unresolved == previous:
            is_stalled = False

    previous_stage = state.get("stage", progress.stage)
    is_earlier_stage = False
    if previous_stage != progress.stage:
        stage_order = {"change budget": 0, "test plans": 1, "validation": 2, "": 3}
        is_earlier_stage = stage_order[progress.stage] < stage_order.get(previous_stage, -1)
        is_stalled = is_earlier_stage

    stalled_repeats = (state.get("stalled_repeats") or 0) + 1 if is_stalled else 0
    blocks = (state.get("blocks") or 0) + 1
    if not is_earlier_stage:
        state = {
            "unresolved": unresolved,
            "stage": progress.stage,
            "unparsed_plans": progress.unparsed_plans,
        }

    state["blocks"] = blocks
    state["stalled_repeats"] = stalled_repeats
    save_state(gate_path, state)
    if stalled_repeats >= MAX_STALLED_REPEATS:
        return f"after {MAX_STALLED_REPEATS} repeats without progress"
    if blocks > limit:
        return f"after {limit} repeats"
    return ""


def gate_stop(session: Session, gate: str) -> None:
    request = session.load_request()
    paths = get_request_paths(session.root, request)
    for change in get_active_changes(session.root):
        prefix = f"{change.relative_to(session.root)}/"
        artifacts = {path for path in paths if path.startswith(prefix)}
        if gate == "necessity" and artifacts:
            state = load_state(get_change_state_path(session.root, "implementation", change.name))
            if "partial_findings" in state:
                paths -= artifacts
        if artifacts and is_unstarted(change) and is_planning_complete(session.root, change.name):
            paths -= artifacts
        elif is_implemented(change) and not has_command(request, OPENSPEC_PLANNING_COMMANDS):
            paths -= artifacts
            try:
                paths.difference_update(get_change_scope(change)[1])
            except OSError, ValueError:
                continue

    if gate == "necessity":
        pattern = r"openspec/changes/(?!archive/)[^/]+/((proposal|design)\.md|specs/.+)"
        paths = set(filter(re.compile(pattern).fullmatch, paths))
    predicate = CONTENT_GATE_PATH_PREDICATES.get(gate, is_reviewed_path)
    selected = sorted(path for path in paths if is_reviewed_path(path) and predicate(path))
    gate_path = session.gate_path(gate)
    file_digest = fingerprint(get_file_hashes(session.root, selected))
    tips = session.revisions[1] if selected and gate == "diff" else ""
    digest = fingerprint({"files": file_digest, "request": request.get("prompt", ""), "tips": tips})
    if not selected or load_state(gate_path).get("accepted") == digest:
        emit({})
        return

    prompt = build_review_prompt(session, gate, selected)
    is_accepted, reason = review(session.root, prompt)

    is_unavailable = reason.startswith(REVIEWER_ERROR_PREFIX)
    if is_accepted:
        save_state(gate_path, {"blocks": 0, "accepted": digest})
        emit({"systemMessage": reason} if reason else {})
        return

    progress = ReviewProgress("" if is_unavailable else reason)
    limit_reason = record_stop_block(gate_path, progress, MAX_REVISIONS)
    if limit_reason:
        emit(
            {
                "continue": False,
                "stopReason": f"Automatic review ({gate}) still fails {limit_reason}: {reason}",
                "systemMessage": f"Automatic review ({gate}) reached its revision limit. The result was not accepted.",
            }
        )
        return

    if is_unavailable:
        instruction = "Retry the unavailable review. Change files only for a verified finding."
    else:
        subject = "OpenSpec proposal" if gate == "necessity" else "finished change"
        instruction = (
            f"Fix only verified blockers in the {subject}. Leave advice optional. Then give the user "
            "a summary of the final state, without retelling this review, its findings or your fixes. "
            "The review will repeat."
        )
    session.block(gate, f"{reason}\n{instruction}")


def get_task_marks(change_dir: Path) -> list[str]:
    try:
        return TASK_PATTERN.findall((change_dir / "tasks.md").read_text())
    except OSError:
        return []


def is_implemented(change_dir: Path) -> bool:
    marks = get_task_marks(change_dir)
    return bool(marks) and " " not in marks


def is_unstarted(change_dir: Path) -> bool:
    marks = get_task_marks(change_dir)
    return bool(marks) and all(mark == " " for mark in marks)


# The CLI decides whether the artifacts are complete: it knows the change's schema, an optional
# design.md and skip_specs. A CLI that cannot start raises MissingToolError, because skipping
# the proposal review would let an unreviewed proposal pass silently.
def is_planning_complete(root: Path, change_name: str) -> bool:
    try:
        process = subprocess.run(
            ["openspec", "status", "--change", change_name, "--json"],
            cwd=root,
            text=True,
            errors="replace",
            capture_output=True,
            timeout=OPENSPEC_TIMEOUT_SECONDS,
        )
    except OSError as error:
        raise MissingToolError("openspec") from error
    except subprocess.TimeoutExpired:
        return False
    try:
        status = json.loads(process.stdout)
    except json.JSONDecodeError:
        return False
    return (
        process.returncode == 0
        and isinstance(status, dict)
        and status.get("isPlanningComplete") is True
    )


def get_file_hashes(root: Path, relative_paths: Iterable[str]) -> dict[str, str]:
    hashes = {}
    for relative_path in relative_paths:
        try:
            path = root / relative_path
            content = os.fsencode(os.readlink(path)) if path.is_symlink() else path.read_bytes()
            mode = path.lstat().st_mode & 0o170100
            hashes[relative_path] = f"{mode:o}:{hashlib.sha256(content).hexdigest()}"
        except OSError:
            hashes[relative_path] = "missing"
    return hashes


def get_paths_changed_since(
    reviewed_files: dict[str, str], current_files: dict[str, str]
) -> list[str]:
    paths = set(reviewed_files) | set(current_files)
    return sorted(path for path in paths if reviewed_files.get(path) != current_files.get(path))


def get_change_file_hashes(root: Path, change_dir: Path) -> dict[str, str]:
    paths = sorted(path for path in change_dir.rglob("*") if path.is_file())
    return get_file_hashes(root, [str(path.relative_to(root)) for path in paths])


def is_code_path(path: str) -> bool:
    return is_reviewed_path(path) and path.startswith(CODE_DIRS) and path.endswith(CODE_SUFFIXES)


# These gates start only when the request changed a file their predicate matches.
CONTENT_GATE_PATH_PREDICATES: dict[str, Callable[[str], bool]] = {
    "code-shape": is_code_path,
    "documentation": is_documentation_path,
    "interface": is_interface_path,
}


def is_reviewed_path(path: str) -> bool:
    file_name = Path(path).name
    return path not in UNREVIEWED_PATHS and not any(
        fnmatch.fnmatch(file_name, pattern) for pattern in UNREVIEWED_FILE_PATTERNS
    )


def get_reviewed_paths(paths: Iterable[str]) -> list[str]:
    return [path for path in paths if is_reviewed_path(path)]


def get_unreviewed_files_note() -> str:
    excluded = [f"`{pattern}`" for pattern in UNREVIEWED_FILE_PATTERNS]
    excluded += [f"`{path}`" for path in UNREVIEWED_PATHS]
    pathspecs = [f"':(exclude,glob)**/{pattern}'" for pattern in UNREVIEWED_FILE_PATTERNS]
    pathspecs += [f"':(exclude){path}'" for path in UNREVIEWED_PATHS]
    return (
        f"Never inspect or report {', '.join(excluded)}. Limit git diff to the listed paths "
        f"and append {' '.join(pathspecs)}. Read untracked files directly."
    )


def get_output_tail(output: str | bytes | None) -> str:
    if isinstance(output, bytes):
        output = output.decode(errors="replace")
    return "\n".join((output or "").rstrip().splitlines()[-CHECK_OUTPUT_LINES:]) or "(no output)"


# `mise` starts bash, bash starts `go test`, and `go test` starts test binaries that hold a test slot
# database and containers. Each check runs in its own process group, so a timeout kills them all.
def stop_process_group(process: subprocess.Popen[str]) -> str | bytes | None:
    try:
        os.killpg(process.pid, signal.SIGKILL)
    except ProcessLookupError:
        pass
    try:
        return process.communicate(timeout=KILLED_CHECK_OUTPUT_TIMEOUT_SECONDS)[0]
    except subprocess.TimeoutExpired as error:
        # A descendant that left the group still holds the pipe, so the output read so far is all there is.
        # TimeoutExpired carries it as bytes even for a text-mode process; get_output_tail decodes it.
        assert process.stdout is not None
        process.stdout.close()
        process.wait()
        return error.output


def run_checks(
    root: Path,
    checks: Sequence[Check],
    check_timeout_seconds: float = CHECK_TIMEOUT_SECONDS,
    total_timeout_seconds: float = CHECKS_TOTAL_TIMEOUT_SECONDS,
) -> list[str]:
    deadline = time.monotonic() + total_timeout_seconds
    failures: list[str] = []
    for check in checks:
        command = f"`{' '.join(check.arguments)}` in `{check.directory}`"
        remaining_seconds = deadline - time.monotonic()
        if remaining_seconds <= 0:
            failures.append(
                f"{command} did not start within the total limit of {total_timeout_seconds} seconds for all checks."
            )
            continue

        if check_timeout_seconds <= remaining_seconds:
            timeout_seconds, exceeded_limit = (
                check_timeout_seconds,
                f"its limit of {check_timeout_seconds} seconds per check",
            )
        else:
            timeout_seconds, exceeded_limit = (
                remaining_seconds,
                f"the total limit of {total_timeout_seconds} seconds for all checks",
            )

        try:
            # The hooks run on Python 3.6 or newer.
            # nosemgrep: python.lang.compatibility.python36.python36-compatibility-Popen1
            process = subprocess.Popen(
                list(check.arguments),
                cwd=root / check.directory,
                text=True,
                errors="replace",
                stdout=subprocess.PIPE,
                stderr=subprocess.STDOUT,
                start_new_session=True,
            )
        except OSError as error:
            failures.append(f"{command} could not start: {error}")
            continue

        try:
            output = process.communicate(timeout=timeout_seconds)[0]
        except subprocess.TimeoutExpired:
            output = stop_process_group(process)
            failures.append(
                f"{command} did not finish within {exceeded_limit} and was stopped with every process it started.\n\nEnd of output:\n{get_output_tail(output)}"
            )
            continue

        if process.returncode != 0:
            failures.append(
                f"{command} exited with code {process.returncode}.\n\nEnd of output:\n{get_output_tail(output)}"
            )

    return failures


@dataclass(frozen=True)
class ReviewTarget:
    change_dir: Path
    state: HookState
    accepted: str
    files: dict[str, str]
    revision: str = ""


@dataclass(frozen=True)
class FullReview:
    gate: str
    title: str
    subject: str
    reviewer: Reviewer
    categories: tuple[str, ...]
    non_blocking_categories: tuple[str, ...]
    summary_categories: tuple[str, ...]
    category_notes: dict[str, str]
    roles: dict[str, tuple[str, ...]]
    should_review_interface: Callable[[ReviewTarget, Sequence[TestPlanSelector]], bool]
    select_targets: Callable[[Session], list[ReviewTarget]]
    get_checks: Callable[[Path, Sequence[ReviewTarget]], list[Check]] | None
    block_instruction: str
    optional_findings_title: str
    summary_instruction: str
    should_always_ask_for_summary: bool
    repeat_limit_note: str


@dataclass(frozen=True)
class ReviewJob:
    change_name: str
    role: str
    prompt: str
    allowed: tuple[str, ...]


def format_paths(paths: Sequence[str]) -> str:
    return "\n".join(f"- {path}" for path in paths) or "- none"


def format_findings(full_review: FullReview, findings: Sequence[Finding]) -> str:
    order = {category: index for index, category in enumerate(full_review.categories)}
    lines = []
    for finding in sorted(findings, key=lambda finding: order[finding["category"]]):
        note = full_review.category_notes.get(finding["category"], "")
        lines.append(f"- [{finding['category']}]{note} {finding['file']}: {finding['summary']}")
    return "\n".join(lines)


def get_blockers(
    full_review: FullReview, findings: Sequence[Finding]
) -> dict[tuple[str, str], Finding]:
    return {
        (finding["file"], finding["summary"]): finding
        for finding in findings
        if finding["category"] not in full_review.non_blocking_categories
    }


def get_role_instructions(gate: str, role: str) -> str:
    sections = (HOOKS_DIR / f"{gate}-prompt.md").read_text().split("\n### Role: ")[1:]
    for section in sections:
        if section.startswith(role + "\n"):
            if role == "simplification":
                section += (HOOKS_DIR / "test-simplification-prompt.md").read_text()
            return "### Role: " + section.strip()
    raise ValueError(f"Missing {gate} review instructions for {role}")


def build_full_review_prompt(
    session: Session, full_review: FullReview, change_dir: Path, role: str, details: str
) -> str:
    request = session.load_request()
    instructions = "\n\n".join(
        [
            (HOOKS_DIR / "common-prompt.md").read_text(),
            (HOOKS_DIR / f"{full_review.gate}-prompt.md")
            .read_text()
            .split("\n### Role: ", 1)[0]
            .strip(),
            get_role_instructions(full_review.gate, role),
        ]
    )
    # This builds a reviewer prompt, not an HTTP response.
    # nosemgrep: python.flask.security.audit.directly-returned-format-string.directly-returned-format-string
    return f"""{instructions}

OpenSpec change: {change_dir.relative_to(session.root)}
Role: {role}
Repository root: {session.root}

{get_unreviewed_files_note()}

User submissions in order:
<user_request>
{request.get("prompt") or "(not captured)"}
</user_request>
At review: {session.revisions[1]}

Agent response:
<candidate>
{session.reply}
</candidate>

{details}
"""


def build_clarity_prompt(proposal: Path, repeat_details: str) -> str:
    instructions = (HOOKS_DIR / "clarity-prompt.md").read_text()
    return f"""{instructions}
Role: clarity
Proposal: {proposal}
{get_unreviewed_files_note()}

{repeat_details}"""


def format_repeat_details(full_review: FullReview, target: ReviewTarget, role: str) -> str:
    previous = target.state["reviewed_files_by_role"][role]
    changed_since_review = get_paths_changed_since(previous, target.files)
    findings = format_findings(full_review, target.state["partial_findings"][role]) or "- none"
    return (
        f"Previous review findings:\n{findings}\n\n"
        f"Paths changed after the previous review:\n"
        f"{format_paths(get_reviewed_paths(changed_since_review))}"
    )


def build_review_jobs(
    session: Session,
    full_review: FullReview,
    target: ReviewTarget,
    selectors: Sequence[TestPlanSelector],
) -> list[ReviewJob]:
    change_dir = target.change_dir
    previous = target.state.get("reviewed_files_by_role", {})
    partial = target.state.get("partial_findings", {})
    retry = {role for role, issues in partial.items() if issues}
    retry.update(target.state.get("unavailable_roles", []))
    roles = full_review.roles.copy()
    if "interface" not in retry and not full_review.should_review_interface(target, selectors):
        del roles["interface"]
    if "repeat review" in previous:
        allowed = {issue["category"] for issue in partial["repeat review"]}
        roles = {"repeat review": tuple(sorted(allowed.union(*roles.values())))}

    if full_review.gate == "proposal":
        roles["clarity"] = ("gap", "minor")

    paths = get_reviewed_paths(sorted(target.files))
    scope = f"git diff {target.revision} -- <listed paths>" if target.revision else "Change files"
    details = f"{scope}:\n{format_paths(paths)}"
    code = [path for path in paths if is_code_path(path)]
    if target.revision and (code or "code-shape" in retry):
        roles["code-shape"] = ()

    jobs = []
    for role, allowed in roles.items():
        instructions = ""
        if role in previous:
            if previous[role] == target.files and role not in retry:
                continue

            instructions = format_repeat_details(full_review, target, role)
            if role not in ("repeat review", "code-shape", "clarity"):
                repeat = get_role_instructions(full_review.gate, "repeat review")
                instructions = f"Repeat only your assignment.\n{repeat}\n{instructions}"

        categories = allowed + full_review.non_blocking_categories
        if role == "clarity":
            proposal = change_dir.relative_to(session.root) / "proposal.md"
            prompt = build_clarity_prompt(proposal, instructions)
            categories = allowed
        elif role == "code-shape":
            prompt = build_review_prompt(session, role, code, target.revision)
            prompt += instructions
        else:
            context = f"Allowed blockers: {', '.join(allowed)}\n{details}\n{instructions}"
            prompt = build_full_review_prompt(session, full_review, change_dir, role, context)

        jobs.append(ReviewJob(change_dir.name, role, prompt, categories))

    return jobs


def parse_findings(job: ReviewJob, value: dict[str, object]) -> list[Finding]:
    findings = value.get("findings")
    if not is_finding_list(findings):
        raise ValueError("the reviewer result does not match the schema")

    for finding in findings:
        if finding["category"] not in job.allowed:
            raise ValueError(f"invalid category for {job.role}")
    return findings


def run_review_job(
    root: Path, full_review: FullReview, job: ReviewJob, deadline: float
) -> tuple[list[Finding], str | None]:
    reviewer = QUICK_REVIEWER if job.role == "code-shape" else full_review.reviewer
    if deadline - time.monotonic() < reviewer.timeout_seconds:
        return [], describe_reviewer_error(BUDGET_EXHAUSTED_ERROR)
    if job.role == "code-shape":
        accepted, reason = review(root, job.prompt)
        if reason.startswith(REVIEWER_ERROR_PREFIX):
            return [], reason
        category = "minor" if accepted else "code-shape"
        issue = Finding(category=category, file=job.change_name, summary=reason)
        return [issue] if reason else [], None

    try:
        return parse_findings(job, run_reviewer(root, job.prompt, reviewer)), None
    except (OSError, ValueError, RuntimeError, subprocess.TimeoutExpired) as error:
        return [], describe_reviewer_error(error)


@dataclass(frozen=True)
class FullReviewOutcome:
    is_accepted: bool
    report: str
    block_instruction: str = ""
    has_summary_findings: bool = False
    progress: ReviewProgress = ReviewProgress(0)


def block_full_review(
    session: Session, full_review: FullReview, outcome: FullReviewOutcome
) -> None:
    limit_reason = record_stop_block(
        session.gate_path(full_review.gate), outcome.progress, MAX_FULL_REVIEW_REVISIONS
    )
    if limit_reason:
        emit(
            {
                "continue": False,
                "stopReason": f"{full_review.title} still fails {limit_reason}.{full_review.repeat_limit_note}\n\n{outcome.report}",
                "systemMessage": f"{full_review.title} reached its repeat limit. The result was not accepted.",
            }
        )
        return

    session.block(full_review.gate, f"{outcome.report}\n\n{outcome.block_instruction}")


def run_full_review(
    session: Session,
    full_review: FullReview,
    targets: Sequence[ReviewTarget],
    deadline: float,
) -> FullReviewOutcome:
    if full_review.gate != "implementation":
        return review_targets(session, full_review, targets, deadline)

    budgets = [check_change_budget(session.root, target.change_dir) for target in targets]
    totals = "\n".join(report for report, _ in budgets)
    failures = sum(not accepted for _, accepted in budgets)
    if failures:
        for target, (_, accepted) in zip(targets, budgets, strict=True):
            if not accepted and "accepted" in target.state:
                target.state.pop("accepted")
                save_state(
                    get_change_state_path(session.root, full_review.gate, target.change_dir.name),
                    target.state,
                )

        return FullReviewOutcome(
            False,
            totals,
            "Resolve the change budget. " + FULL_REVIEW_REPLY_INSTRUCTION,
            progress=ReviewProgress(failures, stage="change budget"),
        )

    outcome = review_targets(session, full_review, targets, deadline)
    return replace(outcome, report=f"{totals}\n\n{outcome.report}".rstrip())


def review_targets(
    session: Session,
    full_review: FullReview,
    targets: Sequence[ReviewTarget],
    deadline: float,
) -> FullReviewOutcome:
    root = session.root
    selectors_by_change: dict[Path, list[TestPlanSelector]] = {}
    plan_errors: list[TestPlanError] = []
    for target in targets:
        try:
            selectors_by_change[target.change_dir] = get_checked_test_plan_selectors(
                root, target.change_dir
            )
        except TestPlanError as error:
            plan_errors.append(error)

    if plan_errors:
        diagnostics = "\n\n".join(str(error) for error in plan_errors)
        return FullReviewOutcome(
            False,
            f"{diagnostics}\n\nNo check or reviewer ran.",
            "Fix the test plan. " + FULL_REVIEW_REPLY_INSTRUCTION,
            progress=ReviewProgress(
                sum(error.selector_errors for error in plan_errors),
                stage="test plans",
                unparsed_plans=sum(error.selector_errors == 0 for error in plan_errors),
            ),
        )

    checks = full_review.get_checks(root, targets) if full_review.get_checks else []
    if checks:
        checks_timeout_seconds = min(
            CHECKS_TOTAL_TIMEOUT_SECONDS, max(deadline - time.monotonic(), 0)
        )
        check_failures = run_checks(root, checks, total_timeout_seconds=checks_timeout_seconds)
        if check_failures:
            diagnostics = "\n\n".join(check_failures)
            return FullReviewOutcome(
                False,
                f"{diagnostics}\n\nNo reviewer ran.",
                "Fix the failure. " + FULL_REVIEW_REPLY_INSTRUCTION,
                progress=ReviewProgress(len(check_failures), stage="validation"),
            )

    jobs = [
        job
        for target in targets
        for job in build_review_jobs(
            session, full_review, target, selectors_by_change[target.change_dir]
        )
    ]
    with ThreadPoolExecutor(max_workers=len(jobs)) as review_executor:
        results = list(
            review_executor.map(lambda job: run_review_job(root, full_review, job, deadline), jobs)
        )

    reports = []
    blockers = 0
    known_blockers = 0
    unavailable = 0
    has_recovered_reviewer = False
    has_new_outage = False
    has_summary_findings = False
    for target in targets:
        change_name = target.change_dir.name
        role_results = {
            job.role: result
            for job, result in zip(jobs, results, strict=True)
            if job.change_name == change_name
        }
        for role, files in target.state.get("reviewed_files_by_role", {}).items():
            if files == target.files and role not in role_results:
                role_results[role] = (target.state.get("partial_findings", {}).get(role, []), None)
        findings: list[Finding] = []
        for issues, _ in role_results.values():
            start = len(findings)
            findings.extend(issue for issue in issues if issue not in findings)
            issues[:] = findings[start:]
        failures = {role: error for role, (_, error) in role_results.items() if error}
        reported_blockers = get_blockers(full_review, findings)
        blocker_count = len(reported_blockers)
        blockers += blocker_count
        previously_unavailable = set(target.state.get("unavailable_roles", []))
        has_recovered_reviewer |= bool(
            previously_unavailable.intersection(role_results) - failures.keys()
        )
        has_new_outage |= bool(failures.keys() - previously_unavailable)

        lines = [format_findings(full_review, findings)]
        if isinstance(session, ManualSession) and has_interface_files(target, ()):
            if "interface" in failures or "repeat review" in failures:
                lines.append("interface unavailable")
            elif any(issue["category"] == "interface" for issue in findings):
                lines.append("interface blocked")
            else:
                lines.append("interface accepted")
        state_path = get_change_state_path(root, full_review.gate, change_name)
        if failures:
            unavailable += 1
            previous_findings = target.state.get("partial_findings", {})
            partial_findings = {
                role: [item for item in previous_findings.get(role, []) if item not in findings]
                if role in failures
                else role_findings
                for role, (role_findings, _) in role_results.items()
            }
            previous_files = target.state.get("reviewed_files_by_role", {})
            reviewed_files_by_role = {
                role: previous_files[role] if role in failures else target.files
                for role in role_results
                if role not in failures or role in previous_files
            }
            pending_findings = [finding for role in failures for finding in partial_findings[role]]
            pending_blockers = [
                finding
                for key, finding in get_blockers(full_review, pending_findings).items()
                if key not in reported_blockers
            ]
            known_blockers += blocker_count + len(pending_blockers)
            save_state(
                state_path,
                {
                    "partial_findings": partial_findings,
                    "reviewed_files_by_role": reviewed_files_by_role,
                    "unavailable_roles": list(failures),
                },
            )
            lines.append("Review unavailable:\n" + "\n".join(dict.fromkeys(failures.values())))
            if pending_blockers:
                lines.append(
                    "Confirmed blockers pending recheck:\n"
                    + format_findings(full_review, pending_blockers)
                )
        elif blocker_count:
            known_blockers += blocker_count
            independent_role = "clarity" if full_review.gate == "proposal" else "code-shape"
            independent = role_results.get(independent_role, ([], None))[0]
            joint = [issue for issue in findings if issue not in independent]
            groups = {"repeat review": joint, independent_role: independent}
            reviewed = dict.fromkeys(groups, target.files)
            save_state(state_path, {"partial_findings": groups, "reviewed_files_by_role": reviewed})
        else:
            save_state(state_path, {"accepted": target.accepted})

        has_summary_findings = has_summary_findings or any(
            finding["category"] in full_review.summary_categories for finding in findings
        )
        if any(lines):
            reports.append(f"Change `{change_name}`:\n" + "\n".join(line for line in lines if line))

    report = "\n\n".join(reports)
    if blockers or unavailable:
        return FullReviewOutcome(
            False,
            f"{full_review.title} did not accept the {full_review.subject}.\n\n{report}",
            full_review.block_instruction
            if blockers
            else "Retry the unavailable review. Change files only for a verified finding.",
            progress=ReviewProgress(
                known_blockers + unavailable,
                has_replacement_outage=has_recovered_reviewer and has_new_outage,
            ),
        )
    return FullReviewOutcome(True, report, has_summary_findings=has_summary_findings)


def gate_full_review(session: Session, full_review: FullReview, deadline: float) -> None:
    targets = full_review.select_targets(session)
    if not targets:
        emit({})
        return

    outcome = run_full_review(session, full_review, targets, deadline)
    if not outcome.is_accepted:
        block_full_review(session, full_review, outcome)
        return

    gate_path = session.gate_path(full_review.gate)
    previous_blocks = int(load_state(gate_path).get("blocks") or 0)
    save_state(gate_path, {"blocks": 0})
    # After fix rounds the agent's last response covers only the fixes, and before the review it could
    # not know the outcome, so the agent writes the summary of the whole work in a separate turn.
    if full_review.should_always_ask_for_summary or previous_blocks or outcome.has_summary_findings:
        optional_findings = (
            f"\n\n{full_review.optional_findings_title}:\n\n{outcome.report}"
            if outcome.report
            else ""
        )
        session.block(
            full_review.gate,
            f"{full_review.title} accepted the {full_review.subject}.{optional_findings}\n\n{full_review.summary_instruction}",
        )
        return

    if outcome.report:
        emit(
            {
                "systemMessage": f"{full_review.title} accepted the {full_review.subject}. {full_review.optional_findings_title}:\n\n{outcome.report}"
            }
        )
        return
    emit({})


def implementation_targets(
    root: Path, changes: Iterable[Path], paths: set[str] | None = None
) -> list[ReviewTarget]:
    targets = []
    for change in changes:
        prefix = f"{change.relative_to(root)}/"
        try:
            revision, owned, _ = get_change_scope(change)
        except OSError, ValueError:
            revision, owned = "", set()

        if paths is not None and not any(p in owned or p.startswith(prefix) for p in paths):
            continue
        files = get_change_file_hashes(root, change)
        try:
            changed = get_changed_paths(root, revision) if revision else set()
            scoped = (path for path in changed if path in owned or path.startswith(prefix))
            files.update(get_file_hashes(root, scoped))
        except subprocess.CalledProcessError:
            revision = ""
        state = load_state(get_change_state_path(root, "implementation", change.name))
        digest = fingerprint(files)
        if paths is None or state.get("accepted") != digest:
            targets.append(ReviewTarget(change, state, digest, files, revision))
    return targets


def select_implementation_targets(session: Session) -> list[ReviewTarget]:
    request = session.load_request()
    if has_command(request, OPENSPEC_PLANNING_COMMANDS):
        return []

    paths = get_request_paths(session.root, request)
    changes = filter(is_implemented, get_active_changes(session.root))
    return implementation_targets(session.root, changes, paths)


def select_proposal_targets(session: Session) -> list[ReviewTarget]:
    root = session.root
    paths = get_request_paths(root, session.load_request())
    targets = []
    for change_dir in get_active_changes(root):
        prefix = f"{change_dir.relative_to(root)}/"
        if not any(path.startswith(prefix) for path in paths) or not is_unstarted(change_dir):
            continue

        files = get_change_file_hashes(root, change_dir)
        accepted = fingerprint(files)
        state = load_state(get_change_state_path(root, "proposal", change_dir.name))
        if state.get("accepted") == accepted or not is_planning_complete(root, change_dir.name):
            continue
        targets.append(ReviewTarget(change_dir, state, accepted, files))
    return targets


def get_proposal_checks(root: Path, targets: Sequence[ReviewTarget]) -> list[Check]:
    return [
        Check(".", ("openspec", "validate", target.change_dir.name, "--strict"))
        for target in targets
    ]


def has_interface_files(target: ReviewTarget, _selectors: Sequence[TestPlanSelector]) -> bool:
    return any(map(is_interface_path, get_reviewed_paths(target.files)))


def has_interface_test_plan(_target: ReviewTarget, selectors: Sequence[TestPlanSelector]) -> bool:
    return any(
        selector[0] == "frontend" or selector == ("suite", "browser-ui") for selector in selectors
    )


IMPLEMENTATION_REVIEW = FullReview(
    gate="implementation",
    title="Full implementation review",
    subject="change",
    reviewer=IMPLEMENTATION_REVIEWER,
    categories=(
        "code-shape",
        "bug",
        "spec_mismatch",
        "missing_test",
        "test_design",
        "simplify",
        "architecture",
        "comment",
        "docs",
        "interface",
        "baseline",
        "scope",
        "minor",
    ),
    non_blocking_categories=("comment", "baseline", "scope", "minor"),
    summary_categories=(),
    category_notes={
        "comment": " (optional)",
        "baseline": " (pre-existing, report separately)",
        "scope": " (the user decides)",
        "minor": " (optional)",
    },
    roles={
        "correctness": ("bug", "spec_mismatch"),
        "architecture": ("architecture",),
        "documentation and tasks": ("docs",),
        "tests": ("bug", "missing_test", "test_design"),
        "simplification": ("simplify",),
        "interface": ("interface",),
    },
    should_review_interface=has_interface_files,
    select_targets=select_implementation_targets,
    get_checks=None,
    block_instruction="Resolve each verified blocker without asking the user. Fix the cause once for all variants. "
    "On a spec mismatch, pick the right side and fix the other one, including the change's delta spec. "
    "On an architecture finding, move the code to follow docs/architecture.md, "
    "or change docs/architecture.md in the same change when the rule itself is wrong. "
    "On an interface finding, simplify the interface as the finding says, and update the delta spec "
    "and the screen sketch that describe the old interface. "
    "For test_design and simplify, fix the problem while preserving agreed behavior and regression coverage. "
    "Reject unsupported demands with evidence. Leave new guarantees to the user. Report pre-existing issues separately. "
    "Retry an unavailable review without treating its error as a finding. "
    + FULL_REVIEW_REPLY_INSTRUCTION,
    optional_findings_title="Change size and optional findings",
    summary_instruction="Do not change files any more. Write the user the full summary of the change. "
    "Open it by saying that the automatic review passed and accepted the change in its current state. "
    "Then say what was done for the change's tasks, which decisions were made, which checks passed, "
    "which advice remains open and the next step. Omit review history and lists of fixes.",
    should_always_ask_for_summary=True,
    repeat_limit_note=" The edits stay in the working tree, but the change is not accepted. "
    "Once the cause is fixed, `mise run review` runs the whole review again.",
)
PROPOSAL_REVIEW = FullReview(
    gate="proposal",
    title="Full proposal review",
    subject="proposal",
    reviewer=PROPOSAL_REVIEWER,
    categories=("gap", "mismatch", "tasks", "test_design", "simplify", "scope", "minor"),
    non_blocking_categories=("scope", "minor"),
    summary_categories=("scope",),
    category_notes={"scope": " (the user decides)", "minor": " (optional)"},
    roles={
        "requirements": ("gap", "mismatch", "tasks"),
        "architecture": ("mismatch",),
        "tests": ("test_design",),
        "simplification": ("simplify",),
        "interface": ("gap", "simplify"),
    },
    should_review_interface=has_interface_test_plan,
    select_targets=select_proposal_targets,
    get_checks=get_proposal_checks,
    block_instruction="Resolve every gap, mismatch, tasks, test_design and simplify finding yourself, without asking the user: "
    "fix the artifacts once per cause. Reject unsupported demands with evidence. Preserve the scenario when revising a test. "
    "Do not apply scope findings. Changes to agreed scope need the user's consent and belong in the summary. "
    "Minor findings are optional. If a reviewer could not run, find the cause of the failure. "
    + FULL_REVIEW_REPLY_INSTRUCTION,
    optional_findings_title="Findings that do not block the turn",
    summary_instruction="Do not change files any more. Write the user a summary of the proposal as if there had been no review: "
    "what is proposed and which decisions were made. "
    "Leave out review rounds, findings and the fixes made for them. "
    "List each scope finding separately and explain what the user gains or gives up and how the work changes. The user decides. "
    "End with the next step.",
    should_always_ask_for_summary=False,
    repeat_limit_note="",
)
FULL_REVIEWS = {
    full_review.gate: full_review for full_review in (IMPLEMENTATION_REVIEW, PROPOSAL_REVIEW)
}


MANUAL_REVIEW_SESSION_ID = "manual-review"
MANUAL_REVIEW_REQUEST = (
    "The user started `mise run review` by hand: review only the scoped patch "
    "of the change, as the hooks do when the agent finishes its last task."
)
MANUAL_REVIEW_CANDIDATE = (
    "(none: the user started the review by hand, so there is no agent response to check)"
)


class ManualReviewError(Exception):
    pass


class ManualSession(Session):
    def __init__(self, root: Path) -> None:
        super().__init__(
            root,
            {
                "session_id": MANUAL_REVIEW_SESSION_ID,
                "last_assistant_message": MANUAL_REVIEW_CANDIDATE,
            },
        )

    def load_request(self) -> HookState:
        return {"prompt": MANUAL_REVIEW_REQUEST}


# A manual run reviews even a state the hook already accepted, because the user asks for it when
# they doubt the hook's result. Findings of an earlier review are repeated like the hook does,
# so a run after the fixes checks them instead of starting a new review that finds new details.
def select_manual_targets(root: Path, change_name: str | None) -> list[ReviewTarget]:
    change_dirs = [
        change_dir
        for change_dir in get_active_changes(root)
        if change_name in (None, change_dir.name)
    ]
    if change_name and not change_dirs:
        raise ManualReviewError(f"No active OpenSpec change is named `{change_name}`.")

    implemented_dirs = [change_dir for change_dir in change_dirs if is_implemented(change_dir)]
    if not implemented_dirs:
        names = ", ".join(f"`{change_dir.name}`" for change_dir in change_dirs) or "none"
        raise ManualReviewError(
            f"No active OpenSpec change has every task checked. Active changes: {names}."
        )

    return implementation_targets(root, implemented_dirs)


def report_progress(message: str) -> None:
    print(message, file=sys.stderr, flush=True)


# Prints a report for a person or for the agent that reads the output of `! mise run review`,
# and returns the exit code: 0 when every review accepted the change.
def run_manual_review(change_name: str | None, deadline: float) -> int:
    print(f"Review client: {REVIEW_PROFILE.client}")
    root = find_root({})
    session = ManualSession(root)
    try:
        targets = select_manual_targets(root, change_name)
    except ManualReviewError as error:
        print(error)
        return 2

    change_names = ", ".join(f"`{target.change_dir.name}`" for target in targets)
    report_progress(f"Reviewing {change_names} in parallel. Verification must already be complete.")
    sections = [
        f"{target.change_dir.name}: {gate} skipped, no relevant edits in the scoped patch."
        for target in targets
        for gate, predicate in CONTENT_GATE_PATH_PREDICATES.items()
        if gate != "documentation" and not any(map(predicate, get_reviewed_paths(target.files)))
    ]
    outcome = run_full_review(session, IMPLEMENTATION_REVIEW, targets, deadline)
    is_accepted = outcome.is_accepted
    if outcome.is_accepted:
        optional_findings = (
            f" {IMPLEMENTATION_REVIEW.optional_findings_title}:\n\n{outcome.report}"
            if outcome.report
            else ""
        )
        sections.append(f"{IMPLEMENTATION_REVIEW.title} accepted the change.{optional_findings}")
    else:
        sections.append(outcome.report)

    verdict = (
        "Result: the review accepted the change in its current state."
        if is_accepted
        else "Result: the review did not accept the change. Fix the findings above, then run `mise run review` again."
    )
    print("\n\n".join([*sections, verdict]))
    return 0 if is_accepted else 1


def check_environment() -> int:
    print(f"Review client: {REVIEW_PROFILE.client}")
    tool_paths = {
        "python": sys.executable,
        "git": shutil.which("git"),
        "openspec": shutil.which("openspec"),
        REVIEW_PROFILE.client: shutil.which(REVIEW_PROFILE.client),
    }
    for tool, path in tool_paths.items():
        print(f"{tool}: {path or 'not found'}")

    if not all(tool_paths.values()):
        return 1
    if REVIEW_PROFILE.client == "codex":
        root = find_root({})
        codex_path = tool_paths["codex"]
        assert codex_path is not None
        if not check_project_hooks(codex_path, root):
            return 1
    return 0


def stop_for_missing_tool(error: MissingToolError) -> None:
    message = (
        f"The review hooks could not find `{error.tool}`, so the review did not run. "
        f"Run `mise install` to install the pinned tools and `mise run doctor --client {REVIEW_PROFILE.client}` to check the environment."
    )
    emit({"continue": False, "stopReason": message, "systemMessage": message})


def main() -> None:
    global REVIEW_PROFILE
    deadline = time.monotonic() + FULL_REVIEW_BUDGET_SECONDS
    parser = argparse.ArgumentParser()
    parser.add_argument("action", choices=("session-start", "snapshot", "doctor", "review", *GATES))
    parser.add_argument(
        "change",
        nargs="?",
        help="the OpenSpec change that `review` checks; all implemented ones when omitted",
    )
    parser.add_argument("--client")
    arguments = parser.parse_intermixed_args()

    try:
        REVIEW_PROFILE = get_review_profile(arguments.client)
        get_review_profile_identity.cache_clear()
    except ValueError as error:
        parser.error(str(error))

    if os.environ.get(REVIEWER_ACTIVE_ENV) == "1":
        if arguments.action in ("doctor", "review"):
            print("Nested review action skipped inside an active reviewer.")
        else:
            emit({})
        return

    if arguments.action == "doctor":
        sys.exit(check_environment())
    if arguments.change and arguments.action != "review":
        parser.error("only the review action takes a change")
    if arguments.action == "review":
        try:
            sys.exit(run_manual_review(arguments.change or None, deadline))
        except MissingToolError as error:
            print(
                f"The review could not find `{error.tool}`. Run `mise install`, then `mise run doctor --client {REVIEW_PROFILE.client}`."
            )
            sys.exit(2)

    try:
        run_action(arguments.action, deadline)
    except MissingToolError as error:
        stop_for_missing_tool(error)


def run_action(action: str, deadline: float) -> None:
    payload = read_payload()
    if action == "session-start":
        start_session()
        return

    session = Session(find_root(payload), payload)
    if action == "snapshot":
        snapshot(session)
        return

    if action in FULL_REVIEWS:
        gate_full_review(session, FULL_REVIEWS[action], deadline)
        return

    event = get_field(payload, "hook_event_name", "hookEventName")
    if event == "PreToolUse":
        gate_plan_tool(session, action)
        return
    gate_stop(session, action)


if __name__ == "__main__":
    main()
