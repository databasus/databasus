import itertools
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path

from processes import ProcessTree

from testing.test_selection import ROOT
from testing.tests.runner_project import (
    create_project,
    exclude_suites,
    get_environment,
    use_repository_backend,
)
from testing.tests.test_plan_test import make_plan

PROFILE = """
package profile
import ("os";"path/filepath";"testing";"time";"fmt")
func TestProfile(t *testing.T) {
    fmt.Println("acquired",os.Getenv("TEST_TOKEN"))
    if os.Getenv("WAIT")!="1" {
        if os.Getenv("DATABASUS_READER_INTERRUPT_PROBE")=="" {
            key,err:=os.ReadFile(os.Getenv("PROFILE_PATH"))
            if err!=nil || len(key)==0 {t.Fatal("missing profile marker",err)}
            if _,err:=os.Stat(string(key));!os.IsNotExist(err){t.Fatal("previous profile still present")}
        }
        return
    }
    key := filepath.Join(t.TempDir(), "profile.key")
    if err := os.WriteFile(key, []byte("private"), 0600); err != nil { t.Fatal(err) }
    if err := os.WriteFile(os.Getenv("PROFILE_PATH"), []byte(key), 0600); err != nil { t.Fatal(err) }
    time.Sleep(4*time.Minute)
}
"""
COMMANDS = ([], ["--change", "example"], ["--group", "other"])


class NativeLockTest(unittest.TestCase):
    def setUp(self) -> None:
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        self.environment = get_environment(self.root)
        self.environment["TEST_TOKEN"] = "private-value"
        for directory in ("first", "second"):
            checkout = self.root / directory
            backend = create_project(checkout)
            exclude_suites(backend)
            (backend / "profile").mkdir()
            (backend / "profile/profile_test.go").write_text(PROFILE)
            plan = checkout / "openspec/changes/example/tests.md"
            plan.parent.mkdir(parents=True)
            plan.write_text(make_plan("backend ./profile"))
        self.environment["PROFILE_PATH"] = str(self.root / "profile")

    def start(self, directory: str, arguments: list[str]) -> ProcessTree:
        checkout = self.root / directory
        tree = ProcessTree(
            [sys.executable, "scripts/run_tests.py", *arguments],
            checkout,
            {
                **self.environment,
                "PYTHONPATH": str(checkout / "scripts"),
                "WAIT": str(int(directory == "first")),
            },
        )
        self.addCleanup(self.close, tree)
        return tree

    def close(self, tree: ProcessTree) -> None:
        tree.close()
        for stream in (tree.process.stdout, tree.process.stderr):
            if stream is not None:
                stream.close()

    def test_interruption_releases_lock_for_every_command_pair(self) -> None:
        for arguments, other in itertools.combinations_with_replacement(COMMANDS, 2):
            with self.subTest(first=arguments, second=other):
                owner = self.start("first", arguments)
                assert owner.process.stdout is not None
                self.assertIn("log:", owner.process.stdout.readline())
                self.assertIn("revision", owner.process.stdout.readline())
                deadline = time.monotonic() + 90
                while (
                    not (self.root / "profile").exists() or not (self.root / "profile").read_text()
                ):
                    self.assertLess(time.monotonic(), deadline)
                    self.assertIsNone(owner.process.poll())
                    time.sleep(0.05)
                marker = self.root / "profile"
                self.assertEqual(Path(marker.read_text()).read_text(), "private")

                waiting = self.start("second", other)
                assert waiting.process.stdout is not None
                self.assertIn("log:", waiting.process.stdout.readline())
                self.assertIn("waiting for another", waiting.process.stdout.readline())
                subprocess.run(
                    ["go", "test", "-count=1", "./internal/lib/testwait"],
                    cwd=ROOT / "backend",
                    env=self.environment,
                    check=True,
                    capture_output=True,
                    timeout=60,
                )
                self.assertIsNone(waiting.process.poll())

                owner.request_stop()
                self.assertNotEqual(owner.process.wait(timeout=15), 0)
                self.assertEqual(waiting.process.wait(timeout=15), 0)
                self.assertIn("executed 1 tests", waiting.process.stdout.read())
                marker.unlink()
        for directory in ("first", "second"):
            logs = list((self.root / directory / "temp").glob("test-*.log"))
            self.assertEqual(len(logs), 6)
            for log in logs:
                content = log.read_text()
                self.assertNotIn("private-value", content)
                self.assertIn("local changes True", content)
                self.assertIn("total:", content)
                self.assertEqual("run interrupted" in content, directory == "first")

    def test_interruption_waits_for_profile_and_supervisor_cleanup(self) -> None:
        for confirmation in ("done", "failed"):
            with self.subTest(confirmation=confirmation):
                self.check_interruption(confirmation, False)

    @unittest.skipUnless(sys.platform == "win32", "requires Windows account management")
    def test_interrupts_after_creating_the_temporary_windows_reader(self) -> None:
        for confirmation in ("done", "failed"):
            with self.subTest(confirmation=confirmation):
                self.check_interruption(confirmation, True)

    def check_interruption(self, confirmation: str, is_windows_reader: bool) -> None:
        arguments = ["--change", "example"]
        if sys.platform == "win32" and is_windows_reader:
            checkout = self.root / "first"
            use_repository_backend(checkout / "backend")
            (checkout / "openspec/changes/example/tests.md").write_text(
                make_plan("backend ./internal/lib/privatefiles -run '^TestPrivateFileAccess$'")
            )
            self.environment["DATABASUS_READER_INTERRUPT_PROBE"] = (
                "interrupt" if confirmation == "done" else "fail-confirmation"
            )
        profile = self.root / "profile"
        profile.unlink(missing_ok=True)
        owner = self.start("first", arguments)
        assert owner.process.stdout is not None
        log = Path(owner.process.stdout.readline().strip().removeprefix("log: "))
        direct = self.root / "direct.key"
        independent = ProcessTree(
            [
                sys.executable,
                "-c",
                "from pathlib import Path; import time; Path('direct.key').write_text('unchanged'); print('ready', flush=True); time.sleep(240)",
            ],
            self.root,
            self.environment,
        )
        self.addCleanup(self.close, independent)
        assert independent.process.stdout is not None
        self.assertEqual(independent.process.stdout.readline().strip(), "ready")
        deadline = time.monotonic() + 180
        while True:
            self.assertLess(time.monotonic(), deadline)
            self.assertIsNone(owner.process.poll())
            time.sleep(0.05)
            if is_windows_reader:
                reports = list(self.root.glob("*/reader-*.status"))
                if not reports or not reports[0].read_bytes().startswith(b"created "):
                    continue
                root = reports[0].parent
                account = reports[0].read_text().split()[1]
            elif not profile.exists() or not profile.read_text():
                continue
            else:
                key = Path(profile.read_text())
                root = self.root / key.relative_to(self.root).parts[0]
                self.assertTrue(key.is_relative_to(root / "go"))
                self.assertEqual(key.read_text(), "private")
            break
        status = root / "reader-probe.status"
        if not is_windows_reader:
            status.touch()
            owner.request_stop()
            while "waiting for reader account cleanup" not in log.read_text():
                self.assertIsNone(owner.process.poll())
                self.assertLess(time.monotonic(), deadline)
                time.sleep(0.05)
        waiting = self.start("second", ["--group", "other"])
        assert waiting.process.stdout is not None
        self.assertIn("log:", waiting.process.stdout.readline())
        self.assertIn("waiting for another", waiting.process.stdout.readline())
        if is_windows_reader:
            owner.request_stop()
        else:
            self.assertIsNone(waiting.process.poll())
            status.write_text(confirmation)
        self.assertNotEqual(owner.process.wait(timeout=30), 0)
        self.assertEqual(waiting.process.wait(timeout=15), 0)
        self.assertFalse((root / "go").exists())
        self.assertIsNone(independent.process.poll())
        self.assertEqual(direct.read_text(), "unchanged")
        independent.kill_tree()
        independent.process.wait(timeout=10)
        if sys.platform == "win32" and is_windows_reader:
            import ctypes

            result = ctypes.c_void_p()
            self.assertEqual(
                ctypes.WinDLL("netapi32").NetUserGetInfo(None, account, 0, ctypes.byref(result)),
                2221,
            )
        self.assertIn(
            "deletion confirmed" if confirmation == "done" else "cleanup not confirmed",
            log.read_text(),
        )
