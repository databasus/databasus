import sys

if sys.platform == "win32":
    from .windows import ProcessTree, get_process_start_time
else:
    from .linux import ProcessTree, get_process_start_time

__all__ = ["ProcessTree", "get_process_start_time", "is_owner"]


def is_owner(pid: int, started: str) -> bool:
    return get_process_start_time(pid) == started
