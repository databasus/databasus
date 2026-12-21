import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

from desktop_tools import READERS, TOOL_DIRECTORIES, publish

TARGETS = tuple(TOOL_DIRECTORIES.values())


class DesktopToolsTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name)

    def previous(self, target: str) -> Path:
        readers = self.root / target / "bundle" / READERS
        readers.mkdir(parents=True)
        (readers / "reader").write_text("installed")
        return readers

    def assert_preserved(self, directories: list[Path]) -> None:
        for readers in directories:
            self.assertEqual((readers / "reader").read_text(), "installed")

    def test_restores_every_output_when_second_replacement_fails(self) -> None:
        previous = [self.previous(target) for target in TARGETS]

        stage = self.root / "staging"
        (stage / TARGETS[0] / "bundle" / READERS).mkdir(parents=True)

        with self.assertRaises(FileNotFoundError):
            publish(stage, TARGETS)

        self.assert_preserved(previous)

        for target in TARGETS:
            (stage / target / "bundle" / READERS).mkdir(parents=True, exist_ok=True)

        sentinel = previous[-1].rename(previous[-1].with_name("unrelated"))

        with self.assertRaisesRegex(ValueError, "unrelated directory"):
            publish(stage, TARGETS)

        self.assert_preserved([*previous[:-1], sentinel])

        previous[-1].symlink_to(sentinel, target_is_directory=True)

        with self.assertRaisesRegex(ValueError, "unrelated directory"):
            publish(stage, TARGETS)

        self.assertEqual(previous[-1].readlink(), sentinel)
        self.assert_preserved(previous)
