import re
import subprocess
from collections.abc import Iterable
from dataclasses import dataclass
from pathlib import Path

COMMENT_LINE = re.compile(r"^\s*(//|/\*|\*/|\*(\s|$))")
HUNK_HEADER = re.compile(r"^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@")


@dataclass(frozen=True)
class AddedComment:
    path: str
    line: int
    text: str
    annotated_code: str


def get_added_line_numbers(root: Path, path: str) -> set[int]:
    is_tracked = (
        subprocess.run(
            ["git", "cat-file", "-e", f"HEAD:{path}"], cwd=root, capture_output=True
        ).returncode
        == 0
    )
    if not is_tracked:
        line_count = len((root / path).read_text(errors="replace").splitlines())
        return set(range(1, line_count + 1))

    diff = subprocess.run(
        ["git", "diff", "-U0", "--no-color", "--no-ext-diff", "HEAD", "--", path],
        cwd=root,
        check=True,
        capture_output=True,
    ).stdout.decode(errors="replace")
    line_numbers: set[int] = set()
    for diff_line in diff.splitlines():
        header = HUNK_HEADER.match(diff_line)
        if header:
            start = int(header.group(1))
            line_numbers.update(range(start, start + int(header.group(2) or "1")))
    return line_numbers


# A comment block counts as added when any of its lines is added, so an edited line of an old
# comment brings the whole comment to review.
def list_added_comments(root: Path, paths: Iterable[str]) -> list[AddedComment]:
    comments = []
    for path in paths:
        if not (root / path).is_file():
            continue

        added_line_numbers = get_added_line_numbers(root, path)
        lines = (root / path).read_text(errors="replace").splitlines()
        index = 0
        while index < len(lines):
            if not COMMENT_LINE.match(lines[index]):
                index += 1
                continue

            start = index
            while index < len(lines) and COMMENT_LINE.match(lines[index]):
                index += 1
            if added_line_numbers.intersection(range(start + 1, index + 1)):
                comments.append(
                    AddedComment(
                        path=path,
                        line=start + 1,
                        text="\n".join(line.strip() for line in lines[start:index]),
                        annotated_code=lines[index].strip() if index < len(lines) else "",
                    )
                )
    return comments


def format_added_comments(comments: Iterable[AddedComment]) -> str:
    return "\n\n".join(
        f"{comment.path}:{comment.line}\n{comment.text}\n> {comment.annotated_code}"
        for comment in comments
    )
