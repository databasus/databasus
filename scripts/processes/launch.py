import ctypes
import os
import signal
import subprocess
import sys

if __name__ == "__main__" and sys.platform == "win32":
    signal.signal(signal.SIGBREAK, signal.SIG_IGN)
    if sys.stdin.readline() != "start\n":
        sys.exit(1)
    sys.exit(subprocess.call(sys.argv[1:], stdin=subprocess.DEVNULL))

if __name__ == "__main__" and sys.platform == "linux":
    # A probe owns a separate session, so losing its parent must also start teardown.
    if ctypes.CDLL(None).prctl(1, signal.SIGTERM) or os.getppid() != int(sys.argv[1]):
        sys.exit(1)
    os.execvp(sys.argv[2], sys.argv[2:])
