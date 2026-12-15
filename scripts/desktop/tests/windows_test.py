import os
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

from desktop.windows import check_imports


@unittest.skipUnless(
    os.name == "posix" and os.uname().machine == "x86_64", "requires x64 GNU binutils"
)
class WindowsImportTest(unittest.TestCase):
    def test_discovers_required_local_dll_from_pe_and_rejects_its_removal(self) -> None:
        with TemporaryDirectory() as work:
            tools = Path(work)
            folder = tools / "postgresql/postgresql-17/bin"
            folder.mkdir(parents=True)
            for name, code in (
                ("library", ".globl entry\nentry: ret"),
                ("client", ".globl main\nmain: call entry\nret"),
            ):
                subprocess.run(
                    ["as", "--64", "-o", "input.o"],
                    input=f".text\n{code}\n",
                    text=True,
                    cwd=folder,
                    check=True,
                )
                subprocess.run(
                    ["objcopy", "-O", "pe-x86-64", "input.o", name + ".o"], cwd=folder, check=True
                )

            (folder / "libpq.def").write_text("LIBRARY libpq.dll\nEXPORTS\nentry\n")
            subprocess.run(
                [
                    "ld",
                    "-mi386pep",
                    "--dll",
                    "--out-implib",
                    "libpq.a",
                    "-e",
                    "entry",
                    "-o",
                    "libpq.dll",
                    "library.o",
                    "libpq.def",
                ],
                cwd=folder,
                check=True,
            )
            subprocess.run(
                ["ld", "-mi386pep", "-e", "main", "-o", "psql.exe", "client.o", "libpq.a"],
                cwd=folder,
                check=True,
            )

            imports = check_imports(tools)
            self.assertEqual(
                imports["postgresql/postgresql-17/bin/psql.exe"]["libpq.dll"],
                "postgresql/postgresql-17/bin/libpq.dll",
            )
            (folder / "libpq.dll").unlink()
            with self.assertRaisesRegex(ValueError, "psql.exe: missing local DLL libpq.dll"):
                check_imports(tools)
