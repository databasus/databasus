"""Check the launchers built for all Desktop targets and emit the required Linux jobs."""

import json
import sys

from desktop_build import check_application
from desktop_tools import TOOL_DIRECTORIES
from test_plan import DISTRIBUTIONS

from desktop.clients import ROOT
from desktop.release_baseline import get_required_asset_names

if __name__ == "__main__":
    expected_version = sys.argv[1]
    for target in TOOL_DIRECTORIES:
        metadata = check_application(ROOT / "temp/desktop" / target, target)
        if metadata.get("version") != expected_version or "installationMethod" in metadata:
            raise ValueError(f"{target}: invalid unpacked launcher")

    matrix = [
        {"suite": suite, "arch": arch, "package": f"{distribution.method}-{arch}"}
        for suite, distribution in DISTRIBUTIONS.items()
        for arch in (platform.removeprefix("linux/") for platform in distribution.platforms)
    ]
    if not matrix:
        raise ValueError("no Desktop installation checks selected")

    output = ROOT / "temp/desktop"
    release = output / "release"
    release.mkdir()
    for name in get_required_asset_names(expected_version):
        (installer,) = output.glob(f"*/{name}")
        if installer.is_symlink() or not installer.is_file() or not installer.stat().st_size:
            raise ValueError(f"invalid installer: {name}")
        (release / name).hardlink_to(installer)

    print("linux=" + json.dumps(matrix))
