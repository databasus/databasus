import os
import sys
import tempfile
import time
import unittest
from pathlib import Path

from processes import ProcessTree

from testing.tests.runner_project import create_project, get_environment

DOCKER = """
case "$1 $2" in
    "build --iidfile")
        echo "$5" > tag
        if [ -n "$SAVED" ]; then echo "$SAVED" > "$3"; fi
        if [ "$STATUS" = build ]; then touch waiting; exec sleep 120; fi
        if [ "$STATUS" = broken ]; then exit 13; fi
        ;;
    "image inspect") test "$5" = "$(cat tag)" && echo sha256:built ;;
    "image rm") test "$3" = "$(cat tag)" && rm tag ;;
esac
"""
MISE = """
test "$*" = "run test-filesystem"
test "$CASE_GROUP" = network
test -z "$CASE"
test "$DATABASUS_STORAGE_RUN_ID" = "$DATABASUS_TEST_RUN_ID"
test "$DATABASUS_STORAGE_ROOT" = "/tmp/databasus-storage-test.$DATABASUS_TEST_RUN_ID"
echo "$DATABASUS_STORAGE_RUN_ID" > resource
echo "$DATABASUS_IMAGE" > used
case "$STATUS" in
    interrupt) touch waiting; exec sleep 120 ;;
    failure) exit 12 ;;
esac
"""
CLEANUP = """
test "$1" = --cleanup
test "$(cat resource)" = "$DATABASUS_STORAGE_RUN_ID"
test "$(cat used)" = "$DATABASUS_IMAGE"
rm resource
"""


@unittest.skipUnless(sys.platform == "linux", "filesystem groups require Linux")
class NativeSuiteTest(unittest.TestCase):
    def setUp(self) -> None:
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        create_project(self.root)
        for file, body in (
            ("bin/docker", DOCKER),
            ("bin/mise", MISE),
            ("e2e/docker-storage/run.sh", CLEANUP),
        ):
            path = self.root / file
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text("#!/bin/sh\nset -eu\n" + body)
            path.chmod(0o755)

    def invoke(self, status: str, *, image: str = "", saved: str = "sha256:built") -> str:
        for name in ("tag", "waiting", "used"):
            (self.root / name).unlink(missing_ok=True)
        env = get_environment(self.root)
        env.update(
            PATH=str(self.root / "bin") + os.pathsep + env["PATH"],
            STATUS=status,
            SAVED=saved,
            DATABASUS_IMAGE=image,
        )
        tree = ProcessTree(
            [sys.executable, "scripts/run_tests.py", "--group", "filesystem-network"],
            self.root,
            env,
        )
        try:
            if status in ("interrupt", "build"):
                deadline = time.monotonic() + 30
                while not (self.root / "waiting").exists():
                    self.assertIsNone(tree.process.poll())
                    self.assertLess(time.monotonic(), deadline)
                    time.sleep(0.05)
                tree.request_stop()
            output, error = tree.process.communicate(timeout=30)
        finally:
            if tree.process.poll() is None:
                tree.kill_tree()
                tree.process.communicate(timeout=10)
            tree.close()
        self.assertEqual(tree.process.returncode == 0, status == "success", output + error)
        self.assertFalse((self.root / "resource").exists())
        if status in ("interrupt", "build"):
            self.assertIn("run interrupted", error)
        if status in ("failure", "broken"):
            self.assertIn(
                "failed: " + ("image-build" if status == "broken" else "filesystem-network"), error
            )
        return error

    def test_interrupting_image_build_checks_tag_ownership(self) -> None:
        for saved in ("sha256:built", "sha256:other", ""):
            with self.subTest(saved=saved):
                error = self.invoke("build", saved=saved)
                self.assertEqual((self.root / "tag").exists(), saved != "sha256:built")
                self.assertEqual("cleanup refused" in error, saved != "sha256:built")
        self.invoke("broken")
        self.assertFalse((self.root / "tag").exists())

    def test_filesystem_cleanup_owns_only_the_image_it_built(self) -> None:
        for image in ("", "candidate:example"):
            for status in ("success", "failure", "interrupt"):
                with self.subTest(image=image, status=status):
                    self.invoke(status, image=image)
                    self.assertFalse((self.root / "tag").exists())
                    used = (self.root / "used").read_text().strip()
                    if image:
                        self.assertEqual(used, image)
                    else:
                        self.assertRegex(used, r"^databasus-test-run:[a-f0-9]{32}$")
