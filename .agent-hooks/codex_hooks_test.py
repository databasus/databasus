import json
import unittest

from review_gate_test import HookRepository


class CodexHooksDoctorTest(unittest.TestCase):
    def setUp(self) -> None:
        self.repo = HookRepository(self)
        self.repo.environment["AGENT_REVIEW_CLIENT"] = "codex"
        self.command = (
            '"$(git rev-parse --show-toplevel)/.agent-hooks/run.sh" implementation --client codex'
        )
        hook = {"type": "command", "command": self.command}
        self.repo.write(".codex/hooks.json", json.dumps({"hooks": {"Stop": [{"hooks": [hook]}]}}))
        self.main = self.repo.root

    def assert_doctor(self, config: dict[str, object], error: str = "") -> None:
        self.repo.set_stub("codex", config)
        process = self.repo.run_doctor()

        self.assertEqual(process.returncode, int(bool(error)), process.stdout + process.stderr)
        self.assertIn(error or "1 trusted and enabled", process.stdout)
        self.assertEqual(self.repo.reviewer_calls(), [])
        if error == "stop: modified":
            self.assertIn("/hooks", process.stdout)
        if "app_server_error" in config:
            self.assertIn("outside the sandbox", process.stdout)

    def test_only_trusts_the_exact_enabled_hook_in_this_checkout_or_its_main_checkout(self) -> None:
        repo = self.repo
        hook: dict[str, object] = {
            "sourcePath": str(self.main / ".codex/hooks.json"),
            "eventName": "stop",
            "command": self.command,
            "enabled": True,
            "trustStatus": "trusted",
        }
        entry = {"cwd": str(self.main), "warnings": [], "errors": [], "hooks": [hook]}
        config: dict[str, object] = {"hooks_response": {"data": [entry]}}
        self.assert_doctor(config)
        self.assert_doctor({**config, "features": {"hooks": False}}, "features.hooks is disabled")

        repo.git("add", ".codex/hooks.json")
        repo.git("commit", "-qm", "register hooks")
        linked = self.main.parent / "linked checkout"
        sibling = self.main.parent / "sibling"
        for worktree in (linked, sibling):
            repo.git("worktree", "add", "--quiet", "--detach", str(worktree))
        repo.root = linked
        entry["cwd"] = str(linked)
        self.assert_doctor(config)

        for override, error in (
            ({"command": self.command + " --other"}, "not loaded"),
            ({"trustStatus": "modified"}, "modified"),
            ({"enabled": False}, "disabled"),
            ({"sourcePath": str(sibling / ".codex/hooks.json")}, "not loaded"),
            ({"sourcePath": str(HookRepository(self).root / ".codex/hooks.json")}, "not loaded"),
            ({"sourcePath": str(linked / ".codex/hooks.json")}, ""),
        ):
            with self.subTest(override=override):
                entry["hooks"] = [{**hook, **override}]
                self.assert_doctor(config, f"stop: {error}" if error else "")

    def test_refuses_missing_hooks_and_failed_inspection(self) -> None:
        self.assert_doctor({"hooks_response": {"data": []}}, "not loaded")
        self.assert_doctor({"hooks_response": {"invalid": True}}, "could not inspect")
        self.assert_doctor({"app_server_error": "Read-only file system"}, "Read-only file system")
