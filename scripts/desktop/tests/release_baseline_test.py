import hashlib
import json
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from tempfile import TemporaryDirectory

from desktop.release_baseline import (
    PackageVersions,
    discover_release_baseline,
    download_release_asset,
    get_candidate_version,
    get_required_asset_names,
    read_baseline,
    read_versions,
    write_baseline,
    write_versions,
)


def make_assets(base_url: str, version: str, contents: bytes) -> list[dict[str, str]]:
    digest = hashlib.sha256(contents).hexdigest()
    return [
        {
            "name": name,
            "browser_download_url": f"{base_url}/download/{name}",
            "digest": f"sha256:{digest}",
        }
        for name in get_required_asset_names(version)
    ]


class FakeGitHubServer:
    def __init__(self) -> None:
        self.routes: dict[str, tuple[int, bytes]] = {}
        routes = self.routes

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self) -> None:
                status, body = routes.get(self.path, (404, b'{"message":"not found"}'))
                self.send_response(status)
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            def log_message(self, format: str, *args: object) -> None:
                del format, args

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()

    @property
    def url(self) -> str:
        return f"http://127.0.0.1:{self.server.server_port}"

    def set_json(self, path: str, payload: object, status: int = 200) -> None:
        self.routes[path] = (status, json.dumps(payload).encode("utf-8"))

    def set_bytes(self, path: str, body: bytes, status: int = 200) -> None:
        self.routes[path] = (status, body)

    def close(self) -> None:
        self.server.shutdown()
        self.server.server_close()
        self.thread.join(timeout=5)


class ReleaseBaselineTest(unittest.TestCase):
    def test_candidate_version_increments_major(self) -> None:
        self.assertEqual(get_candidate_version("3.85.0"), "4.0.0")
        self.assertEqual(get_candidate_version("9.12.4"), "10.0.0")
        with self.assertRaises(ValueError):
            get_candidate_version("v3.85.0")

    def test_release_must_upgrade_the_published_version(self) -> None:
        for release in ("3.85.1", "3.86.0", "4.0.0"):
            self.assertEqual(get_candidate_version("3.85.0", release=release), release)

        for release in ("3.9.9", "3.85.0", "v4.0.0"):
            with self.assertRaises(ValueError):
                get_candidate_version("3.85.0", release=release)

    def test_discovers_latest_complete_release_and_dereferences_annotated_tag(self) -> None:
        server = FakeGitHubServer()
        self.addCleanup(server.close)

        installer_bytes = b"verified-installer-payload"
        commit_sha = "a" * 40
        tag_sha = "b" * 40
        complete_assets = make_assets(server.url, "3.85.0", installer_bytes)
        for asset in complete_assets:
            server.set_bytes(f"/download/{asset['name']}", installer_bytes)

        server.set_json(
            "/repos/org/app/releases?per_page=30",
            [
                {
                    "tag_name": "v3.87.0",
                    "draft": True,
                    "prerelease": False,
                    "assets": make_assets(server.url, "3.87.0", installer_bytes),
                },
                {
                    "tag_name": "v3.86.0",
                    "draft": False,
                    "prerelease": False,
                    "assets": complete_assets[:2],
                },
                {
                    "tag_name": "v3.85.0",
                    "draft": False,
                    "prerelease": False,
                    "assets": complete_assets,
                },
            ],
        )
        server.set_json(
            "/repos/org/app/git/ref/tags/v3.85.0",
            {"object": {"type": "tag", "sha": tag_sha}},
        )
        server.set_json(
            f"/repos/org/app/git/tags/{tag_sha}",
            {"object": {"type": "commit", "sha": commit_sha}},
        )

        discovered = discover_release_baseline(repository="org/app", api_base=server.url)
        self.assertEqual(discovered.tag, "v3.85.0")
        self.assertEqual(discovered.version, "3.85.0")
        self.assertEqual(discovered.revision, commit_sha)
        self.assertEqual(len(discovered.assets), 6)

        with TemporaryDirectory() as tmp:
            downloaded = download_release_asset(discovered, "linux-x64", "deb", Path(tmp))
            self.assertEqual(downloaded.name, "databasus-desktop_3.85.0_amd64.deb")
            self.assertEqual(downloaded.read_bytes(), installer_bytes)

            write_baseline(Path(tmp), discovered)
            reloaded = read_baseline(Path(tmp))
            self.assertEqual(reloaded, discovered)

    def test_download_rejects_sha256_mismatch(self) -> None:
        server = FakeGitHubServer()
        self.addCleanup(server.close)

        commit_sha = "c" * 40
        assets = make_assets(server.url, "3.85.0", b"expected-bytes")
        server.set_bytes("/download/Databasus-3.85.0-x64.exe", b"tampered-bytes")
        server.set_json(
            "/repos/org/app/releases/tags/v3.85.0",
            {"tag_name": "v3.85.0", "draft": False, "prerelease": False, "assets": assets},
        )
        server.set_json(
            "/repos/org/app/git/ref/tags/v3.85.0",
            {"object": {"type": "commit", "sha": commit_sha}},
        )

        baseline = discover_release_baseline(
            repository="org/app", pinned_version="v3.85.0", api_base=server.url
        )
        with TemporaryDirectory() as tmp, self.assertRaises(ValueError):
            download_release_asset(baseline, "win32-x64", "windows", Path(tmp))

    def test_versions_json_round_trip(self) -> None:
        versions = PackageVersions(
            baseline_version="3.85.0",
            baseline_revision="1" * 40,
            candidate_version="4.0.0",
            candidate_revision="2" * 40,
        )
        with TemporaryDirectory() as tmp:
            write_versions(Path(tmp), versions)
            loaded = read_versions(Path(tmp))
            self.assertEqual(loaded, versions)


if __name__ == "__main__":
    unittest.main()
