"""Check the launchers built for all Desktop targets and emit the required Linux jobs."""

import json
import sys

from desktop_build import check_application
from desktop_tools import TOOL_DIRECTORIES
from test_plan import DISTRIBUTIONS

from desktop.clients import ROOT

for target in () if sys.argv[1:] == ["--matrix-only"] else TOOL_DIRECTORIES:
    metadata = check_application(ROOT / "temp/desktop" / target, target)
    if metadata.get("version") != "0.0.2" or "installationMethod" in metadata:
        raise ValueError(f"{target}: invalid unpacked launcher")

LINUX_MATRIX = [
    {"suite": suite, "arch": arch, "package": f"{distribution.method}-{arch}"}
    for suite, distribution in DISTRIBUTIONS.items()
    for arch in (platform.removeprefix("linux/") for platform in distribution.platforms)
]
print("linux=" + json.dumps(LINUX_MATRIX))
