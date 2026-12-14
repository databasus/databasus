import subprocess
import tomllib
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
TOOLS = ("go", "python", "uv", "node", "pnpm", "golangci-lint")


class NativeToolsTest(unittest.TestCase):
    def test_windows_installation_has_a_verified_download_for_each_tool(self) -> None:
        tools = tomllib.loads((ROOT / "mise.toml").read_text(encoding="utf-8"))["tools"]
        locked = tomllib.loads((ROOT / "mise.lock").read_text(encoding="utf-8"))["tools"]

        for tool in TOOLS:
            with self.subTest(tool=tool):
                (release,) = locked[tool]
                self.assertEqual(release["version"], tools[tool])
                download = release["platforms.windows-x64"]
                self.assertTrue(download["url"].startswith("https://"))
                self.assertRegex(download["checksum"], r"^sha256:[a-f0-9]{64}$")

    def test_mise_runs_pinned_tools_from_each_module(self) -> None:
        tools = tomllib.loads((ROOT / "mise.toml").read_text(encoding="utf-8"))["tools"]

        for directory in (ROOT, ROOT / "backend", ROOT / "frontend"):
            for tool in TOOLS:
                with self.subTest(directory=directory, tool=tool):
                    version = subprocess.check_output(
                        [
                            "mise",
                            "exec",
                            tool,
                            "--",
                            tool,
                            "version" if tool == "go" else "--version",
                        ],
                        cwd=directory,
                        text=True,
                        timeout=30,
                    )
                    versions = [
                        part.removeprefix("go").removeprefix("v") for part in version.split()
                    ]
                    self.assertIn(tools[tool], versions)
