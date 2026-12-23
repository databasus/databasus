import json
import os
import subprocess
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]


class NativeArchitectureTest(unittest.TestCase):
    def test_rejects_wrong_host_engine_and_candidate_before_scenarios(self) -> None:
        for host, engine, image, architecture, status in [
            ("x86_64", "x86_64", "linux/amd64", "amd64", 0),
            ("aarch64", "aarch64", "linux/arm64", "arm64", 0),
            ("x86_64", "aarch64", "linux/arm64", "arm64", 1),
            ("aarch64", "x86_64", "linux/arm64", "arm64", 1),
            ("aarch64", "aarch64", "linux/amd64", "arm64", 1),
            ("aarch64", "aarch64", "", "arm64", 1),
        ]:
            with (
                self.subTest(host=host, engine=engine, image=image),
                tempfile.TemporaryDirectory() as directory,
            ):
                binary = Path(directory)
                (binary / "uname").write_text(f"#!/bin/sh\necho {host}\n")
                (binary / "docker").write_text(
                    '#!/bin/sh\nif [ "$1" = info ]; then echo "$ENGINE"; '
                    'elif [ -n "$IMAGE" ]; then echo "$IMAGE"; else exit 1; fi\n'
                )
                for path in binary.iterdir():
                    path.chmod(0o755)
                invocation = subprocess.run(
                    [
                        "bash",
                        str(ROOT / "scripts/check_native_architecture.sh"),
                        architecture,
                        "candidate:commit-" + architecture,
                    ],
                    env={
                        **os.environ,
                        "PATH": f"{binary}:{os.environ['PATH']}",
                        "ENGINE": engine,
                        "IMAGE": image,
                    },
                    capture_output=True,
                    text=True,
                    check=False,
                )
                self.assertEqual(
                    invocation.returncode, status, invocation.stdout + invocation.stderr
                )


class ImagePreparationTest(unittest.TestCase):
    def test_uses_the_same_policy_and_fails_for_other_missing_images(self) -> None:
        policy = json.loads(
            (ROOT / "backend/internal/lib/testcontainers/unavailable_images.json").read_text()
        )
        for architecture in ("x86_64", "aarch64"):
            for failing_image in ("", "mysql:8.0", "ha-index"):
                with (
                    self.subTest(architecture=architecture, failure=failing_image),
                    tempfile.TemporaryDirectory() as directory,
                ):
                    binary = Path(directory)
                    catalog = json.loads(
                        (ROOT / "backend/internal/lib/testimages/images.json").read_text()
                    )["images"]
                    platform = "linux-arm64" if architecture == "aarch64" else "linux-x64"

                    references = {
                        name: record["reference"].split("@")[0]
                        + "@"
                        + record["platforms"][platform]
                        for name, record in catalog.items()
                        if platform in record["platforms"]
                    }

                    ha_targets = {
                        "timescale/timescaledb-ha@" + record["reference"].split("@")[1]
                        for name, record in catalog.items()
                        if name.startswith("timescale/timescaledb-ha:")
                    }
                    self.assertTrue(ha_targets)
                    references["ha-index"] = min(ha_targets)
                    pull_log = binary / "pulled"
                    (binary / "uname").write_text(f"#!/bin/sh\necho {architecture}\n")
                    (binary / "sleep").write_text("#!/bin/sh\nexit 0\n")
                    (binary / "docker").write_text(
                        '#!/bin/sh\necho "$2" >> "$PULL_LOG"\n[ "$2" != "$FAILING_IMAGE" ]\n'
                    )
                    for path in binary.iterdir():
                        path.chmod(0o755)
                    invocation = subprocess.run(
                        ["bash", str(ROOT / "mise-tasks/backend/pull-testcontainers")],
                        cwd=ROOT / "backend",
                        env={
                            **os.environ,
                            "PATH": f"{binary}:{os.environ['PATH']}",
                            "PULL_LOG": str(pull_log),
                            "FAILING_IMAGE": references[failing_image] if failing_image else "",
                        },
                        text=True,
                        capture_output=True,
                        check=False,
                    )
                    self.assertEqual(
                        invocation.returncode == 0, not failing_image, invocation.stderr
                    )
                    catalog_keys = {
                        record["reference"].split("@", 1)[0]: name
                        for name, record in catalog.items()
                    }
                    pulls = pull_log.read_text().splitlines()
                    for name, reference in references.items():
                        if name.startswith("timescale/"):
                            self.assertIn(reference, pulls)
                    for target in ha_targets:
                        self.assertEqual(
                            pulls.count(target), 3 if target == references.get(failing_image) else 1
                        )

                    pulled_images = {
                        catalog_keys[reference.split("@", 1)[0]]
                        for reference in pulls
                        if reference not in ha_targets
                    }

                    self.assertIn("mysql:8.0", pulled_images)
                    self.assertIn("mariadb:10.1", pulled_images)
                    for image, reason in policy["arm64"].items():
                        if architecture == "aarch64":
                            self.assertNotIn(image, pulled_images)
                            self.assertIn(reason, invocation.stderr)
                        else:
                            self.assertIn(image, pulled_images)


class NfsFixtureTest(unittest.TestCase):
    def test_checks_host_prerequisites_without_pulling_a_run_local_image(self) -> None:
        suite = (ROOT / "e2e/docker-storage/run.sh").read_text()
        prerequisites = suite.split("run_network_prerequisites() {", 1)[1].split("\n}", 1)[0]
        with tempfile.TemporaryDirectory() as directory:
            binary = Path(directory)
            for name in ("mount.cifs", "mount.nfs"):
                executable = binary / name
                executable.write_text("#!/bin/sh\nexit 0\n")
                executable.chmod(0o755)
            docker = binary / "docker"
            docker.write_text("#!/bin/sh\necho 'unexpected fixture pull' >&2\nexit 1\n")
            docker.chmod(0o755)
            completed = subprocess.run(
                ["bash", "-eu", "-c", prerequisites],
                env={**os.environ, "PATH": f"{binary}:{os.environ['PATH']}"},
                capture_output=True,
                text=True,
            )

        self.assertEqual(completed.returncode, 0, completed.stderr)

    def test_preserves_native_exports_and_run_scoped_cleanup(self) -> None:
        fixture = ROOT / "e2e/docker-storage/nfs"
        dockerfile = (fixture / "Dockerfile").read_text()
        self.assertIn("debian:bookworm-slim@sha256:", dockerfile)
        self.assertNotIn("--platform=", dockerfile)
        self.assertIn("nfs-kernel-server", dockerfile)
        self.assertEqual(
            (fixture / "exports").read_text(),
            "/nfsshare *(rw,fsid=0,sync,no_subtree_check,root_squash)\n",
        )
        suite = (ROOT / "e2e/docker-storage/run.sh").read_text()
        self.assertIn('docker build --tag "${nfs_fixture_image}" "${suite_directory}/nfs"', suite)
        self.assertIn('docker image rm "$nfs_fixture_image"', suite)
        self.assertIn('nfs_fixture_image="databasus-nfs-fixture:${run_id}"', suite)
        self.assertIn("root-squashed NFS accepted a client-root ownership change", suite)
        workflow = (ROOT / ".github/workflows/ci-release.yml").read_text()
        self.assertIn(
            "trivy config --severity HIGH,CRITICAL --exit-code 1 e2e/docker-storage/nfs/Dockerfile",
            workflow,
        )

    def test_reports_readiness_only_after_export_and_propagates_startup_failure(self) -> None:
        for failing_command in ("", "mount", "rpc.nfsd", "exportfs", "rpcinfo", "rpc.mountd"):
            with self.subTest(failure=failing_command), tempfile.TemporaryDirectory() as directory:
                binary = Path(directory)
                log = binary / "commands"
                # Only external privileged commands are replaced; the fixture entry point runs unchanged.
                for command in (
                    "mount",
                    "rpcbind",
                    "rpc.nfsd",
                    "exportfs",
                    "rpcinfo",
                    "rpc.mountd",
                ):
                    (binary / command).write_text(
                        '#!/bin/bash\ncommand="${0##*/}"\necho "$command $*" >> "$COMMAND_LOG"\n'
                        'if [[ "$command" == rpc.nfsd && "$*" == *"--no-nfs-version 2"* ]]; then\n'
                        '  echo "2: Unsupported version" >&2; exit 2\n'
                        "fi\n"
                        'if [[ "$command" == "$FAILING_COMMAND" ]]; then exit 17; fi\n'
                        'if [[ "$command" == rpc.mountd ]]; then\n'
                        '  while ! grep -q "rpcinfo" "$COMMAND_LOG"; do :; done\n'
                        "fi\n"
                    )
                    (binary / command).chmod(0o755)
                invocation = subprocess.run(
                    ["bash", str(ROOT / "e2e/docker-storage/nfs/start.sh")],
                    env={
                        **os.environ,
                        "PATH": f"{binary}:{os.environ['PATH']}",
                        "COMMAND_LOG": str(log),
                        "FAILING_COMMAND": failing_command,
                    },
                    text=True,
                    capture_output=True,
                    check=False,
                    timeout=10,
                )
                self.assertEqual(
                    invocation.returncode, 17 if failing_command else 0, invocation.stderr
                )
                commands = log.read_text()
                if not failing_command:
                    self.assertIn("Startup successful.", invocation.stdout)
                    self.assertLess(commands.index("exportfs -rav"), commands.index("rpcinfo"))
                    self.assertIn("rpc.nfsd 0", commands)
                    self.assertIn("exportfs -au", commands)
                elif failing_command in {"mount", "rpc.nfsd", "exportfs", "rpcinfo"}:
                    self.assertNotIn("Startup successful.", invocation.stdout)
