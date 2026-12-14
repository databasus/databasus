"""Own a Node driver and its descendants until the job is empty."""

import os
import shutil
import sys
import threading
import time
from pathlib import Path

if sys.platform == "win32":
    from windows import ProcessTree

    def main() -> int:
        tree = ProcessTree(sys.argv[1:], Path.cwd(), dict(os.environ))
        finished = threading.Event()

        def watch_controller() -> None:
            if os.read(0, 1):
                tree.request_stop()
                if finished.wait(10):
                    return
            if not finished.is_set():
                tree.kill_tree()

        try:
            threading.Thread(target=watch_controller, daemon=True).start()
            readers = []
            for stream, output in (
                (tree.process.stdout, sys.stdout),
                (tree.process.stderr, sys.stderr),
            ):
                assert stream is not None
                reader = threading.Thread(target=shutil.copyfileobj, args=(stream, output))
                reader.start()
                readers.append(reader)
            code = tree.process.wait()
            while tree.has_active_processes():
                time.sleep(0.025)
            for reader in readers:
                reader.join()
            return code
        finally:
            finished.set()
            tree.close()

    if __name__ == "__main__":
        sys.exit(main())
