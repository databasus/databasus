from pathlib import PurePosixPath

FRONTEND_SOURCE_DIR = "frontend/src/"
INTERFACE_DICTIONARIES_DIR = "frontend/src/shared/i18n/locales/"


def is_interface_path(path: str) -> bool:
    if not path.startswith(FRONTEND_SOURCE_DIR):
        return False
    if path.startswith(INTERFACE_DICTIONARIES_DIR):
        return True

    name = PurePosixPath(path).name
    return name.endswith(".css") or (
        name.endswith(".tsx") and not name.endswith((".test.tsx", ".fixture.tsx"))
    )
