"""Check the launchers built for all Desktop targets before the Debian E2E."""

from desktop_build import check_application
from desktop_tools import TOOL_DIRECTORIES

from desktop.clients import ROOT

for target in TOOL_DIRECTORIES:
    metadata = check_application(ROOT / "temp/desktop" / target, target)
    if metadata.get("version") != "0.0.2" or "installationMethod" in metadata:
        raise ValueError(f"{target}: invalid unpacked launcher")
