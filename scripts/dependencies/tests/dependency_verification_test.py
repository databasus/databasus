import json
import os
import shutil
import subprocess
import tempfile
import tomllib
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]


class DependencyVerificationTest(unittest.TestCase):
    def setUp(self) -> None:
        workspace = tempfile.TemporaryDirectory(prefix="dependency-check-")
        self.addCleanup(workspace.cleanup)
        self.root = Path(workspace.name)

        paths = (
            "mise.toml",
            "mise.lock",
            ".mise/locks",
            ".github/workflows",
            "Dockerfile",
            "docker-compose.yml",
            "frontend/browser/Dockerfile",
            "e2e/browser/compose.yaml",
            "tools/dependencies/mise-bootstrap.json",
            "backend/internal/lib/testimages/images.json",
            "backend/internal/lib/testplatform/groups.json",
            "backend/cmd/verification-agent/images/postgres/Dockerfile",
            "backend/internal/lib/testcontainers/testdata",
            "backend/internal/modules/backups/e2e/postgresql/testdata",
            "backend/internal/modules/backups/physicalapitests/testdata",
            "e2e/docker-storage/nfs/Dockerfile",
        )
        for relative in paths:
            source, target = ROOT / relative, self.root / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            if source.is_dir():
                shutil.copytree(source, target)
            else:
                shutil.copyfile(source, target)

        scripts = self.root / "scripts"
        scripts.mkdir()
        shutil.copytree(ROOT / "scripts/dependencies", scripts / "dependencies")
        for name in (
            "verify_dependencies.py",
            "verify-deps.sh",
            "read_mise_bootstrap.py",
        ):
            shutil.copy2(ROOT / "scripts" / name, scripts / name)

        go = self.root / "go"
        go.write_text('#!/bin/sh\ntouch "$0.invoked"\nexit 1\n')
        go.chmod(0o755)
        (self.root / "mise.local.toml").write_text('[env]\n_.path = ["."]\n')
        subprocess.run(["git", "init", "--quiet", str(self.root)], check=True)
        subprocess.run(["git", "add", "."], cwd=self.root, check=True)

    def run_check(self, directory: str = ".") -> subprocess.CompletedProcess[str]:
        execution = subprocess.run(
            ["mise", "run", "verify-deps"],
            cwd=self.root / directory,
            capture_output=True,
            text=True,
            check=False,
            timeout=30,
            env={
                **os.environ,
                "http_proxy": "http://127.0.0.1:1",
                "https_proxy": "http://127.0.0.1:1",
                "MISE_TRUSTED_CONFIG_PATHS": str(self.root),
            },
        )

        self.assertFalse((self.root / "go.invoked").exists(), "offline check invoked Go")
        return execution

    def test_checks_the_same_local_inputs_offline_from_root_and_frontend_without_writing(
        self,
    ) -> None:
        index = (self.root / ".git/index").read_bytes()
        files = {path: path.read_bytes() for path in self.root.rglob("*") if path.is_file()}

        execution = self.run_check()
        frontend_execution = self.run_check("frontend")

        self.assertEqual(execution.returncode, 0, execution.stdout + execution.stderr)
        self.assertEqual(frontend_execution.returncode, 0, frontend_execution.stdout)
        self.assertEqual(execution.stdout, frontend_execution.stdout)
        self.assertIn("release age", execution.stdout)
        self.assertEqual((self.root / ".git/index").read_bytes(), index)
        self.assertEqual(
            {path: path.read_bytes() for path in self.root.rglob("*") if path.is_file()},
            files,
        )

    def assert_rejected(self, diagnostic: str) -> None:
        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn(diagnostic, execution.stdout)

    def test_rejects_undeclared_workflow_tools(self) -> None:
        workflow = self.root / ".github/workflows/tools.yaml"
        for tool in ("unknown-tool", "node@0.0.1", "lefthook"):
            with self.subTest(tool=tool):
                workflow.write_text(f"install_args: '{tool}'\n")

                self.assert_rejected(f"tools.yaml:1: {tool}: missing exact mise tool declaration")

    def test_requires_static_single_line_workflow_tools(self) -> None:
        workflow = self.root / ".github/workflows/tools.yaml"
        for arguments in ("'node ${{ matrix.tool }}'", ">-\n  node pnpm", "node\n  pnpm", "''"):
            with self.subTest(arguments=arguments):
                workflow.write_text(f"install_args: {arguments}\n")

                self.assert_rejected("tools.yaml:1: use a static single-line install_args list")

    def test_requires_the_referenced_tool_sidecar(self) -> None:
        next((self.root / ".mise/locks/npm-semver").glob("*/aube-lock.yaml")).unlink()

        self.assert_rejected("missing native lock sidecar")

    def test_requires_a_matching_task_tool_lock(self) -> None:
        lockfile = self.root / "mise.lock"
        content = lockfile.read_text()
        version = tomllib.loads(content)["tools"]["lefthook"][0]["version"]
        lockfile.write_text(content.replace(f'version = "{version}"', 'version = "0.0.1"'))

        self.assert_rejected(f"lefthook@{version}: missing native tool lock")

    def test_rejects_a_missing_download_url_on_either_architecture(self) -> None:
        lockfile = self.root / "mise.lock"
        pinned_lockfile = lockfile.read_text()
        node_lock = tomllib.loads(pinned_lockfile)["tools"]["node"][0]
        for platform in ("linux-x64", "linux-arm64"):
            with self.subTest(platform=platform):
                url = node_lock[f"platforms.{platform}"]["url"]
                lockfile.write_text(pinned_lockfile.replace(f'url = "{url}"', 'url = ""'))

                self.assert_rejected(f"missing {platform} download URL")

    def test_rejects_missing_or_malformed_windows_mise_bootstrap(self) -> None:
        bootstrap = self.root / "tools/dependencies/mise-bootstrap.json"
        original = json.loads(bootstrap.read_text())

        platforms = dict(original["platforms"])
        platforms.pop("windows-x64")
        bootstrap.write_text(json.dumps({**original, "platforms": platforms}))
        self.assert_rejected("mise bootstrap requires Linux and Windows x64 checksums")

        bootstrap.write_text(
            json.dumps({**original, "platforms": {**original["platforms"], "windows-x64": "bad"}})
        )
        self.assert_rejected("mise bootstrap requires expected SHA256 checksums")

    def test_rejects_unpinned_actions_and_images(self) -> None:
        workflow = self.root / ".github/workflows/unpinned.yml"
        workflow.write_text("jobs:\n  check:\n    steps:\n      - uses: actions/checkout@main\n")
        dockerfile = self.root / "Dockerfile"
        dockerfile.write_text(dockerfile.read_text() + "\n  fRoM alpine:latest\n")

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn("full commit pin", execution.stdout)
        self.assertIn("image requires a digest pin", execution.stdout)


if __name__ == "__main__":
    unittest.main()
