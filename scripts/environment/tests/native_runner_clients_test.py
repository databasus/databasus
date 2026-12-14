import os
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import patch
from zipfile import ZipFile

import windows_clients as clients


class WindowsClientsTest(unittest.TestCase):
    def test_bad_archive_is_rejected_before_extraction(self) -> None:
        with TemporaryDirectory() as work:
            folder = Path(work)
            (folder / "postgresql.zip").write_bytes(b"corrupt")
            with self.assertRaisesRegex(ValueError, "SHA-256 mismatch"):
                clients.get_archive(folder, "https://example.invalid/postgresql.zip", "0" * 64)

    def test_installs_only_desktop_commands_and_checks_local_dependencies(self) -> None:
        with TemporaryDirectory() as work:
            root = Path(work)
            archive = root / "postgresql.zip"
            with ZipFile(archive, "w") as source:
                for name in ("pg_dump.exe", "pg_basebackup.exe", "libpq.dll"):
                    source.writestr("pgsql/bin/" + name, b"file")
            clients.copy_bundle(archive, root / "reference/bin", ["pg_dump.exe"])
            destination = root / "installed/bin"
            clients.copy_bundle(archive, destination, ["pg_dump.exe"])
            self.assertFalse((destination / "pg_basebackup.exe").exists())
            clients.verify_bundle(root / "reference", destination.parent)
            with patch.dict(os.environ, PATH=str(root / "reference/bin")):
                for name in ("libpq.dll", "pg_dump.exe"):
                    dependency = destination / name
                    dependency.unlink()
                    with self.assertRaisesRegex(ValueError, name):
                        clients.verify_bundle(root / "reference", destination.parent)
                    dependency.write_bytes(b"file")
