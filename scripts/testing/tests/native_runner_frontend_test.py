import json
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

from testing.frontend_runs import has_test


class FrontendResultTest(unittest.TestCase):
    def test_confirms_the_path_and_executed_status_together(self) -> None:
        with TemporaryDirectory(prefix="frontend results ") as work:
            folder = Path(work).resolve()
            selected = folder / "src"
            selected.mkdir()
            result = folder / "report.json"
            for name, status, match in (
                ("src/page.test.ts", "passed", True),
                ("src/page.test.ts", "failed", True),
                ("src/page.test.ts", "pending", False),
                ("src/page.test.ts", "skipped", False),
                ("src-other/page.test.ts", "passed", False),
            ):
                with self.subTest(name=name, status=status):
                    file = folder / name
                    result.write_text(
                        json.dumps(
                            {
                                "testResults": [
                                    {
                                        "name": file.as_posix(),
                                        "assertionResults": [
                                            {"fullName": "page opens dialog", "status": status}
                                        ],
                                    }
                                ]
                            }
                        )
                    )
                    self.assertEqual(has_test(result, selected), match)
                    self.assertEqual(has_test(result, selected / "page.test.ts"), match)
