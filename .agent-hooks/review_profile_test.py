import json
import shutil
import unittest
from pathlib import Path

from review_gate_test import (
    CHANGE_NAME,
    HOOK_PATH,
    PROPOSAL_NAME,
    HookRepository,
    expected_roles,
    finding,
)


class ReviewProfileStateTest(unittest.TestCase):
    def prepare(self, gate: str) -> HookRepository:
        repo = HookRepository(self, is_path_isolated=True)
        for session in ("first", "second"):
            repo.submit_prompt("Work on widgets", session_id=session)
        if gate == "implementation":
            repo.complete_tasks()
        else:
            repo.write_proposal()
        return repo

    def test_only_same_profile_reuses_acceptance_between_sessions(self) -> None:
        for gate, name in (("implementation", CHANGE_NAME), ("proposal", PROPOSAL_NAME)):
            repo = self.prepare(gate)
            state = repo.root / ".git/agent-review-hooks"
            old = state / gate / f"{name}.json"
            old.parent.mkdir(parents=True)
            unscoped = json.dumps({"findings": [finding("bug", "Unscoped")]})
            old.write_text(unscoped)

            for client in ("claude", "codex"):
                repo.environment["AGENT_REVIEW_CLIENT"] = client
                repo.clear_calls()
                repo.stop(gate, "first")
                self.assertCountEqual(repo.full_roles(), expected_roles(gate))
                self.assertEqual(old.read_text(), unscoped)
                for call in repo.reviewer_calls():
                    self.assertEqual(call["name"], client)

                repo.clear_calls()
                self.assertEqual(repo.stop(gate, "second"), {})
                self.assertEqual(repo.calls() if client == "claude" else repo.reviewer_calls(), [])
                for session in ("first", "second"):
                    self.assertTrue((state / f"{session}.json").exists())

    def test_switch_ignores_private_findings_and_needs_edits(self) -> None:
        for gate, category in (("implementation", "bug"), ("proposal", "gap")):
            repo = self.prepare(gate)
            repo.set_reviewer_result({"findings": [finding(category, "Private Claude issue")]})
            self.assertIn("Private Claude issue", repo.stop(gate, "first")["reason"])

            repo.environment["AGENT_REVIEW_CLIENT"] = "codex"
            repo.submit_prompt("Explain widgets", "fresh")
            repo.clear_calls()
            self.assertEqual(repo.stop(gate, "fresh"), {})
            self.assertEqual(repo.calls(), [])
            if gate == "proposal":
                self.assertEqual(repo.stop("diff", "second"), {})
                self.assertEqual(repo.reviewer_calls(), [])

            response = repo.stop(gate, "second")
            self.assertCountEqual(repo.full_roles(), expected_roles(gate))
            self.assertNotIn("Private Claude issue", response.get("reason", ""))
            for call in repo.reviewer_calls():
                self.assertEqual(call["name"], "codex")
                self.assertNotIn("Private Claude issue", call["prompt"])
            self.assertEqual(repo.stop(gate, "second"), {})

    def test_changed_codex_config_invalidates_acceptance_without_copying_values(self) -> None:
        for gate in ("implementation", "proposal"):
            repo = self.prepare(gate)
            repo.environment["AGENT_REVIEW_CLIENT"] = "codex"
            repo.stop(gate, "first")
            for directory in (Path(repo.environment["CODEX_HOME"]), repo.root / ".codex"):
                directory.mkdir(exist_ok=True)
                (directory / "config.toml").write_text('model = "private-model"\n')
                repo.clear_calls()
                repo.stop(gate, "second")
                self.assertCountEqual(repo.full_roles(), expected_roles(gate))

            state = repo.root / ".git/agent-review-hooks"
            for record in state.rglob("*"):
                if record.is_file():
                    self.assertNotIn(b"private-model", record.read_bytes())

    def test_contract_changes_invalidate_findings(self) -> None:
        repo = self.prepare("implementation")
        hooks = repo.root / ".agent-hooks"
        shutil.copytree(HOOK_PATH.parent, hooks, ignore=shutil.ignore_patterns("__pycache__"))
        repo.hook_path = hooks / "review_gate.py"
        repo.set_reviewer_result({"findings": [finding("bug", "Old profile")]})
        self.assertIn("Old profile", repo.stop("implementation", "first")["reason"])

        for path, original, replacement in (
            ("review_client.py", '"opus"', '"different-model"'),
            ("review_client.py", '"low", "medium"', '"medium", "high"'),
            ("common-prompt.md", "", "\nAdditional rule.\n"),
            ("implementation-result.schema.json", "", "\n"),
            ("review_profile.py", "EXECUTION_POLICY_VERSION = 1", "EXECUTION_POLICY_VERSION = 2"),
        ):
            with self.subTest(path=path, replacement=replacement):
                source = hooks / path
                text = source.read_text()
                source.write_text(
                    text.replace(original, replacement) if original else text + replacement
                )
                repo.clear_calls()
                repo.stop("implementation", "second")
                self.assertCountEqual(repo.full_roles(), expected_roles("implementation"))
