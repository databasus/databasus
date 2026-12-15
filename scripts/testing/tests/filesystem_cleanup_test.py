import os
import subprocess
import tempfile
import unittest
import uuid
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
DOCKER = """#!/bin/sh
set -eu
echo "$*" >>"$CALLS"
case "$*" in
   "ps -a "*) printf 'c client\\ns nfs-server-test\\n' ;;
   "volume ls "*) if [ ! -f "$CALLS.cleaned" ]; then printf 'share\\nlocal\\n'; fi ;;
   "volume inspect "*share) echo nfs ;;
   "network ls "*) if [ ! -f "$CALLS.cleaned" ]; then echo net; fi ;;
   "image ls "*) if [ ! -f "$CALLS.cleaned" ]; then echo fixture; fi ;;
   "image rm "*) touch "$CALLS.cleaned" ;;
   "rm -fv c") if [ "$FAILURE" = remove ]; then exit 1; fi ;;
   "stop --timeout 60 s") if [ "$FAILURE" = stop ]; then exit 1; fi ;;
   "ps -aq "*) if [ "$FAILURE" = leftover ]; then echo leftover; fi ;;
esac
"""


class FilesystemCleanupTest(unittest.TestCase):
    def test_orders_owned_resources_and_reports_failed_removals_or_leftovers(self) -> None:
        for failure in ("", "remove", "stop", "leftover"):
            with self.subTest(failure=failure), tempfile.TemporaryDirectory() as work:
                directory = Path(work)
                docker = directory / "docker"
                docker.write_text(DOCKER)
                docker.chmod(0o700)
                calls = directory / "calls"
                run_id = uuid.uuid4().hex
                result = subprocess.run(
                    ["bash", "e2e/docker-storage/run.sh", "--cleanup"],
                    cwd=ROOT,
                    env={
                        **os.environ,
                        "CALLS": str(calls),
                        "FAILURE": failure,
                        "DATABASUS_STORAGE_RUN_ID": run_id,
                        "DATABASUS_STORAGE_ROOT": "/tmp/databasus-storage-test." + run_id,
                        "DATABASUS_IMAGE": "supplied",
                        "PATH": work + os.pathsep + os.environ["PATH"],
                    },
                    text=True,
                    capture_output=True,
                    timeout=10,
                )
                self.assertEqual(result.returncode == 0, not failure, result.stderr)
                if failure:
                    self.assertIn("filesystem cleanup failed", result.stderr)
                history = calls.read_text().splitlines()
                for command in history:
                    if command.startswith(("ps ", "network ls ", "volume ls ")):
                        self.assertIn(
                            "--filter label=com.databasus.storage-test=" + run_id, command
                        )
                self.assertEqual(
                    [line for line in history if "rm " in line or line.startswith("stop ")],
                    [
                        "rm -fv c",
                        "volume rm -f share",
                        "stop --timeout 60 s",
                        "rm -fv s",
                        "network rm net",
                        "volume rm -f local",
                        "image rm databasus-nfs-fixture:" + run_id,
                    ],
                )
