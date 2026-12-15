import hashlib
import json
import os
import re
import shutil
import subprocess
import tempfile
import tomllib
import unittest
from pathlib import Path

from dependencies.desktop_files import record_files

ROOT = Path(__file__).resolve().parents[3]


def next_patch(version: str) -> str:
    line, patch = version.rsplit(".", 1)
    return f"{line}.{int(patch) + 1}"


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
            "frontend/package.json",
            "frontend/pnpm-lock.yaml",
            "frontend/browser",
            "website/package.json",
            "website/pnpm-lock.yaml",
            "e2e/browser/compose.yaml",
            "e2e/browser/pyproject.toml",
            "e2e/browser/uv.lock",
            "backend/go.mod",
            "backend/go.sum",
            "tools/go",
            "tools/pnpm",
            "tools/dependencies/mise-bootstrap.json",
            "tools/dependencies/desktop.json",
            "tools/dependencies/windows-clients.txt",
            "backend/internal/lib/testimages/images.json",
            "backend/cmd/verification-agent/images/postgres",
            "backend/internal/agent/container/postgres_versions.json",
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

        archives = json.loads((ROOT / "tools/dependencies/clients.json").read_text())["archives"]
        for archive in archives:
            for client in archive["files"]:
                path = self.root / client["path"]
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_bytes(b"fixture client")
                path.chmod(client["mode"])
                client["sha256"] = hashlib.sha256(path.read_bytes()).hexdigest()

        self.manifest = self.root / "tools/dependencies/clients.json"
        self.manifest.write_text(json.dumps({"schema": 1, "archives": archives}))
        self.windows = self.manifest.with_name("windows-clients.txt")
        self.desktop = self.manifest.with_name("desktop.json")

        for target in ("arm", "x64", "windows-x64"):
            directory = self.root / "assets/desktop" / target
            (directory / "licenses").mkdir(parents=True)
            (directory / "licenses/SOURCES.txt").write_text("sources")
            (directory / "tools").mkdir()
            (directory / "tools/server").write_text("server")
        self.record_desktop_inputs()

        go = self.root / "go"
        go.write_text('#!/bin/sh\ntouch "$0.invoked"\nexit 1\n')
        go.chmod(0o755)
        (self.root / "mise.local.toml").write_text('[env]\n_.path = ["."]\n')
        subprocess.run(["git", "init", "--quiet", str(self.root)], check=True)
        subprocess.run(["git", "add", "."], cwd=self.root, check=True)

    def record_desktop_inputs(self) -> None:
        for directory in (self.root / "assets/desktop").iterdir():
            record_files(self.root, directory)

    def test_rejects_missing_or_changed_desktop_inputs(self) -> None:
        directory = self.root / "assets/desktop/arm"
        for path in (directory / "tools/server", directory / "licenses/SOURCES.txt"):
            content = path.read_bytes()
            for replacement in (None, b"tampered"):
                with self.subTest(path=path, replacement=replacement):
                    if replacement is None:
                        path.unlink()
                    else:
                        path.write_bytes(replacement)
                    execution = self.run_check()
                    self.assertNotEqual(execution.returncode, 0)
                    self.assertIn("arm", execution.stdout)
                    self.assertIn(path.name, execution.stdout)
                    path.write_bytes(content)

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
        files = {
            path: hashlib.sha256(path.read_bytes()).hexdigest()
            for path in self.root.rglob("*")
            if path.is_file()
        }

        execution = self.run_check()
        frontend_execution = self.run_check("frontend")

        self.assertEqual(execution.returncode, 0, execution.stdout + execution.stderr)
        self.assertEqual(frontend_execution.returncode, 0, frontend_execution.stdout)
        self.assertEqual(execution.stdout, frontend_execution.stdout)
        self.assertIn("release age", execution.stdout)
        self.assertRegex(execution.stdout, r"(?i)local .*desktop")
        self.assertRegex(execution.stdout, r"(?i)no archive.*download.*verif")
        self.assertRegex(execution.stdout, r"(?i)no target .*run")
        self.assertEqual((self.root / ".git/index").read_bytes(), index)
        self.assertEqual(
            {
                path: hashlib.sha256(path.read_bytes()).hexdigest()
                for path in self.root.rglob("*")
                if path.is_file()
            },
            files,
        )

    def assert_rejected(self, path: Path, inputs: object, *details: str) -> None:
        original = path.read_text()
        if isinstance(inputs, str):
            contents = inputs
            self.assertNotEqual(contents, original)
        else:
            self.assertNotEqual(inputs, json.loads(original))
            contents = json.dumps(inputs)
        path.write_text(contents)
        try:
            records = {pin: pin.read_bytes() for pin in (self.manifest, self.desktop, self.windows)}
            execution = self.run_check()
            report = execution.stdout + execution.stderr
            self.assertNotEqual(execution.returncode, 0, report)
            self.assertNotIn("Traceback", report)
            self.assertNotIn("private-password", report)
            self.assertNotIn("private-token", report)
            errors = "\n".join(line for line in report.splitlines() if not line.startswith("PASS:"))
            for detail in details:
                self.assertIn(detail, errors)
            for pin, original_bytes in records.items():
                self.assertEqual(pin.read_bytes(), original_bytes, pin.name)
        finally:
            path.write_text(original)

    def test_conflicting_releases_identify_both_targets_and_versions(self) -> None:
        windows = self.windows.read_text()
        release = re.findall(r"/mariadb-(12[.]3[.]\d+)/", windows)[0]
        updated = next_patch(release)
        self.assert_rejected(
            self.windows,
            windows.replace(release, updated),
            "mariadb-12.3",
            "Windows",
            "Linux",
            updated,
            release,
        )

        document = json.loads(self.manifest.read_text())
        archive = next(
            item
            for item in document["archives"]
            if item["bundle"] == "mongodb" and item["architecture"] == "arm"
        )
        release = archive["version"]
        updated = next_patch(release)
        archive["version"] = updated
        archive["url"] = archive["url"].replace(release, updated)
        for file in archive["files"]:
            file["member"] = file["member"].replace(release, updated)
        self.assert_rejected(self.manifest, document, "mongodb", "x64", "arm", release, updated)

    def test_accepts_package_revisions_of_the_same_upstream_release(self) -> None:
        windows = self.windows.read_text()
        revised = re.sub(
            r"(postgresql-17[.]\d+-)(\d+)(?=-windows)",
            lambda match: match[1] + str(int(match[2]) + 1),
            windows,
        )
        self.assertNotEqual(revised, windows)
        self.windows.write_text(revised)
        document = json.loads(self.desktop.read_text())
        record = document["runtime"]["libncurses6"]
        version = record["version"]
        record["version"] = re.sub(r"\+b\d+$", "", version) + "+b999"
        self.desktop.write_text(json.dumps(document))
        self.record_desktop_inputs()
        execution = self.run_check()
        self.assertEqual(execution.returncode, 0, execution.stdout)

    def test_accepts_a_coordinated_patch_with_reordered_archives(self) -> None:
        document = json.loads(self.manifest.read_text())
        archives = document["archives"]
        release = next(item["version"] for item in archives if item["bundle"] == "mongodb")
        updated = next_patch(release)
        archives.reverse()
        for pin, contents in (
            (self.manifest, json.dumps(document)),
            (self.windows, self.windows.read_text()),
        ):
            self.assertIn(release, contents)
            pin.write_text(contents.replace(release, updated))
        stale = self.run_check()
        self.assertNotEqual(stale.returncode, 0)
        self.assertIn("refresh", stale.stdout)
        self.record_desktop_inputs()
        execution = self.run_check()
        self.assertEqual(execution.returncode, 0, execution.stdout)

    def test_rejects_an_x64_archive_and_checksum_in_an_arm64_record(self) -> None:
        for bundle, command in (
            ("postgresql-17", "pg_waldump"),
            ("mariadb-10.6", "mariadb"),
            ("mysql-8.4", "mysql"),
            ("mongodb", "mongodump"),
        ):
            with self.subTest(bundle=bundle):
                document = json.loads(self.manifest.read_text())
                records = {
                    item["architecture"]: item
                    for item in document["archives"]
                    if item["bundle"] == bundle
                    and any(file["path"].endswith("/" + command) for file in item["files"])
                }
                archive = records["x64"]
                records["arm"].update(url=archive["url"], sha256=archive["sha256"])
                self.assert_rejected(
                    self.manifest, document, bundle, "arm64", Path(archive["url"]).name
                )

    def test_rejects_a_client_package_in_place_of_the_postgresql_server(self) -> None:
        for target, arch in (("x64", "amd64"), ("arm", "arm64")):
            with self.subTest(target=target):
                document = json.loads(self.manifest.read_text())
                packages = {
                    Path(item["url"]).name.split("_")[0]: item
                    for item in document["archives"]
                    if item["architecture"] == target and item["bundle"] == "postgresql-17"
                }
                client = packages["postgresql-client-17"]
                packages["postgresql-17"].update(url=client["url"], sha256=client["sha256"])
                self.assert_rejected(
                    self.manifest, document, "postgresql-17", arch, Path(client["url"]).name
                )

    def test_rejects_missing_arm64_server_record(self) -> None:
        document = json.loads(self.manifest.read_text())
        server = next(
            item
            for item in document["archives"]
            if item["architecture"] == "arm" and "/postgresql-17_" in item["url"]
        )
        document["archives"].remove(server)
        self.assert_rejected(self.manifest, document, "postgresql-17", "arm64", "server")

    def test_rejects_a_required_client_line_removed_on_all_targets(self) -> None:
        document = json.loads(self.manifest.read_text())
        removed = [item for item in document["archives"] if item["bundle"] == "mysql-8.0"]
        self.assertEqual({item["architecture"] for item in removed}, {"x64", "arm"})
        for item in removed:
            for file in item["files"]:
                (self.root / file["path"]).unlink()
            document["archives"].remove(item)
        lines = self.windows.read_text().splitlines()
        retained = [line for line in lines if "mysql-8.0." not in line]
        self.assertEqual(len(retained), len(lines) - 1)
        self.windows.write_text("\n".join(retained) + "\n")
        self.assert_rejected(self.manifest, document, "mysql-8.0")

    def test_rejects_incomplete_arm64_inventory_even_without_orphaned_files(self) -> None:
        document = json.loads(self.manifest.read_text())
        archive = next(
            item
            for item in document["archives"]
            if item["architecture"] == "arm" and item["bundle"] == "mongodb"
        )
        for command in ("mongorestore", "mongodump"):
            file = next(item for item in archive["files"] if item["path"].endswith("/" + command))
            (self.root / file["path"]).unlink()
            archive["files"].remove(file)
            if not archive["files"]:
                document["archives"].remove(archive)
            missing = command if archive["files"] else "mongodb"
            self.assert_rejected(self.manifest, document, "arm64", missing)

    def test_requires_both_private_mysql_libraries_even_without_orphaned_files(self) -> None:
        for key, arch in (("x64", "amd64"), ("arm", "arm64")):
            for name in ("libssl.so.3", "libcrypto.so.3"):
                with self.subTest(target=key, library=name):
                    document = json.loads(self.manifest.read_text())
                    relative = f"assets/tools/{key}/mysql/mysql-26/lib/private/{name}"
                    for archive in document["archives"]:
                        archive["files"] = [
                            file for file in archive["files"] if file["path"] != relative
                        ]
                    library = self.root / relative
                    saved = self.root / name
                    library.rename(saved)
                    try:
                        self.assert_rejected(self.manifest, document, "mysql-26", arch, name)
                    finally:
                        saved.rename(library)

    def test_rejects_prereleases_paired_with_stable_windows_archives(self) -> None:
        for bundle in ("mysql-8.4", "mongodb", "postgresql-17", "mariadb-12.3"):
            with self.subTest(bundle=bundle):
                document = json.loads(self.manifest.read_text())
                for record in document["archives"]:
                    if record["bundle"] == bundle:
                        release = record["version"].split(":")[-1].split("-")[0].split("+")[0]
                        candidate = release + "-rc1"
                        record["version"] = record["version"].replace(release, candidate)
                        record["url"] = record["url"].replace(release, candidate)
                        for file in record["files"]:
                            file["member"] = file["member"].replace(release, candidate)
                self.assert_rejected(self.manifest, document, bundle, "-rc1")

    def test_rejects_duplicate_checksum_keys(self) -> None:
        for path, key in ((self.manifest, "sha256"), (self.desktop, "arm64")):
            field = f'"{key}":'
            duplicate = path.read_text().replace(field, field + '"' + "a" * 64 + '", ' + field, 1)
            self.assert_rejected(path, duplicate, "duplicate", key)

    def test_conflicting_archive_pins_identify_both_references(self) -> None:
        document = json.loads(self.manifest.read_text())
        archives = document["archives"]
        archive = next(item for item in archives if item["bundle"] == "mongodb")
        second = {**archive, "files": [archive["files"].pop()]}
        archives.append(second)
        self.manifest.write_text(json.dumps(document))
        self.record_desktop_inputs()
        execution = self.run_check()
        self.assertEqual(execution.returncode, 0, execution.stdout)
        references = (
            Path(archive["url"]).name,
            f"#{archives.index(archive) + 1} ",
            f"#{len(archives)} ",
        )
        second["sha256"] = "a" * 64
        self.assert_rejected(self.manifest, document, "SHA256", *references)
        second["sha256"] = archive["sha256"]
        release = archive["version"]
        updated = next_patch(release)
        for conflicting in (second, archive):
            conflicting["version"] = updated
            self.assert_rejected(self.manifest, document, release, updated, *references)
            conflicting["version"] = release

    def test_conflicting_windows_checksums_identify_both_lines(self) -> None:
        lines = self.windows.read_text().splitlines()
        first = next(number for number, line in enumerate(lines, 1) if "mongodb-" in line)
        digest, url = lines[first - 1].split()
        other = ("0" if digest[0] != "0" else "1") + digest[1:]
        lines.append(f"{other} {url}")
        self.assert_rejected(
            self.windows,
            "\n".join(lines) + "\n",
            "SHA256",
            Path(url).name,
            f"line {first}",
            f"line {len(lines)}",
        )

    def test_rejects_incomplete_runtime_and_license_pins(self) -> None:
        for field, value in (
            ("version", "latest"),
            ("repository", "unknown"),
            ("source", "../openssl"),
            ("sha256", {"amd64": "bad", "arm64": "bad"}),
            ("sha256", {"amd64": "a" * 64}),
        ):
            with self.subTest(field=field):
                document = json.loads(self.desktop.read_text())
                document["runtime"]["libssl3"][field] = value
                self.assert_rejected(self.desktop, document, "libssl3")

        document = json.loads(self.desktop.read_text())
        notices = document["windows_notices"]
        notices["openssl-1.1.1"] = notices["winpthreads"]
        self.assert_rejected(self.desktop, document, "openssl-1.1.1")

    def test_shared_notices_require_matching_source_versions(self) -> None:
        for abi in ("5", "6"):
            document = json.loads(self.desktop.read_text())
            name = "libncurses" + abi
            document["runtime"][name]["version"] += ".1"
            self.assert_rejected(self.desktop, document, name, "libtinfo" + abi)

    def test_rejected_sources_do_not_disclose_credentials(self) -> None:
        secret = "https://user:private-password@example.org/pkg?token=private-token"
        for path, context in ((self.manifest, "Linux"), (self.windows, "windows-clients.txt")):
            contents = path.read_text().replace("https://", secret + "/", 1)
            self.assert_rejected(path, contents, context)
        document = json.loads(self.desktop.read_text())
        document["windows_notices"]["visual-cpp"]["url"] = secret
        self.assert_rejected(self.desktop, document, "Visual C++")

    def test_reports_independent_pin_and_checksum_failures(self) -> None:
        configuration = self.root / "mise.toml"
        node_version = tomllib.loads(configuration.read_text())["tools"]["node"]
        configuration.write_text(
            configuration.read_text().replace(f'node = "{node_version}"', 'node = "latest"')
        )
        (self.root / "assets/tools/x64/mongodb/bin/mongodump").write_bytes(b"replaced")

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn("requires an exact version", execution.stdout)
        self.assertIn("SHA256 mismatch", execution.stdout)

    def test_rejects_a_missing_native_sidecar(self) -> None:
        (self.root / ".mise/locks/npm-semver/7.8.6/aube-lock.yaml").unlink()

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn("missing native lock sidecar", execution.stdout)

    def test_rejects_a_workflow_tool_without_a_declaration(self) -> None:
        workflow = self.root / ".github/workflows/unknown-tool.yaml"
        workflow.write_text("install_args: 'unknown-tool'\n")

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn("unknown-tool.yaml:1", execution.stdout)
        self.assertIn("unknown-tool", execution.stdout)

    def test_accepts_static_workflow_tools_with_exact_global_and_task_versions(self) -> None:
        workflow = self.root / ".github/workflows/tools.yaml"
        go_version = tomllib.loads((self.root / "mise.toml").read_text())["tools"]["go"]
        for arguments in (
            f"'node pnpm go@{go_version} lefthook@2.2.1 npm:semver'",
            '"node pnpm" # locked tools',
            "node pnpm # locked tools",
        ):
            with self.subTest(arguments=arguments):
                workflow.write_text(f"install_args: {arguments}\n")

                execution = self.run_check()

                self.assertEqual(execution.returncode, 0, execution.stdout + execution.stderr)

    def test_rejects_workflow_versions_without_matching_declarations(self) -> None:
        workflow = self.root / ".github/workflows/tools.yaml"
        for tool in ("node@latest", "node@0.0.1", "lefthook"):
            with self.subTest(tool=tool):
                workflow.write_text(f"install_args: '{tool}'\n")

                execution = self.run_check()

                self.assertNotEqual(execution.returncode, 0)
                self.assertIn(f"tools.yaml:1: {tool}", execution.stdout)
                self.assertIn("missing exact mise tool declaration", execution.stdout)

    def test_rejects_a_workflow_version_without_a_native_lock(self) -> None:
        lockfile = self.root / "mise.lock"
        lockfile.write_text(lockfile.read_text().replace('version = "2.2.1"', 'version = "0.0.1"'))
        workflow = self.root / ".github/workflows/tools.yaml"
        workflow.write_text("install_args: 'lefthook@2.2.1'\n")

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn("tools.yaml:1: lefthook@2.2.1: missing native tool lock", execution.stdout)

    def test_rejects_dynamic_multiline_and_empty_workflow_tool_lists(self) -> None:
        workflow = self.root / ".github/workflows/tools.yaml"
        for arguments in (
            "'node ${{ matrix.tool }}'",
            ">-\n  node pnpm",
            "|\n  node pnpm",
            "node\n  pnpm",
            "''",
            "--force node",
        ):
            with self.subTest(arguments=arguments):
                workflow.write_text(f"install_args: {arguments}\n")

                execution = self.run_check()

                self.assertNotEqual(execution.returncode, 0)
                self.assertIn("tools.yaml:1: unsupported install_args", execution.stdout)

    def test_rejects_pnpm_without_the_github_backend_alias(self) -> None:
        configuration = self.root / "mise.toml"
        pinned_configuration = configuration.read_text()
        for alias in ("", 'pnpm = "aqua:pnpm/pnpm"'):
            with self.subTest(alias=alias):
                configuration.write_text(
                    pinned_configuration.replace('pnpm = "github:pnpm/pnpm"', alias)
                )

                execution = self.run_check()

                self.assertNotEqual(execution.returncode, 0)
                self.assertIn("pnpm requires a short tool declaration", execution.stdout)

    def test_rejects_a_backend_alias_that_disagrees_with_the_native_lock(self) -> None:
        configuration = self.root / "mise.toml"
        node_version = tomllib.loads(configuration.read_text())["tools"]["node"]
        configuration.write_text(
            configuration.read_text().replace(
                "[tool_alias]", '[tool_alias]\nnode = "github:nodejs/node"'
            )
        )

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn(
            f"node@{node_version}: configured alias and locked backend disagree", execution.stdout
        )

    def test_rejects_a_missing_download_url_on_either_architecture(self) -> None:
        lockfile = self.root / "mise.lock"
        pinned_lockfile = lockfile.read_text()
        node_lock = tomllib.loads(pinned_lockfile)["tools"]["node"][0]
        for platform in ("linux-x64", "linux-arm64"):
            with self.subTest(platform=platform):
                url = node_lock[f"platforms.{platform}"]["url"]
                lockfile.write_text(pinned_lockfile.replace(f'url = "{url}"', 'url = ""'))

                execution = self.run_check()

                self.assertNotEqual(execution.returncode, 0)
                self.assertIn(f"missing {platform} download URL", execution.stdout)

    def test_rejects_an_inconsistent_browser_runtime(self) -> None:
        environment = self.root / "frontend/browser/environment.json"
        document = json.loads(environment.read_text())
        document["nodeVersion"] = "0.0.1"
        environment.write_text(json.dumps(document))

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn("Node/pnpm versions disagree", execution.stdout)

    def test_rejects_an_inconsistent_website_package_manager(self) -> None:
        manifest = self.root / "website/package.json"
        website = json.loads(manifest.read_text())
        website["packageManager"] = "pnpm@0.0.1"
        manifest.write_text(json.dumps(website))

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn("website and mise versions disagree", execution.stdout)

    def test_rejects_unpinned_actions_and_images(self) -> None:
        workflow = self.root / ".github/workflows/unpinned.yml"
        workflow.write_text("jobs:\n  check:\n    steps:\n      - uses: actions/checkout@main\n")
        dockerfile = self.root / "Dockerfile"
        dockerfile.write_text(dockerfile.read_text() + "\nFROM alpine:latest\n")

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn("full commit pin", execution.stdout)
        self.assertIn("image requires a digest pin", execution.stdout)

    def test_rejects_unpinned_images_with_instruction_case_or_indentation(self) -> None:
        dockerfile = self.root / "Dockerfile"
        pinned = dockerfile.read_text()
        for instruction in ("from", "FrOm", "  FROM", "\tfrom"):
            with self.subTest(instruction=instruction):
                dockerfile.write_text(pinned + f"\n{instruction} alpine:latest\n")

                execution = self.run_check()

                self.assertNotEqual(execution.returncode, 0)
                self.assertIn("image requires a digest pin", execution.stdout)

    def test_accepts_pinned_images_and_stage_aliases_with_mixed_case_and_indentation(
        self,
    ) -> None:
        dockerfile = self.root / "Dockerfile"
        dockerfile.write_text(dockerfile.read_text().replace("FROM ", "  fRoM "))

        execution = self.run_check()

        self.assertEqual(execution.returncode, 0, execution.stdout + execution.stderr)

    def test_accepts_a_pinned_version_without_a_verification_record(self) -> None:
        catalog = self.root / "backend/internal/lib/testimages/images.json"
        pinned_versions = json.loads(
            (self.root / "backend/internal/agent/container/postgres_versions.json").read_text()
        )
        document = json.loads(catalog.read_text())
        document["images"].pop(f"databasus/verification-postgres:{pinned_versions['19']}")
        catalog.write_text(json.dumps(document))

        execution = self.run_check()

        self.assertEqual(execution.returncode, 0, execution.stdout + execution.stderr)

    def test_rejects_a_verification_record_that_names_no_pinned_version(self) -> None:
        catalog = self.root / "backend/internal/lib/testimages/images.json"
        pinned_versions = json.loads(
            (self.root / "backend/internal/agent/container/postgres_versions.json").read_text()
        )
        document = json.loads(catalog.read_text())
        document["images"]["databasus/verification-postgres:18.0"] = document["images"].pop(
            f"databasus/verification-postgres:{pinned_versions['18']}"
        )
        catalog.write_text(json.dumps(document))

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn("names no pinned PostgreSQL version", execution.stdout)

    def test_rejects_a_verification_base_that_disagrees_with_the_catalog(self) -> None:
        catalog = self.root / "backend/internal/lib/testimages/images.json"
        document = json.loads(catalog.read_text())
        document["images"]["postgres:19"]["reference"] = document["images"]["postgres:18"][
            "reference"
        ]
        catalog.write_text(json.dumps(document))

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn(
            "verification PostgreSQL 19: base and catalog digests disagree", execution.stdout
        )

    def test_rejects_a_pinned_major_without_a_catalog_base(self) -> None:
        catalog = self.root / "backend/internal/lib/testimages/images.json"
        document = json.loads(catalog.read_text())
        document["images"].pop("postgres:19")
        catalog.write_text(json.dumps(document))

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn(
            "verification PostgreSQL 19: base and catalog digests disagree", execution.stdout
        )

    def test_rejects_inconsistent_build_families_of_one_release(self) -> None:
        document = json.loads(self.manifest.read_text())
        archive = next(
            item
            for item in document["archives"]
            if item["bundle"] == "mongodb" and item["architecture"] == "arm"
        )
        family = archive["build_family"]
        archive["build_family"] = "ubuntu0000"
        archive["url"] = archive["url"].replace(family, "ubuntu0000")
        for file in archive["files"]:
            file["member"] = file["member"].replace(family, "ubuntu0000")
        self.assert_rejected(self.manifest, document, "mongodb", family, "ubuntu0000")

    def test_rejects_lost_executable_permission_in_working_copy_and_index(self) -> None:
        relative = "assets/tools/x64/mongodb/bin/mongodump"
        client = self.root / relative
        client.chmod(0o644)

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn("permissions differ", execution.stdout)

        client.chmod(0o755)
        subprocess.run(["git", "update-index", "--chmod=-x", relative], cwd=self.root, check=True)

        index_execution = self.run_check()

        self.assertNotEqual(index_execution.returncode, 0)
        self.assertIn("Git index requires executable permission", index_execution.stdout)

    def test_accepts_group_writable_clients_from_a_checkout_under_umask_002(self) -> None:
        mongodump = self.root / "assets/tools/x64/mongodb/bin/mongodump"
        mongodump.chmod(0o775)

        execution = self.run_check()

        self.assertEqual(execution.returncode, 0, execution.stdout)

    def test_rejects_malformed_client_metadata_without_a_traceback(self) -> None:
        self.manifest.write_text('{"schema":1,"archives":[{"files":[]}]}')

        execution = self.run_check()

        self.assertNotEqual(execution.returncode, 0)
        self.assertIn("client archive requires recorded files", execution.stdout)
        self.assertNotIn("Traceback", execution.stderr)


if __name__ == "__main__":
    unittest.main()
