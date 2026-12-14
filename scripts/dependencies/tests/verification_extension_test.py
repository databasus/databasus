import hashlib
import os
import shlex
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

from dependencies.verification_extension_pins import verify_verification_extension_pins

ROOT = Path(__file__).resolve().parents[3]
RECIPE_DIRECTORY = Path("backend/cmd/verification-agent/images/postgres")


class VerificationExtensionTest(unittest.TestCase):
    def test_verification_image_checksum_step_rejects_changed_bytes_and_missing_records(
        self,
    ) -> None:
        dockerfile = (
            ROOT / "backend/cmd/verification-agent/images/postgres/Dockerfile"
        ).read_text()
        checksum_step = (
            "vchord_sha256="
            + dockerfile.split("vchord_sha256=", 1)[1].split(
                "apt-get install -y --no-install-recommends /tmp/vchord.deb;", 1
            )[0]
        )
        with tempfile.TemporaryDirectory(prefix="extension-checksum-") as workspace:
            root = Path(workspace)
            archive = root / "extension.deb"
            archive.write_bytes(b"reviewed extension")
            checksum = hashlib.sha256(archive.read_bytes()).hexdigest()
            records = root / "checksums"
            records.write_text(f"{checksum}  postgresql-16-vchord_1.1.1-1_amd64.deb\n")
            marker = root / "installed"
            script = (
                checksum_step.replace("\\\n", "\n")
                .replace("/opt/vectorchord.sha256", str(records))
                .replace("/tmp/vchord.deb", str(archive))
                + "\ntouch "
                + shlex.quote(str(marker))
            )
            environment = {
                **os.environ,
                "vchord_file": "postgresql-16-vchord_1.1.1-1_amd64.deb",
            }

            accepted = subprocess.run(
                ["bash", "-euo", "pipefail", "-c", script],
                env=environment,
                capture_output=True,
                text=True,
                check=False,
            )

            self.assertEqual(accepted.returncode, 0, accepted.stderr)
            self.assertTrue(marker.exists())

            marker.unlink()
            archive.write_bytes(b"replaced extension")

            rejected = subprocess.run(
                ["bash", "-euo", "pipefail", "-c", script],
                env=environment,
                capture_output=True,
                text=True,
                check=False,
            )

            self.assertNotEqual(rejected.returncode, 0)
            self.assertFalse(marker.exists())

            records.write_text("")

            missing = subprocess.run(
                ["bash", "-euo", "pipefail", "-c", script],
                env=environment,
                capture_output=True,
                text=True,
                check=False,
            )

            self.assertNotEqual(missing.returncode, 0)
            self.assertFalse(marker.exists())

    def test_verification_extension_pins_accept_the_recorded_checksums(self) -> None:
        verify_verification_extension_pins(ROOT)

    def test_verification_extension_pins_reject_a_missing_postgresql_19_record(
        self,
    ) -> None:
        with tempfile.TemporaryDirectory(prefix="extension-pins-") as workspace:
            root = copy_recipe(Path(workspace))
            checksums = root / RECIPE_DIRECTORY / "vectorchord.sha256"
            checksums.write_text(
                "".join(
                    line
                    for line in checksums.read_text().splitlines(keepends=True)
                    if "postgresql-19-vchord_1.5.0-1_arm64.deb" not in line
                )
            )

            with self.assertRaises(ValueError):
                verify_verification_extension_pins(root)

    def test_verification_extension_pins_reject_a_leftover_record_of_the_older_version(
        self,
    ) -> None:
        with tempfile.TemporaryDirectory(prefix="extension-pins-") as workspace:
            root = copy_recipe(Path(workspace))
            checksums = root / RECIPE_DIRECTORY / "vectorchord.sha256"
            with checksums.open("a") as records:
                records.write(f"{'0' * 64}  postgresql-15-vchord_1.1.1-1_amd64.deb\n")

            with self.assertRaises(ValueError):
                verify_verification_extension_pins(root)


def copy_recipe(root: Path) -> Path:
    recipe = root / RECIPE_DIRECTORY
    recipe.mkdir(parents=True)
    for name in ("Dockerfile", "vectorchord.sha256"):
        shutil.copy2(ROOT / RECIPE_DIRECTORY / name, recipe / name)

    return root


if __name__ == "__main__":
    unittest.main()
