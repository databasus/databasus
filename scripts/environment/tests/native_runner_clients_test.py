import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import patch

import windows_clients as clients


class WindowsClientsTest(unittest.TestCase):
    def test_installs_windows_clients_offline_with_their_private_files(self) -> None:
        with TemporaryDirectory() as work:
            target = Path(work) / "windows-x64"

            with patch(
                "urllib.request.HTTPSHandler.https_open",
                side_effect=AssertionError("unexpected download"),
            ):
                clients.install(target)

            postgres = target / "postgresql/postgresql-17/bin"
            self.assertTrue((postgres / "psql.exe").is_file())
            self.assertTrue((postgres / "pg_dump.exe").is_file())
            self.assertTrue((postgres / "libpq.dll").is_file())
            self.assertFalse((postgres / "pg_basebackup.exe").exists())
            self.assertFalse((postgres / "postgres.exe").exists())
            self.assertTrue((target / "mysql/mysql-26/bin/msvcp140.dll").is_file())

            reference = clients.ROOT / "assets/desktop/windows-x64/tools"
            for private in reference.glob("*/*/lib/private"):
                self.assertTrue((target / private.relative_to(reference)).is_dir())

            resource = next(reference.glob("mysql/mysql-26/lib/private/*/brkitr/word.brk"))
            installed = target / resource.relative_to(reference)

            self.assertEqual(installed.read_bytes(), resource.read_bytes())

            client = postgres / "psql.exe"
            client.write_bytes(b"local change")

            clients.install(target)

            self.assertEqual(client.read_bytes(), b"local change")
