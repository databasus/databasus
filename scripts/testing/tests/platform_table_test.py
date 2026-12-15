import subprocess
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]


class PlatformTableTest(unittest.TestCase):
    def test_generation_repairs_a_stale_table_without_changing_the_rest_of_the_guide(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            workspace = Path(directory)
            backend = workspace / "backend"
            backend.mkdir()
            guide = workspace / "docs/testing.md"
            guide.parent.mkdir()
            document = (ROOT / "docs/testing.md").read_bytes()
            stale = document.replace(b"| Yes |", b"| Unknown |", 1)
            guide.write_bytes(stale)
            tool = workspace / "testplatform"
            subprocess.run(
                ["go", "build", "-o", tool, "./tools/testplatform"],
                cwd=ROOT / "backend",
                check=True,
            )

            command = [tool, "-table"]
            check = subprocess.run([*command, "check"], cwd=backend, capture_output=True, text=True)
            self.assertNotEqual(check.returncode, 0)
            self.assertIn("outdated platform table", check.stderr)
            self.assertEqual(stale, guide.read_bytes())

            subprocess.run([*command, "write"], cwd=backend, check=True)
            self.assertEqual(document, guide.read_bytes())
            subprocess.run([*command, "check"], cwd=backend, check=True)
