import json
import unittest

import review_gate_test as fixtures

PRODUCT_DESIGN_SKILL = ".agents/skills/product-design/SKILL.md"
COMPONENT_PATH = "frontend/src/pages/widgets/ui/WidgetsPage.tsx"
DICTIONARY_PATH = "frontend/src/shared/i18n/locales/en.ts"
REFERENCE_IMAGE_PATH = "frontend/browser/references/widgets-light.png"


def get_roles(repository: fixtures.HookRepository) -> list[str]:
    return [
        line
        for call in repository.reviewer_calls()
        for line in call["prompt"].splitlines()
        if line.startswith("Role:")
    ]


def get_interface_prompts(repository: fixtures.HookRepository) -> list[str]:
    return [
        call["prompt"]
        for call in repository.reviewer_calls()
        if "\nRole: interface\n" in call["prompt"]
    ]


class InterfaceGateTest(unittest.TestCase):
    def test_runs_for_screens_style_sheets_and_dictionaries_with_quick_profile(self) -> None:
        for client in ("claude", "codex"):
            for path in (
                COMPONENT_PATH,
                "frontend/src/shared/theme/controls.module.css",
                DICTIONARY_PATH,
            ):
                with self.subTest(client=client, path=path):
                    repository = fixtures.HookRepository(self)
                    repository.environment["AGENT_REVIEW_CLIENT"] = client
                    repository.submit_prompt("Change the widgets screen")
                    repository.write(path, "export {};\n")

                    response = repository.stop("interface")

                    self.assertEqual(response, {})
                    [call] = repository.reviewer_calls()
                    self.assertEqual(call["name"], client)
                    self.assertEqual(
                        fixtures.get_effort(call), "medium" if client == "codex" else "low"
                    )
                    self.assertIn("## Interface review", call["prompt"])
                    self.assertIn(PRODUCT_DESIGN_SKILL, call["prompt"])

    def test_skips_turns_without_interface_files(self) -> None:
        for path in (
            "frontend/src/pages/widgets/ui/WidgetsPage.test.tsx",
            "frontend/src/pages/widgets/ui/widgetsPage.fixture.tsx",
            "frontend/src/entities/widget/api/listWidgets.ts",
            "backend/internal/modules/widgets/service.go",
            "docs/testing.md",
        ):
            with self.subTest(path=path):
                repository = fixtures.HookRepository(self)
                repository.submit_prompt("Update a file")
                repository.write(path, "content\n")

                self.assertEqual(repository.stop("interface"), {})
                self.assertEqual(repository.reviewer_calls(), [])

    def test_skips_interface_file_changed_only_before_request(self) -> None:
        repository = fixtures.HookRepository(self)
        repository.write(COMPONENT_PATH, "export {};\n")
        repository.submit_prompt("Change backend code")
        repository.write("backend/internal/modules/widgets/service.go", "package widgets\n")

        self.assertEqual(repository.stop("interface"), {})
        self.assertEqual(repository.reviewer_calls(), [])

    def test_lists_only_interface_files_changed_by_this_request(self) -> None:
        repository = fixtures.HookRepository(self)
        repository.write("frontend/src/pages/gadgets/ui/GadgetsPage.tsx", "export {};\n")
        repository.submit_prompt("Change the widgets screen")
        repository.write(COMPONENT_PATH, "export {};\n")
        repository.write("backend/internal/modules/widgets/service.go", "package widgets\n")

        repository.stop("interface")

        [call] = repository.reviewer_calls()
        changed_paths = call["prompt"].split("Currently changed paths:\n", 1)[1]
        self.assertEqual(changed_paths.strip(), f"- {COMPONENT_PATH}")

    def test_blocks_repeats_and_accepts_simplified_screen(self) -> None:
        repository = fixtures.HookRepository(self)
        repository.submit_prompt("Add an invite button")
        repository.write(COMPONENT_PATH, "export const header = ['Add', 'Invite'];\n")
        advice = "Advice: Ask whether to keep both approved export entry points."
        repository.set_reviewer_result(
            {
                "ok": False,
                "reason": f"WidgetsPage: one action has one entry point; merge the buttons.\n\n{advice}",
            }
        )

        rejection = repository.stop("interface")

        self.assertEqual(rejection["decision"], "block")
        self.assertIn("merge the buttons", rejection["reason"])
        self.assertIn(advice, rejection["reason"])
        repository.set_reviewer_result({"ok": True, "reason": ""})
        repository.write(COMPONENT_PATH, "export const header = ['Add'];\n")
        self.assertEqual(repository.stop("interface"), {})
        self.assertEqual(len(repository.reviewer_calls()), 2)

    def test_prompt_blocks_only_rules_and_leaves_code_shape_to_its_check(self) -> None:
        prompt = (fixtures.HOOK_PATH.parent / "interface-prompt.md").read_text()

        self.assertIn(f"Read `{PRODUCT_DESIGN_SKILL}` completely", prompt)
        self.assertIn(
            "Block only a concrete violation of a product design rule that can be fixed "
            "within the agreed behavior.",
            prompt,
        )
        self.assertIn(
            "Treat preferences and proposals to change agreed behavior, including decisions "
            "in the approved design, as advisory.",
            prompt,
        )
        self.assertIn("For either verdict", prompt)
        self.assertIn("Do not judge how components are split into files or functions.", prompt)

    def test_shows_advice_without_blocking_two_approved_entry_points(self) -> None:
        repository = fixtures.HookRepository(self)
        repository.write_proposal()
        repository.write(
            f"openspec/changes/{fixtures.PROPOSAL_NAME}/design.md",
            "# Design\n\n## Screens\n\nMember invitations open from the header and the empty state.\n",
        )
        repository.submit_prompt("Implement the approved member invitation design")
        repository.write(
            COMPONENT_PATH, "export const inviteEntrypoints = ['header', 'empty state'];\n"
        )
        advice = "Ask the user whether to keep both approved entry points."
        repository.set_reviewer_result({"ok": True, "reason": advice})

        response = repository.stop("interface")

        self.assertEqual(response, {"systemMessage": advice})

    def test_manual_review_runs_interface_only_when_relevant(self) -> None:
        for has_interface in (False, True):
            with self.subTest(has_interface=has_interface):
                repository = fixtures.HookRepository(self)
                repository.complete_tasks()
                if has_interface:
                    repository.write(COMPONENT_PATH, "export {};\n")

                process = fixtures.ManualReviewTest().run_review(repository)

                self.assertEqual(process.returncode, 0, process.stdout + process.stderr)
                interface_calls = [
                    call
                    for call in repository.reviewer_calls()
                    if "## Interface review" in call["prompt"] and "Role:" not in call["prompt"]
                ]
                self.assertEqual(len(interface_calls), int(has_interface))
                self.assertIn(
                    "Quick check `interface`: " + ("accepted" if has_interface else "skipped"),
                    process.stdout,
                )

    def test_both_clients_wire_interface_into_stop(self) -> None:
        for relative_path in (".codex/hooks.json", ".claude/settings.json"):
            configuration = json.loads(
                (fixtures.HOOK_PATH.parent.parent / relative_path).read_text()
            )
            hooks = [hook for group in configuration["hooks"]["Stop"] for hook in group["hooks"]]

            [interface_hook] = [hook for hook in hooks if " interface --client " in hook["command"]]
            self.assertEqual(interface_hook["timeout"], 600)
            self.assertEqual(interface_hook["statusMessage"], "Checking the interface")


class ProposalInterfaceRoleTest(unittest.TestCase):
    def review_proposal(self, test_plan: str) -> fixtures.HookRepository:
        repository = fixtures.HookRepository(self)
        repository.submit_prompt("Write a spec")
        repository.write_proposal(test_plan=test_plan)
        repository.stop("proposal")
        return repository

    def test_starts_for_frontend_tests_and_browser_ui_suite(self) -> None:
        for selection in ("frontend src/pages/widgets", "suite browser-ui"):
            with self.subTest(selection=selection):
                repository = self.review_proposal(fixtures.make_test_plan(selection))

                self.assertIn("Role: interface", get_roles(repository))

    def test_skips_backend_only_and_empty_plans(self) -> None:
        for selection in ("backend ./internal/modules/widgets/...", "none"):
            with self.subTest(selection=selection):
                repository = self.review_proposal(fixtures.make_test_plan(selection))

                roles = get_roles(repository)
                self.assertNotIn("Role: interface", roles)
                self.assertIn("Role: necessity", roles)

    def test_invalid_plan_stops_review_before_interface_role(self) -> None:
        repository = fixtures.HookRepository(self)
        repository.submit_prompt("Write a spec")
        repository.write_proposal(test_plan=fixtures.make_test_plan("frontend src"))

        response = repository.stop("proposal")

        self.assertEqual(response["decision"], "block")
        self.assertIn("selects the whole test set", response["reason"])
        self.assertEqual(repository.reviewer_calls(), [])

    def test_role_names_skill_sketches_and_categories(self) -> None:
        repository = self.review_proposal(fixtures.make_test_plan("frontend src/pages/widgets"))

        [prompt] = get_interface_prompts(repository)
        role = prompt[prompt.index("### Role: interface") : prompt.index("### Role: repeat review")]
        self.assertIn(f"Read `{PRODUCT_DESIGN_SKILL}` completely", role)
        self.assertIn("return a `gap` finding that asks for the screen sketch", role)
        self.assertIn("return a `simplify` finding", role)
        self.assertIn("return a `scope` finding", role)
        self.assertIn(
            "When copy names the mechanism instead of the user's task, would not be understood "
            "by a junior developer or someone outside IT, or stacks several messages for one "
            "state, return a `gap` finding",
            role,
        )


class ImplementationInterfaceRoleTest(unittest.TestCase):
    def review_implementation(self, *paths: str) -> fixtures.HookRepository:
        repository = fixtures.HookRepository(self)
        repository.submit_prompt("Continue")
        for path in paths:
            repository.write(path, "export {};\n")
        repository.complete_tasks()
        repository.stop("implementation")
        return repository

    def test_starts_for_screens_and_dictionaries(self) -> None:
        for path in (COMPONENT_PATH, DICTIONARY_PATH):
            with self.subTest(path=path):
                repository = self.review_implementation(path)

                self.assertIn("Role: interface", get_roles(repository))

    def test_skips_change_with_only_frontend_tests(self) -> None:
        repository = self.review_implementation(
            "frontend/src/pages/widgets/ui/WidgetsPage.test.tsx",
            "frontend/src/pages/widgets/ui/widgetsPage.fixture.tsx",
        )

        roles = get_roles(repository)
        self.assertNotIn("Role: interface", roles)
        self.assertIn("Role: tests", roles)

    def test_prompt_lists_changed_interface_files_and_reference_images(self) -> None:
        repository = self.review_implementation(
            COMPONENT_PATH, DICTIONARY_PATH, REFERENCE_IMAGE_PATH
        )

        [prompt] = get_interface_prompts(repository)
        role = prompt[prompt.index("### Role: interface") : prompt.index("### Role: repeat review")]
        self.assertIn(f"Read `{PRODUCT_DESIGN_SKILL}` completely", role)
        self.assertIn(
            "Return an `interface` finding for each broken rule of the skill "
            "that can be fixed within the agreed behavior.",
            role,
        )
        self.assertIn("A preference that no rule of the skill backs is a `minor` finding.", role)
        self.assertIn(
            "Use `scope` for any proposal to change the agreed behavior, "
            "including decisions in the approved design.",
            role,
        )
        changed_paths = prompt.split("Paths changed relative to HEAD:\n", 1)[1]
        for path in (COMPONENT_PATH, DICTIONARY_PATH, REFERENCE_IMAGE_PATH):
            self.assertIn(f"- {path}\n", changed_paths)

    def test_interface_finding_blocks_with_simplification_instruction(self) -> None:
        repository = fixtures.HookRepository(self)
        repository.set_reviewer_result(
            {
                "findings": [
                    fixtures.finding(
                        "interface",
                        "Show the unknown user as a quiet hint, not a red error.",
                        COMPONENT_PATH,
                    )
                ]
            }
        )
        repository.submit_prompt("Continue")
        repository.write(COMPONENT_PATH, "export {};\n")
        repository.complete_tasks()

        response = repository.stop("implementation")

        self.assertEqual(response["decision"], "block")
        self.assertIn(f"[interface] {COMPONENT_PATH}: Show the unknown user", response["reason"])
        self.assertIn(
            "On an interface finding, simplify the interface as the finding says, and update "
            "the delta spec and the screen sketch that describe the old interface.",
            response["reason"],
        )


if __name__ == "__main__":
    unittest.main()
