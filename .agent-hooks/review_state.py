from typing import TypedDict, TypeGuard


class Finding(TypedDict):
    category: str
    file: str
    summary: str


class QuickReviewResult(TypedDict):
    ok: bool
    reason: str


class HookState(TypedDict, total=False):
    baseline: str
    baseline_paths: list[str]
    baseline_files: dict[str, str]
    openspec_files: dict[str, str]
    prompt: str
    blocks: int
    unresolved: int | str
    stage: str
    unparsed_plans: int
    stalled_repeats: int
    accepted: str
    findings: list[Finding]
    partial_findings: dict[str, list[Finding]]
    reviewed_files_by_role: dict[str, dict[str, str]]
    unavailable_roles: list[str]
    reviewed_files: dict[str, str]


def is_string_map(value: object) -> TypeGuard[dict[str, str]]:
    return isinstance(value, dict) and all(
        isinstance(key, str) and isinstance(item, str) for key, item in value.items()
    )


def is_finding(value: object) -> TypeGuard[Finding]:
    return isinstance(value, dict) and all(
        isinstance(value.get(key), str) for key in ("category", "file", "summary")
    )


def is_finding_list(value: object) -> TypeGuard[list[Finding]]:
    return isinstance(value, list) and all(is_finding(finding) for finding in value)


def is_hook_state(value: object) -> TypeGuard[HookState]:
    if not isinstance(value, dict):
        return False
    for key, item in value.items():
        if key in ("baseline", "prompt", "accepted", "stage") and not isinstance(item, str):
            return False
        if key in ("blocks", "stalled_repeats", "unparsed_plans") and not isinstance(item, int):
            return False
        if key == "unresolved" and not isinstance(item, (int, str)):
            return False
        if key in ("baseline_files", "openspec_files", "reviewed_files") and not is_string_map(
            item
        ):
            return False
        if key in ("baseline_paths", "unavailable_roles") and (
            not isinstance(item, list) or not all(isinstance(path, str) for path in item)
        ):
            return False
        if key == "findings" and not is_finding_list(item):
            return False
        if key == "partial_findings" and (
            not isinstance(item, dict)
            or not all(
                isinstance(role, str) and is_finding_list(findings)
                for role, findings in item.items()
            )
        ):
            return False
        if key == "reviewed_files_by_role" and (
            not isinstance(item, dict)
            or not all(
                isinstance(role, str) and is_string_map(files) for role, files in item.items()
            )
        ):
            return False
    return True
