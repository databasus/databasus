import os
import subprocess
import sys
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

from desktop_tools import build_tools


class DesktopToolsTest(unittest.TestCase):
    def test_failed_preparation_removes_the_private_build_directory(self) -> None:
        with TemporaryDirectory() as work:
            result = subprocess.run(
                [sys.executable, "scripts/desktop_build.py", "linux-x64"],
                cwd=Path(__file__).resolve().parents[3],
                env={**os.environ, "TMPDIR": work, "GOFLAGS": "-invalid-desktop-test-flag"},
                capture_output=True,
                text=True,
            )
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("invalid-desktop-test-flag", result.stderr)
            self.assertEqual(list(Path(work).iterdir()), [])

    def test_refuses_to_mix_builds_or_follow_a_link_to_another_directory(self) -> None:
        with TemporaryDirectory() as work:
            previous = Path(work) / "previous"
            previous.mkdir()
            sentinel = previous / "reader"
            sentinel.write_text("installed")
            link = Path(work) / "link"
            link.symlink_to(previous, target_is_directory=True)

            with self.assertRaises(FileExistsError):
                build_tools(previous, ["linux-x64"])
            with self.assertRaises(ValueError):
                build_tools(link / "new", ["linux-x64"])

            self.assertEqual(list(previous.iterdir()), [sentinel])
            self.assertEqual(sentinel.read_text(), "installed")
