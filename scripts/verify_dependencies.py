from pathlib import Path

from dependencies.action_pins import verify_action_pins
from dependencies.image_pins import verify_image_pins
from dependencies.tool_pins import verify_tool_pins
from dependencies.workflow_tool_pins import verify_workflow_tool_pins


def main() -> int:
    root = Path(__file__).resolve().parent.parent
    failures = 0

    for label, check in (
        ("mise bootstrap, tool pins and locks", verify_tool_pins),
        ("workflow tool declarations", verify_workflow_tool_pins),
        ("workflow action commits", verify_action_pins),
        ("known container image digests", verify_image_pins),
    ):
        try:
            check(root)
            print(f"PASS: {label}")
        except (
            OSError,
            ValueError,
            LookupError,
            TypeError,
            AttributeError,
        ) as error:
            print(f"FAIL: {label}: {error}")
            failures += 1

    print(
        "Checked known local declarations; release age and upstream review remain the updater's responsibility. Native installations verify package graphs and downloaded content."
    )

    return 1 if failures else 0


if __name__ == "__main__":
    raise SystemExit(main())
