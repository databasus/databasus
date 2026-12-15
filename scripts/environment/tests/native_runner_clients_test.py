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
            (folder / ("0" * 64)).write_bytes(b"corrupt")
            with self.assertRaisesRegex(ValueError, "SHA-256 mismatch"):
                clients.get_archive(folder, "https://example.invalid/postgresql.zip", "0" * 64)

    def test_installs_windows_clients_offline_with_their_private_files(self) -> None:
        with TemporaryDirectory() as work:
            target = Path(work) / "windows-x64"
            with patch(
                "urllib.request.HTTPSHandler.https_open",
                side_effect=AssertionError("unexpected download"),
            ):
                clients.assemble(target)
            self.assertTrue((target / "postgresql/postgresql-17/bin/psql.exe").is_file())
            self.assertFalse((target / "postgresql/postgresql-17/bin/postgres.exe").exists())
            self.assertTrue((target / "mysql/mysql-26/bin/msvcp140.dll").is_file())
            reference = clients.ROOT / "assets/desktop/windows-x64/tools"
            for private in reference.glob("*/*/lib/private"):
                clients.verify_bundle(private, target / private.relative_to(reference))

    def test_runtime_provider_wins_across_case_insensitive_zip_destinations(self) -> None:
        with TemporaryDirectory() as work:
            root = Path(work)
            commands = {
                "mariadb/mariadb-13.0/bin": ["mariadb.exe"],
                "postgresql/postgresql-17/bin": ["psql.exe"],
            }
            for folder, programs in commands.items():
                archive = root / (programs[0] + ".zip")
                with ZipFile(archive, "w") as source:
                    source.writestr("vendor/bin/" + programs[0], b"client")
                    if programs == ["mariadb.exe"]:
                        for name in ("msvcp140.dll", "vcruntime140.dll", "vcruntime140_1.dll"):
                            source.writestr("vendor/bin/" + name, b"provider")
                    else:
                        source.writestr("vendor/bin/MSVCP140.dll", b"other")
                clients.copy_bundle(archive, root / folder, programs)
            clients.install_runtime(root, commands)
            folder_path = root / "postgresql/postgresql-17/bin"
            names = [
                path.name
                for path in folder_path.iterdir()
                if path.name.casefold() == "msvcp140.dll"
            ]
            self.assertEqual(names, ["msvcp140.dll"])
            self.assertEqual((folder_path / names[0]).read_bytes(), b"provider")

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
