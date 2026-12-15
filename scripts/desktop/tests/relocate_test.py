import os
import shutil
import signal
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import patch

from desktop.linux import SERVER_BIN
from desktop.relocate import (
    check_cluster,
    check_dll_paths,
    check_files,
    check_libraries,
    check_windows_libraries,
    run,
)


class RelocationTest(unittest.TestCase):
    def test_cleans_up_cluster_and_password_after_startup_failure(self) -> None:
        with TemporaryDirectory() as directory:
            root = Path(directory)
            tools = root / "x64"
            server = tools / SERVER_BIN
            server.mkdir(parents=True)
            home = root / "unrelated"
            home.mkdir()
            initdb = server / "initdb"
            initdb.write_text("""#!/bin/sh
set -eu
/bin/mkdir "$2"
for flag in "$@"; do
    case "$flag" in
      --pwfile=*) test -s "${flag#--pwfile=}" ;;
    esac
done
""")
            initdb.chmod(0o755)
            control = server / "pg_ctl"
            control.write_text("""#!/bin/sh
for flag in "$@"; do
    case "$flag" in
        start) echo 1 > "$2/postmaster.pid"; echo "startup rejected"; exit 1 ;;
        stop) echo stopped > "$HOME/cleaned"; exit 0 ;;
    esac
done
exit 2
""")
            control.chmod(0o755)
            with self.assertRaisesRegex(ValueError, "startup rejected"):
                check_cluster(tools, {"HOME": str(home), "PATH": str(home)})
            self.assertEqual(list(home.iterdir()), [home / "cleaned"])
            self.assertEqual((home / "cleaned").read_text(), "stopped\n")

    def test_rejects_system_dll_even_when_local_copy_exists(self) -> None:
        program = Path("bin/psql.exe")
        local = Path("bin/libpq.dll")
        imports = {"libpq.dll": local}
        check_dll_paths(program, imports, {local})
        with self.assertRaisesRegex(
            ValueError, "psql.exe.*expected.*bin/libpq.dll.*loaded.*system/libpq.dll"
        ):
            check_dll_paths(program, imports, {Path("system/libpq.dll")})
        with self.assertRaisesRegex(ValueError, "psql.exe.*missing loaded DLL bin/libpq.dll"):
            check_dll_paths(program, imports, set())

    @unittest.skipUnless(os.name == "nt", "requires the Windows loader")
    def test_windows_probe_rejects_dll_from_path(self) -> None:
        checkout = Path(__file__).resolve().parents[3]
        root = Path(os.environ.get("DESKTOP_TEST_ROOT", str(checkout)))
        client = root / "assets/tools/windows-x64/postgresql/postgresql-17/bin"
        with TemporaryDirectory() as work:
            tools = Path(work)
            shutil.copytree(client, tools / "bin")
            other = tools / "other"
            other.mkdir()
            env = {**os.environ, "HOME": work, "PATH": str(other)}
            imports = {"bin/psql.exe": {"libpq.dll": "bin/libpq.dll"}}
            check_windows_libraries(tools, imports, env)
            (tools / "bin/libpq.dll").rename(other / "libpq.dll")
            with self.assertRaisesRegex(
                ValueError, r"psql.exe.*expected.*bin\\libpq.dll.*loaded.*other\\libpq.dll"
            ):
                check_windows_libraries(tools, imports, env)

    @unittest.skipUnless(shutil.which("patchelf"), "ELF loader fixture requires patchelf")
    def test_rejects_indirect_dependency_loaded_outside_bundle(self) -> None:
        with TemporaryDirectory() as work:
            tools = Path(work) / ("x64" if os.uname().machine == "x86_64" else "arm")
            tools.mkdir()
            program = tools / "probe"
            shutil.copy("/usr/bin/true", program)
            system = Path("/usr/lib") / (os.uname().machine + "-linux-gnu")
            for name in ("libssl.so.3", "libcrypto.so.3"):
                shutil.copy(system / name, tools / name)
            subprocess.run(
                ["patchelf", "--add-needed", "libssl.so.3", "--set-rpath", "$ORIGIN", program],
                check=True,
            )
            subprocess.run(["patchelf", "--remove-rpath", tools / "libssl.so.3"], check=True)
            libraries = {
                "probe": {"libssl.so.3": "libssl.so.3"},
                "libssl.so.3": {"libcrypto.so.3": "libcrypto.so.3"},
            }
            env = {"HOME": work, "PATH": work}
            with self.assertRaisesRegex(
                ValueError, "probe: expected libcrypto.so.3, loaded .*libcrypto.so.3"
            ):
                check_libraries(tools, libraries, env)
            subprocess.run(
                ["patchelf", "--set-rpath", "$ORIGIN", tools / "libssl.so.3"], check=True
            )
            check_libraries(tools, libraries, env)

    def test_missing_local_dll_fails_even_with_a_system_copy(self) -> None:
        with TemporaryDirectory() as directory:
            root = Path(directory)
            bundle = root / "candidate"
            bundle.mkdir()
            (root / "libpq.dll").write_bytes(b"system")
            with (
                patch.dict(os.environ, PATH=str(root)),
                self.assertRaisesRegex(ValueError, "missing bundle files.*libpq.dll"),
            ):
                check_files(bundle, {"postgresql-17/bin/libpq.dll": "a" * 64})

    def test_returns_after_controller_exit_when_server_inherits_output(self) -> None:
        with TemporaryDirectory() as work:
            controller = Path(work) / "pg_ctl"
            controller.write_text("""#!/bin/sh
/bin/cat < "$HOME/gate" &
echo $! > "$HOME/pid"
echo started
""")
            controller.chmod(0o755)
            os.mkfifo(Path(work) / "gate")
            try:
                output = run(controller, "start", env={"HOME": work}, timeout=2)
                self.assertEqual(output, "started")
            finally:
                pid = int((Path(work) / "pid").read_text())
                os.kill(pid, signal.SIGTERM)
