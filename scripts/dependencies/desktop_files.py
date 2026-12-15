"""Integrity records for the extracted Desktop files kept in the checkout."""

from pathlib import Path

from dependencies.client_bundles import get_file_sha256

PINS = ("clients.json", "desktop.json", "windows-clients.txt")
MANIFEST = "SHA256SUMS"


def get_sources(root: Path, target: str) -> list[str]:
    return [f"# Desktop {target}"] + [
        f"# {get_file_sha256(root / 'tools/dependencies' / name)}  {name}" for name in PINS
    ]


def get_files(directory: Path) -> list[str]:
    files = []
    if directory.is_symlink() or not directory.is_dir():
        raise ValueError(f"missing or unsafe Desktop inputs: {directory}")
    for path in directory.rglob("*"):
        if path.is_symlink():
            raise ValueError(f"unsafe Desktop input: {path}")
        if path.is_dir() or path == directory / MANIFEST:
            continue
        if not path.is_file():
            raise ValueError(f"unexpected Desktop input: {path}")
        name = path.relative_to(directory).as_posix()
        if any(character in name for character in "\\\r\n"):
            raise ValueError(f"unsafe Desktop filename: {path}")
        files.append(f"{get_file_sha256(path)}  {name}")
    return sorted(files)


def record_files(root: Path, directory: Path) -> None:
    lines = get_sources(root, directory.name) + get_files(directory)
    (directory / MANIFEST).write_text("\n".join(lines) + "\n", encoding="utf-8")


def verify_files(root: Path, directory: Path) -> None:
    manifest = directory / MANIFEST
    if directory.is_symlink() or manifest.is_symlink() or not manifest.is_file():
        raise ValueError(f"missing or unsafe Desktop file inventory: {manifest}")
    lines = manifest.read_text(encoding="utf-8").splitlines()
    sources = get_sources(root, directory.name)
    if lines[: len(sources)] != sources:
        raise ValueError(
            f"{directory.name}: Desktop pins or target changed, refresh all Desktop files"
        )
    recorded = lines[len(sources) :]
    files = get_files(directory)
    if files != recorded:
        changed = sorted(set(files) ^ set(recorded))
        name = changed[0].partition("  ")[2] if changed else MANIFEST
        raise ValueError(f"{directory.name}: missing, extra or changed Desktop file: {name}")
    if not (directory / "licenses/SOURCES.txt").is_file() or not (directory / "tools").is_dir():
        raise ValueError(f"{directory.name}: incomplete Desktop inputs")
