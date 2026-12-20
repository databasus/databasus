"""Install the pinned Windows Desktop clients without consulting PATH for DLLs."""

import argparse
import subprocess
import sys
from pathlib import Path
from tempfile import TemporaryDirectory

from desktop.clients import ROOT, copy_clients, get_requirements


def install(destination: Path) -> None:
    if destination.exists():
        return

    with TemporaryDirectory(dir=destination.parent) as work:
        staged = Path(work) / destination.name
        copy_clients(ROOT / "assets/desktop/windows-x64/tools", get_requirements(), staged)

        staged.rename(destination)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.parse_args()

    try:
        install(ROOT / "assets/tools/windows-x64")
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        print(error, file=sys.stderr)
        return 1

    return 0


if __name__ == "__main__":
    sys.exit(main())
