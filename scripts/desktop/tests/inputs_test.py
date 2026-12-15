import hashlib
import io
import json
import os
import shutil
import stat
import subprocess
import sys
import tarfile
import unittest
from http.client import HTTPMessage, IncompleteRead
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import patch
from zipfile import ZipFile, ZipInfo

import desktop_tools
import windows_clients
from dependencies.client_bundles import get_file_sha256
from dependencies.desktop import Archive, get_desktop

from desktop.inputs import Inputs, extract_tar, extract_zip, publish
from desktop.linux import COMMON
from desktop.tests.postgres import stage_server

ROOT = desktop_tools.ROOT


class Download(io.BytesIO):
    code = 200
    msg = "OK"

    def info(self) -> HTTPMessage:
        return HTTPMessage()

    def geturl(self) -> str:
        return "https://example.invalid/client.zip"


class InterruptedDownload(Download):
    def read(self, size: int | None = -1) -> bytes:
        if chunk := super().read(size):
            return chunk
        raise IncompleteRead(b"")


class Redirect(Download):
    code = 302
    msg = "Found"

    def __init__(self, destination: str) -> None:
        super().__init__()
        self.destination = destination

    def info(self) -> HTTPMessage:
        headers = HTTPMessage()
        headers["Location"] = self.destination
        return headers


class PreparationTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name)
        self.inputs = Inputs("windows-x64", self.root)
        self.archive = Archive("https://example.invalid/client.zip", "a" * 64)

    def test_refuses_bad_download_and_changed_cache(self) -> None:
        cached = self.root / self.archive.sha256
        with patch("urllib.request.HTTPSHandler.https_open", return_value=Download(b"corrupt")):
            with self.assertRaisesRegex(ValueError, "SHA-256 mismatch"):
                self.inputs.fetch("postgresql-17", self.archive)
        self.assertFalse(cached.exists())
        cached.write_bytes(b"corrupt")
        with self.assertRaisesRegex(ValueError, "SHA-256 mismatch"):
            self.inputs.fetch("postgresql-17", self.archive)
        self.assertEqual(cached.read_bytes(), b"corrupt")

    def test_interrupted_response_reports_component_and_discards_partial_file(self) -> None:
        with patch(
            "urllib.request.HTTPSHandler.https_open", return_value=InterruptedDownload(b"partial")
        ):
            with self.assertRaises(ValueError) as failure:
                self.inputs.fetch("postgresql-17", self.archive)
        self.assertIn("windows-x64", str(failure.exception))
        self.assertIn("postgresql-17", str(failure.exception))
        self.assertEqual(list(self.root.iterdir()), [])

    def test_refuses_insecure_intermediate_redirect_before_contacting_it(self) -> None:
        payload = b"vendor file"
        archive = Archive(self.archive.url, hashlib.sha256(payload).hexdigest())
        for intermediate in (
            "http://mirror.invalid/archive",
            "ftp://mirror.invalid/archive",
            "https://user:private-password@mirror.invalid/archive",
            "sftp://user:private-password@mirror.invalid/archive?token=private-token",
        ):
            with (
                self.subTest(intermediate=intermediate),
                patch(
                    "urllib.request.HTTPSHandler.https_open",
                    side_effect=[Redirect(intermediate), Download(payload)],
                ) as https,
                patch(
                    "urllib.request.HTTPHandler.http_open",
                    return_value=Redirect("https://final.invalid/archive"),
                ) as http,
                patch("urllib.request.FTPHandler.ftp_open") as ftp,
            ):
                with self.assertRaises(ValueError) as failure:
                    self.inputs.fetch("postgresql-17", archive)
                report = str(failure.exception)
                self.assertIn("windows-x64", report)
                self.assertIn("postgresql-17", report)
                for detail in ("private-password", "private-token", "mirror.invalid"):
                    self.assertNotIn(detail, report)
                https.assert_called_once()
                http.assert_not_called()
                ftp.assert_not_called()
                self.assertEqual(list(self.root.iterdir()), [])

    def test_accepts_https_redirects_and_verifies_the_download(self) -> None:
        payload = b"vendor file"
        archive = Archive(self.archive.url, hashlib.sha256(payload).hexdigest())
        with patch(
            "urllib.request.HTTPSHandler.https_open",
            side_effect=[Redirect("https://mirror.invalid/file"), Download(payload)],
        ):
            cached = self.inputs.fetch("postgresql-17", archive)
        self.assertEqual(cached.read_bytes(), payload)

    def run_builder(
        self,
        checkout: Path,
        target: str,
        *,
        cache: Path | None = None,
        refresh: bool = True,
        stdout: int = subprocess.PIPE,
    ) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [
                sys.executable,
                "-c",
                "import os, pathlib, runpy, sys, unittest.mock, urllib.request\n"
                "sys.path.insert(0, 'scripts')\n"
                "sys.argv = sys.argv[1:]\n"
                "def interrupt(request: urllib.request.Request) -> None:\n"
                "    pathlib.Path(os.environ['REQUEST_LOG']).write_text(request.full_url)\n"
                "    raise OSError('download interrupted')\n"
                "with unittest.mock.patch('urllib.request.HTTPSHandler.https_open', side_effect=interrupt):\n"
                "    runpy.run_path(sys.argv[0], run_name='__main__')",
                "scripts/desktop_tools.py",
                target,
                "--out",
                self.root,
                *(["--refresh", "--cache", cache or self.root] if refresh else []),
            ],
            cwd=checkout,
            env={
                **os.environ,
                "PATH": str(self.root) + os.pathsep + os.environ["PATH"],
                "LC_ALL": "C",
                "CGO_ENABLED": "0",
                "REQUEST_LOG": str(self.root / "requested"),
            },
            stdout=stdout,
            stderr=subprocess.PIPE,
            text=True,
            check=False,
        )

    @unittest.skipUnless(
        shutil.which("patchelf") and os.uname().machine == "x86_64",
        "cross-platform build requires patchelf and x64 PE binutils",
    )
    def test_build_uses_only_checkout_files_on_every_target(self) -> None:
        checkout = self.root / "offline"
        subprocess.run(["git", "init", "-q", checkout], check=True)
        for name in ("backend", "tools"):
            (checkout / name).symlink_to(ROOT / name, target_is_directory=True)
        for directory in ("assets/desktop", "assets/tools"):
            shutil.copytree(ROOT / directory, checkout / directory)
        shutil.copytree(ROOT / "scripts", checkout / "scripts")
        execution = self.run_builder(checkout, "all", refresh=False)
        self.assertEqual(execution.returncode, 0, execution.stderr)
        self.assertFalse((self.root / "requested").exists())
        for target in ("arm", "x64", "windows-x64"):
            root = self.root / target
            self.assertTrue((root / "bundle/licenses/SOURCES.txt").is_file())
            self.assertTrue((root / "verify/manifest.json").is_file())

        manifest = self.root / "windows-x64/verify/manifest.json"
        previous = manifest.read_bytes()
        client = checkout / "assets/desktop/windows-x64/tools/postgresql/postgresql-17/bin/psql.exe"
        client.write_bytes(b"corrupt")
        failure = self.run_builder(checkout, "windows-x64", refresh=False)
        self.assertNotEqual(failure.returncode, 0)
        self.assertIn("psql.exe", failure.stderr)
        self.assertFalse((self.root / "requested").exists())
        self.assertEqual(manifest.read_bytes(), previous)
        self.assertEqual(client.read_bytes(), b"corrupt")

    def test_cache_cannot_write_into_published_targets(self) -> None:
        manifest = self.previous("x64")
        target = self.root / "x64"
        bundle = target / "bundle"
        bundle.mkdir()
        (bundle / "existing").write_bytes(b"previous")
        alias = self.root / "alias"
        alias.symlink_to(bundle, target_is_directory=True)
        for cache in (bundle / "cache", alias / "cache", target / "verify", target):
            with self.subTest(cache=cache):
                execution = self.run_builder(ROOT, "all", cache=cache)
                self.assertNotEqual(execution.returncode, 0)
                self.assertIn("cache inside published target x64", execution.stderr)
                self.assertEqual(
                    set(target.rglob("*")),
                    {bundle, bundle / "existing", target / "verify", manifest},
                )
                self.assertEqual(manifest.read_text(), "verified")
                self.assertEqual((bundle / "existing").read_bytes(), b"previous")

    def test_reports_unavailable_prebuilt_even_with_host_commands(self) -> None:
        marker = self.root / "invoked"
        commands = {"postgres.exe", "pg_ctl.exe", "initdb.exe"}
        for programs in windows_clients.get_requirements().values():
            commands.update(programs)
        for name in commands | {Path(program).stem for program in commands} | {"make", "gcc"}:
            command = self.root / name
            command.write_text(f"#!/bin/sh\necho invoked > '{marker}'\n")
            command.chmod(0o755)
        previous = self.previous("windows-x64")
        execution = self.run_builder(ROOT, "windows-x64")
        self.assertNotEqual(execution.returncode, 0)
        requested = (self.root / "requested").read_text()
        components = {archive.url: key for key, archive in get_desktop(ROOT).windows.items()}
        self.assertIn("windows-x64", execution.stderr)
        self.assertIn(components[requested], execution.stderr)
        self.assertIn("download interrupted", execution.stderr)
        self.assertEqual(previous.read_text(), "verified")
        self.assertFalse(marker.exists())

    def test_rejects_unsafe_zip_members_and_collisions(self) -> None:
        for bad in (
            "root/../escape",
            "/root/escape",
            "root/C:/escape",
            "root/evil\\escape",
            "root/BIN/A.exe",
            "root/linked",
        ):
            with self.subTest(bad=bad):
                archive = self.root / "bad.zip"
                with ZipFile(archive, "w") as source:
                    source.writestr("root/bin/a.exe", b"client")
                    member = ZipInfo(bad)
                    if bad.endswith("linked"):
                        member.external_attr = (stat.S_IFLNK | 0o777) << 16
                    source.writestr(member, b"../../escape")
                with TemporaryDirectory(dir=self.root) as directory:
                    stage = Path(directory)
                    with self.assertRaises(ValueError):
                        extract_zip(archive, stage.joinpath)
                    for path in stage.rglob("*"):
                        self.assertFalse(path.is_symlink())
                        if path.is_file():
                            self.assertEqual(path.read_bytes(), b"client")
                self.assertFalse((self.root / "escape").exists())

    def test_rejects_tar_links(self) -> None:
        for kind in (tarfile.SYMTYPE, tarfile.LNKTYPE):
            archive = self.root / "source.tar"
            stage = self.root / str(kind)
            with tarfile.open(archive, "w") as tar:
                tar.addfile(tarfile.TarInfo("one"))
                entry = tarfile.TarInfo("two")
                entry.type = kind
                entry.linkname = "../escape"
                tar.addfile(entry)
            with tarfile.open(archive) as source, self.assertRaisesRegex(ValueError, "link"):
                extract_tar(source, stage.joinpath)
            self.assertFalse((stage / "two").is_symlink())
            self.assertFalse((self.root / "escape").exists())

    def test_rejects_two_members_with_one_destination(self) -> None:
        archive = self.root / "source.tar"
        with tarfile.open(archive, "w") as tar:
            for name in ("one", "two"):
                tar.addfile(tarfile.TarInfo(name))
        with tarfile.open(archive) as source, self.assertRaises((ValueError, FileExistsError)):
            extract_tar(source, lambda name: self.root / "stage/payload")
        self.assertFalse((self.root / "payload").exists())

    def previous(self, target: str) -> Path:
        previous = self.root / target / "verify/manifest.json"
        previous.parent.mkdir(parents=True)
        previous.write_text("verified")
        return previous

    def test_restores_every_output_when_second_replacement_fails(self) -> None:
        targets = list(desktop_tools.PLATFORMS)
        previous = [self.previous(target) for target in targets]
        stage = self.root / "staging"
        (stage / "x64").mkdir(parents=True)
        with self.assertRaises(FileNotFoundError):
            publish(stage, self.root, targets)
        for manifest in previous:
            self.assertEqual(manifest.read_text(), "verified")

    def cache_archive(self, path: Path) -> str:
        digest = hashlib.sha256(path.read_bytes()).hexdigest()
        path.rename(self.root / digest)
        return digest

    def cache_deb(self, package: Path, *, version: str = "1.0", source: str = "") -> str:
        control = package / "DEBIAN/control"
        control.parent.mkdir(parents=True, exist_ok=True)
        control.write_text(
            f"Package: {package.name}\nVersion: {version}\nSource: {source or package.name}\nArchitecture: amd64\nMaintainer: Test <test@example.org>\nDescription: Test archive\n"
        )
        archive = self.root / "fixture.deb"
        subprocess.run(
            ["dpkg-deb", "-Znone", "--build", package, archive],
            check=True,
            stdout=subprocess.DEVNULL,
        )
        return self.cache_archive(archive)

    def stage_runtime(self, pins: Path) -> None:
        document = json.loads(pins.read_text())
        license_file = self.root / "OpenSSL-LICENSE"
        license_file.write_text("test OpenSSL license")
        checksum = self.cache_archive(license_file)
        document["openssl3"] = dict.fromkeys(document["openssl3"], checksum)
        for name, record in document["runtime"].items():
            package = self.root / name
            for member in record["files"]:
                path = package / "usr/lib/x86_64-linux-gnu" / member
                path.parent.mkdir(parents=True, exist_ok=True)
                shutil.copy(ROOT / "assets/tools/x64/postgresql/postgresql-17/bin/pg_waldump", path)
            notice = package / "usr/share/doc" / name / "copyright"
            notice.parent.mkdir(parents=True)
            notice.write_text("test copyright")
            if name == "base-files":
                common = package / "usr/share/common-licenses"
                common.mkdir()
                for license_name in COMMON:
                    (common / license_name).write_text("test license")
            record["sha256"]["amd64"] = self.cache_deb(
                package, version=record["version"], source=record["source"]
            )
        pins.write_text(json.dumps(document))

    def stage_postgres(self) -> str:
        package = self.root / "postgres"
        stage_server(package / "usr")
        notice = package / "usr/share/doc/postgresql-17/copyright"
        notice.parent.mkdir(parents=True)
        notice.write_text("test copyright")
        return self.cache_deb(package)

    def stage_clients(self, pins: Path) -> None:
        records = json.loads(pins.read_text())
        for client in records["archives"]:
            if client["architecture"] != "x64":
                continue
            if client["bundle"] == "mongodb":
                archive = self.root / "mongo.tar"
                with tarfile.open(archive, "w") as tar:
                    for file in client["files"]:
                        tar.add(ROOT / file["path"], arcname=file["member"])
                    for name in ("LICENSE.md", "THIRD-PARTY-NOTICES"):
                        notice = tarfile.TarInfo(Path(client["url"]).stem + "/" + name)
                        notice.size = 1
                        tar.addfile(notice, io.BytesIO(b"x"))
                client["sha256"] = self.cache_archive(archive)
            elif "/postgresql-17_" in client["url"]:
                client["sha256"] = self.stage_postgres()
            elif "/postgresql-client-" in client["url"]:
                package = self.root / Path(client["url"]).name.split("_")[0]
                copyright_file = package / "usr/share/doc" / package.name / "copyright"
                copyright_file.parent.mkdir(parents=True)
                copyright_file.write_text("test client notice")
                client["sha256"] = self.cache_deb(package)
        pins.write_text(json.dumps(records))

    def stage_sql_notices(self, pins: Path) -> None:
        lines = []
        for line in pins.read_text().splitlines():
            if "mysql-" in line or "mariadb-" in line:
                url = line.split()[1]
                archive = self.root / "notices.zip"
                with ZipFile(archive, "w") as vendor:
                    for name in ("LICENSE", "COPYING", "CREDITS", "THIRDPARTY"):
                        vendor.writestr("root/" + name, url)
                line = f"{self.cache_archive(archive)} {url}"
            lines.append(line)
        pins.write_text("\n".join(lines) + "\n")

    @unittest.skipUnless(shutil.which("patchelf"), "Desktop assembly requires patchelf")
    def test_all_preserves_outputs_when_second_preparation_fails(self) -> None:
        checkout = self.root / "checkout"
        subprocess.run(["git", "init", "-q", checkout], check=True)
        (checkout / "backend").symlink_to(ROOT / "backend", target_is_directory=True)
        assets = checkout / "assets/tools"
        shutil.copytree(ROOT / "assets/tools", assets, symlinks=True)

        def snapshot(*directories: Path) -> dict[Path, tuple[str, int]]:
            return {
                path: (get_file_sha256(path), stat.S_IMODE(path.stat().st_mode))
                for directory in directories
                for path in directory.rglob("*")
                if path.is_file()
            }

        original = snapshot(assets)
        scripts = checkout / "scripts"
        scripts.mkdir()
        for folder in ("desktop", "dependencies"):
            shutil.copytree(ROOT / "scripts" / folder, scripts / folder)
        for script in ("desktop_tools.py", "windows_clients.py"):
            shutil.copy(ROOT / "scripts" / script, scripts / script)
        pins = checkout / "tools/dependencies"
        shutil.copytree(ROOT / "tools/dependencies", pins)
        self.stage_clients(pins / "clients.json")
        self.stage_runtime(pins / "desktop.json")
        self.stage_sql_notices(pins / "windows-clients.txt")
        previous_x64 = self.previous("x64")
        with Path("/dev/full").open("wb") as full:
            success = self.run_builder(checkout, "x64", stdout=full.fileno())
        self.assertEqual(success.returncode, 0, success.stderr)
        self.assertNotEqual(previous_x64.read_text(), "verified")
        self.assertEqual(snapshot(assets), original)
        self.previous("arm")
        self.previous("windows-x64")
        outputs = [self.root / target for target in desktop_tools.PLATFORMS]
        previous = snapshot(*outputs, checkout / "assets/desktop")
        previous_root = self.root / "x64"
        mongo = Path("assets/tools/x64/mongodb/bin")
        for program in ("mongodump", "mongorestore"):
            relative = mongo / program
            self.assertEqual(
                get_file_sha256(previous_root / "bundle" / relative),
                original[checkout / relative][0],
            )
        readers = previous_root / "bundle/sqlite-reader-binaries"
        for arch, machine in (("amd64", 62), ("arm64", 183)):
            reader = readers / f"databasus-sqlite-reader-linux-{arch}"
            with reader.open("rb") as stream:
                header = stream.read(20)
            self.assertEqual(header[:6], b"\x7fELF\x02\x01")
            self.assertEqual(int.from_bytes(header[18:20], "little"), machine)
        desktop = pins / "desktop.json"
        records = json.loads(desktop.read_text())
        licenses = previous_root / "bundle/licenses"
        (license_file,) = licenses.glob("OpenSSL-*-LICENSE.txt")
        release = license_file.name.split("-")[1]
        tag = f"openssl-{release}"
        self.assertEqual(license_file.read_text(), "test OpenSSL license")
        notice = license_file.with_name(f"OpenSSL-{release}-NOTICE.txt")
        self.assertIn(f"OpenSSL {release}", notice.read_text())
        self.assertIn(tag, (licenses / "SOURCES.txt").read_text())
        updated_license = self.root / "new-license"
        updated_license.write_text("replacement OpenSSL license")
        records["openssl3"][release] = self.cache_archive(updated_license)
        desktop.write_text(json.dumps(records))

        def assert_build_fails(target: str, *details: str) -> str:
            directories = {path for path in self.root.iterdir() if path.is_dir()}
            execution = self.run_builder(checkout, target)
            self.assertEqual({path for path in self.root.iterdir() if path.is_dir()}, directories)
            self.assertNotEqual(execution.returncode, 0)
            for detail in details:
                self.assertIn(detail, execution.stderr)
            self.assertEqual(snapshot(*outputs, checkout / "assets/desktop"), previous)
            self.assertEqual(snapshot(assets), original)
            return execution.stderr

        failure = assert_build_fails("all", "arm", "download interrupted")
        pins_for_build = get_desktop(checkout)
        components = {
            item.url: item.bundle for item in pins_for_build.clients if item.architecture == "arm"
        }
        components.update(
            {pin.archive.url: name for name, pin in pins_for_build.runtime["arm"].items()}
        )
        requested = (self.root / "requested").read_text()
        self.assertIn(components[requested], failure)

        windows = pins / "windows-clients.txt"
        original_pins = windows.read_text()
        archive = self.root / "unsafe.zip"
        mysql = pins_for_build.windows["mysql-8.0"]
        shutil.copyfile(self.root / mysql.sha256, archive)
        with ZipFile(archive, "a") as vendor:
            vendor.writestr("root/../escape", b"unsafe")
        windows.write_text(original_pins.replace(mysql.sha256, self.cache_archive(archive)))
        assert_build_fails("x64", "escape")
        self.assertFalse((self.root / "escape").exists())
        windows.write_text(original_pins)

        runtime = records["runtime"]["libssl3"]
        runtime["files"].remove("libcrypto.so.3")
        desktop.write_text(json.dumps(records))
        assert_build_fails("x64", "libcrypto.so.3")
        runtime["files"].append("libcrypto.so.3")
        desktop.write_text(json.dumps(records))

        package = self.root / "postgres"
        (package / "usr/share/postgresql/17/system_functions.sql").unlink()
        clients = pins / "clients.json"
        document = json.loads(clients.read_text())
        server = next(
            item
            for item in document["archives"]
            if "/postgresql-17_" in item["url"] and item["architecture"] == "x64"
        )
        server["sha256"] = self.cache_deb(package)
        clients.write_text(json.dumps(document))
        assert_build_fails("x64", "system_functions.sql")
