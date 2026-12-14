import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "scripts"))

from processes import ProcessTree, get_process_start_time, is_owner

__all__ = ["ProcessTree", "get_process_start_time", "is_owner"]
