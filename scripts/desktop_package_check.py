"""Check the launchers built for all Desktop targets and emit the required Linux jobs."""

import json
import sys

from desktop_build import check_application
from desktop_tools import TOOL_DIRECTORIES
from test_plan import DISTRIBUTIONS

from desktop.clients import ROOT
from desktop.release_baseline import get_candidate_version, load_or_discover_baseline

if sys.argv[1:] != ["--matrix-only"]:
    baseline = load_or_discover_baseline(ROOT / "temp/desktop")
    expected_version = get_candidate_version(baseline.version)
    for target in TOOL_DIRECTORIES:
        metadata = check_application(ROOT / "temp/desktop" / target, target)
        if metadata.get("version") != expected_version or "installationMethod" in metadata:
            raise ValueError(f"{target}: invalid unpacked launcher")

LINUX_MATRIX = [
    {"suite": suite, "arch": arch, "package": f"{distribution.method}-{arch}"}
    for suite, distribution in DISTRIBUTIONS.items()
    for arch in (platform.removeprefix("linux/") for platform in distribution.platforms)
]
print("linux=" + json.dumps(LINUX_MATRIX))
