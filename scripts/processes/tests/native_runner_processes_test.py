import os
import sys
import time
import unittest
from pathlib import Path

from processes import ProcessTree, get_process_start_time, is_owner

CHILD = """
import os
import signal
import sys
import threading
if sys.platform == 'win32':
    signal.signal(signal.SIGBREAK, signal.SIG_IGN)
else:
    os.setpgid(0,0)
    signal.signal(signal.SIGTERM, signal.SIG_IGN)
print(os.getpid(), flush=True)
threading.Event().wait(45)
"""
OWNER = """
import subprocess
import sys
subprocess.run([sys.executable, "-c", sys.argv[1]], check=True)
"""


class NativeProcessesTest(unittest.TestCase):
    def start_tree(self, child_program: str = CHILD) -> tuple[ProcessTree, int]:
        environment = dict(os.environ)
        environment.pop("PYTHONPATH", None)
        tree = ProcessTree([sys.executable, "-c", OWNER, child_program], Path.cwd(), environment)
        self.addCleanup(self.close_tree, tree)
        assert tree.process.stdout is not None
        return tree, int(tree.process.stdout.readline())

    def close_tree(self, tree: ProcessTree) -> None:
        tree.close()
        for stream in (tree.process.stdout, tree.process.stderr):
            if stream is not None:
                stream.close()

    def test_stops_a_stalled_tree_without_touching_a_neighbor(self) -> None:
        tree, child = self.start_tree()
        neighbor, other = self.start_tree()
        started = get_process_start_time(child)
        assert started is not None
        self.assertTrue(is_owner(child, started))
        self.assertFalse(is_owner(child, str(int(started) + 1)))
        self.assertTrue(tree.owns_process(child))
        self.assertFalse(tree.owns_process(other))

        tree.request_stop()
        tree.kill_tree()
        tree.process.wait(timeout=10)
        deadline = time.monotonic() + 10
        while is_owner(child, started):
            self.assertLess(time.monotonic(), deadline, "child survived termination")
            time.sleep(0.01)

        self.assertTrue(neighbor.owns_process(other))
        self.assertIsNone(neighbor.process.poll())

    def test_descendants_survive_when_only_the_owner_is_killed(self) -> None:
        tree, child = self.start_tree()
        started = get_process_start_time(child)
        assert started is not None

        tree.kill_owner()
        tree.process.wait(timeout=10)
        self.assertTrue(tree.owns_process(child))

        tree.close()
        self.assertFalse(is_owner(child, started))

    @unittest.skipUnless(sys.platform == "linux", "Linux session ownership")
    def test_interruption_removes_a_detached_worker_after_its_owner_exits(self) -> None:
        tree, worker = self.start_tree(CHILD.replace("os.setpgid(0,0)", "os.setsid()"))
        other, neighbor = self.start_tree()
        started = get_process_start_time(worker)
        assert started is not None
        self.assertEqual(os.getsid(worker), worker)
        tree.request_stop()
        tree.process.wait(timeout=10)
        self.assertTrue(is_owner(worker, started))
        tree.kill_tree()
        self.assertFalse(is_owner(worker, started))
        self.assertTrue(other.owns_process(neighbor))

    def test_waits_for_graceful_stop(self) -> None:
        program = """
import signal,sys,time
def stop(*args):
    print("stopped",flush=True)
    sys.exit(0)
signal.signal(signal.SIGBREAK if sys.platform=="win32" else signal.SIGTERM,stop)
print("ready",flush=True)
while True:
    time.sleep(0.05)
"""
        tree = ProcessTree([sys.executable, "-c", program], Path.cwd(), dict(os.environ))
        self.addCleanup(self.close_tree, tree)
        assert tree.process.stdout is not None
        self.assertEqual(tree.process.stdout.readline().strip(), "ready")
        tree.request_stop()
        self.assertEqual(tree.process.wait(timeout=10), 0)
        self.assertEqual(tree.process.stdout.read().strip(), "stopped")
