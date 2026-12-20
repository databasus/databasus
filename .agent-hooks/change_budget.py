"""Measure one OpenSpec change from its proposal, including pending files."""

import os
import re
import subprocess
import sys
from pathlib import Path
from tempfile import TemporaryDirectory

USER_API_CONTRACT = "backend/api/openapi.yaml"
LOCKS = {"aube-lock.yaml", "go.sum", "mise.lock", "package-lock.json", "pnpm-lock.yaml", "uv.lock"}


def get_owned_paths(impact: str) -> set[str]:
    impact = re.sub(r"^[ \t]*\n", "", impact, flags=re.MULTILINE)
    listing = re.search(r"^Owned paths:\n((?:- .+(?:\n|$))+)", impact, re.MULTILINE)
    if not listing:
        raise ValueError("List Owned paths in Impact.")

    paths = {line[2:] for line in listing[1].splitlines()}
    for path in paths:
        if (
            path in (".", "")
            or Path(path).is_absolute()
            or ".." in Path(path).parts
            or str(Path(path)) != path
        ):
            raise ValueError(f"Use a repository-relative file path for {path!r}.")
    return paths


def is_counted(path: str) -> bool:
    if path == USER_API_CONTRACT or path.startswith(
        ("openspec/changes/", "openspec/specs/", ".mise/locks/")
    ):
        return False

    name = Path(path).name
    return (
        name not in LOCKS
        and ".gen." not in name
        and not (path.startswith("assets/desktop/") and name == "SHA256SUMS")
    )


def get_tree(root: Path, baseline: str, files: set[str]) -> str:
    environment = dict(os.environ, GIT_LITERAL_PATHSPECS="1")

    def git(*args: str) -> bytes:
        return subprocess.check_output(
            ["git", *args], cwd=root, env=environment, stderr=subprocess.PIPE
        )

    current = git("ls-files", "--cached", "--others", "--exclude-standard", "-z")
    available = set(os.fsdecode(current).split("\0"))

    with TemporaryDirectory() as directory:
        environment["GIT_INDEX_FILE"] = f"{directory}/index"
        git("read-tree", baseline)
        tracked = set(os.fsdecode(git("ls-files", "-z")).split("\0"))
        present = {
            path
            for path in files & available
            if (root / path).is_symlink() or (root / path).is_file()
        }
        removed = (files & tracked) - present
        if removed:
            git("update-index", "--force-remove", "--", *removed)

        if present:
            git("add", "-f", "--", *present)
        return git("write-tree").decode().strip()


def get_change_scope(change: Path) -> tuple[str, set[str], str]:
    proposal = (change / "proposal.md").read_text()
    section = re.search(r"^## Impact\n(.*?)(?=^## |\Z)", proposal, re.MULTILINE | re.DOTALL)
    impact = section[1] if section else ""
    baseline = re.search(r"^Change baseline: ([0-9a-f]{40})$", impact, re.MULTILINE)
    if not baseline:
        raise ValueError("Record the full Change baseline commit in Impact.")

    return baseline[1], get_owned_paths(impact), impact


def measure_change(root: Path, change: Path) -> tuple[str, bool]:
    baseline, paths, impact = get_change_scope(change)
    tree = get_tree(root, baseline, {path for path in paths if is_counted(path)})
    stats = subprocess.check_output(
        ["git", "diff", "--numstat", "-z", "-M", baseline, tree], cwd=root
    )
    additions = 0
    binaries = []
    entries = iter(os.fsdecode(stats).split("\0")[:-1])
    for entry in entries:
        added, _, path = entry.split("\t", 2)
        if not path:
            path = f"{next(entries)} -> {next(entries)}"
        if added == "-":
            binaries.append(path)
        else:
            additions += int(added)

    report = f"{additions} additions"
    if binaries:
        report += ". Binary files: " + ", ".join(binaries)
    if additions > 500:
        if "Behavior-preserving refactor: yes" not in impact.splitlines():
            return report + ". Simplify and remeasure. Split by outcome if still above 500.", False
    elif additions > 300 and not re.search(r"^Size rationale: \S", impact, re.MULTILINE):
        return (
            report + ". Simplify and remeasure. Only if 301–500 lines remain, use Size rationale "
            "in Impact to explain what you tried to cut and what further cuts would lose.",
            False,
        )
    return report, True


def check_change_budget(root: Path, change: Path) -> tuple[str, bool]:
    try:
        report, accepted = measure_change(root, change)
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        report, accepted = f"Cannot measure change: {error}", False
    return f"{change.name}: {report}", accepted


if __name__ == "__main__":
    root = Path.cwd()
    report, accepted = check_change_budget(root, root / "openspec/changes" / sys.argv[1])
    print(report)
    sys.exit(0 if accepted else 1)
