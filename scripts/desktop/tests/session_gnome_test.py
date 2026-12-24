import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

from desktop_session_gnome import find_candidate_deb

from desktop.release_baseline import PackageVersions, write_versions


class SessionGnomeCandidateLookupTest(unittest.TestCase):
    def test_selects_candidate_deb_from_versions_json_across_major_rollover(self) -> None:
        with TemporaryDirectory() as tmp:
            packages = Path(tmp)
            baseline_deb = packages / "databasus-desktop_9.85.0_amd64.deb"
            candidate_deb = packages / "databasus-desktop_10.0.0_amd64.deb"
            baseline_deb.write_bytes(b"baseline")
            candidate_deb.write_bytes(b"candidate")
            write_versions(
                packages,
                PackageVersions(
                    baseline_version="9.85.0",
                    baseline_revision="1" * 40,
                    candidate_version="10.0.0",
                    candidate_revision="2" * 40,
                ),
            )

            resolved = find_candidate_deb(packages)
            self.assertEqual(resolved, candidate_deb)

    def test_raises_when_candidate_deb_is_missing(self) -> None:
        with TemporaryDirectory() as tmp:
            packages = Path(tmp)
            write_versions(
                packages,
                PackageVersions(
                    baseline_version="3.85.0",
                    baseline_revision="1" * 40,
                    candidate_version="4.0.0",
                    candidate_revision="2" * 40,
                ),
            )

            with self.assertRaises(ValueError):
                find_candidate_deb(packages)


if __name__ == "__main__":
    unittest.main()
