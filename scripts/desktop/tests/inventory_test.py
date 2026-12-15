import hashlib
import json
import os
import shutil
import subprocess
import tarfile
import unittest
from dataclasses import replace
from pathlib import Path
from tempfile import TemporaryDirectory
from zipfile import ZipFile

import windows_clients
from dependencies.client_bundles import get_file_sha256
from dependencies.desktop import VISUAL_CPP_BIN, Archive, Desktop, License, get_desktop

from desktop import relocate
from desktop.inputs import Inputs
from desktop.inventory import check_inventory, get_hashes
from desktop.linux import PG_PREFIX, SHARE, install_mongo, set_paths
from desktop.notices import (
    check_edb_sources,
    get_edb_sources,
    install_notices,
    install_openssl,
    install_runtime_notice,
)
from desktop.relocate import check_files
from desktop.tests.postgres import stage_server

ROOT = Path(__file__).resolve().parents[3]


class InventoryTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name)
        self.tools = self.root / "x64"

    def test_offline_inventory_matches_the_backend_on_every_target(self) -> None:
        commands = json.loads((ROOT / "tools/dependencies/desktop.json").read_text())["commands"]
        for system, arch in (("linux", "amd64"), ("linux", "arm64"), ("windows", "amd64")):
            with self.subTest(system=system, arch=arch):
                suffix = ".exe" if system == "windows" else ""
                inventory = {
                    folder: sorted(name + suffix for name in names)
                    for folder, names in commands.items()
                    if arch != "arm64" or folder != "mysql/mysql-5.7/bin"
                }
                backend = windows_clients.get_requirements(system, arch)
                self.assertEqual(
                    inventory, {folder: sorted(names) for folder, names in backend.items()}
                )

    def test_rejects_each_missing_or_swapped_linux_reader(self) -> None:
        readers = self.root / "sqlite-reader-binaries"
        readers.mkdir()
        for arch, key in (("amd64", "x64"), ("arm64", "arm")):
            path = readers / f"databasus-sqlite-reader-linux-{arch}"
            shutil.copy(ROOT / "assets/tools" / key / "postgresql/postgresql-17/bin/psql", path)
        get_hashes(self.root)
        for arch, other in (("amd64", "arm64"), ("arm64", "amd64")):
            with self.subTest(arch=arch):
                reader = readers / f"databasus-sqlite-reader-linux-{arch}"
                original = reader.read_bytes()
                reader.unlink()
                with self.assertRaisesRegex(FileNotFoundError, reader.name):
                    get_hashes(self.root)
                shutil.copy(readers / f"databasus-sqlite-reader-linux-{other}", reader)
                with self.assertRaisesRegex(ValueError, reader.name + ": wrong"):
                    get_hashes(self.root)
                reader.write_bytes(original)

    def test_rejects_missing_command_incomplete_server_and_extra_wal_program(self) -> None:
        commands = {"postgresql/postgresql-17/bin": ["psql"]}
        binary = ROOT / "assets/tools/x64/postgresql/postgresql-17/bin/psql"
        stage_server(self.tools / PG_PREFIX)
        client = Path("postgresql/postgresql-17/bin/psql")
        (self.tools / client).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy(binary, self.tools / client)
        check_inventory(self.tools, commands)
        (self.tools / client).unlink()
        with self.assertRaisesRegex(
            ValueError, "missing command postgresql/postgresql-17/bin/psql"
        ):
            check_inventory(self.tools, commands)
        shutil.copy(ROOT / "assets/tools/arm" / client, self.tools / client)
        with self.assertRaisesRegex(ValueError, "postgresql-17/bin/psql: wrong .*x64"):
            check_inventory(self.tools, commands)
        shutil.copy(binary, self.tools / client)
        catalog = self.tools / SHARE / "postgres.bki"
        catalog.unlink()
        with self.assertRaisesRegex(ValueError, "missing PostgreSQL resource.*postgres.bki"):
            check_inventory(self.tools, commands)
        catalog.write_text("test catalog")
        (self.tools / SHARE / "pg_waldump").touch()
        with self.assertRaisesRegex(ValueError, "unexpected command.*pg_waldump"):
            check_inventory(self.tools, commands)

    def test_names_component_and_missing_notice(self) -> None:
        archive = self.root / "mongodb.zip"
        with ZipFile(archive, "w") as vendor:
            vendor.writestr("mongodb/LICENSE.md", "license")
        digest = hashlib.sha256(archive.read_bytes()).hexdigest()
        archive.rename(self.root / digest)
        desktop = Desktop(
            clients=(),
            windows={"mongodb": Archive("https://example.invalid/mongodb.zip", digest)},
            releases={"mongodb": "100.20.1"},
            windows_notices={},
            runtime={},
            openssl3={},
        )
        with self.assertRaisesRegex(ValueError, "mongodb/THIRD-PARTY-NOTICES"):
            install_notices(Inputs("windows-x64", self.root), desktop, self.root / "licenses")
        with self.assertRaisesRegex(ValueError, "mongodb/THIRD-PARTY-NOTICES"):
            check_files(self.root, {"licenses/mongodb/THIRD-PARTY-NOTICES": "a" * 64})

    def test_edb_dll_sources_match_headers_and_must_be_distributed(self) -> None:
        bundle = "postgresql-17"
        binaries = self.root / "assets/tools/windows-x64/postgresql" / bundle / "bin"
        binaries.mkdir(parents=True)
        archive = self.root / "edb.zip"
        for name in ("libiconv-2.dll", "libintl-9.dll"):
            (binaries / name).touch()
        with ZipFile(archive, "w") as vendor:
            vendor.writestr("pgsql/include/iconv.h", "#define _LIBICONV_VERSION 0x010f")
            vendor.writestr("pgsql/include/libintl.h", "#define LIBINTL_VERSION 0x001308")
        entries = get_edb_sources(archive, bundle, binaries)
        self.assertIn("libiconv-1.15.tar.gz", entries[binaries / "libiconv-2.dll"])
        self.assertIn("gettext-0.19.8.tar.gz", entries[binaries / "libintl-9.dll"])
        sources = self.root / "licenses/SOURCES.txt"
        sources.parent.mkdir()
        sources.write_text("\n".join(entries.values()))
        check_edb_sources(self.root, entries)
        for path, line in entries.items():
            sources.write_text(line)
            missing = next(other for other in entries if other != path)
            with self.assertRaisesRegex(ValueError, missing.name + " source"):
                check_edb_sources(self.root, entries)
        with ZipFile(archive, "w") as vendor:
            vendor.writestr("pgsql/include/iconv.h", "#define _LIBICONV_VERSION 0xffff")
        with self.assertRaisesRegex(ValueError, "missing source information for libiconv"):
            get_edb_sources(archive, bundle, binaries)

    def test_runtime_requires_its_own_microsoft_terms(self) -> None:
        licenses = self.root / "licenses"
        vendor = licenses / "mariadb-13.0/THIRDPARTY"
        vendor.parent.mkdir(parents=True)
        vendor.write_text("MariaDB")
        with self.assertRaisesRegex(ValueError, "visual-cpp-LICENSE.docx"):
            install_runtime_notice(licenses, "14.0.0.0")

    def test_compares_mongo_with_the_vendor_members(self) -> None:
        client = next(
            item
            for item in get_desktop(ROOT).clients
            if item.bundle == "mongodb" and item.architecture == "x64"
        )
        archive = self.root / "mongo.tar"
        for changed in (False, True):
            with tarfile.open(archive, "w") as tar:
                for record in client.files:
                    if changed and record == client.files[-1]:
                        tar.addfile(tarfile.TarInfo(record.member))
                    else:
                        tar.add(ROOT / record.path, arcname=record.member)
            if changed:
                with self.assertRaisesRegex(
                    ValueError, "vendor mismatch: .*" + Path(client.files[-1].member).name
                ):
                    install_mongo(archive, client, self.root / "licenses")
            else:
                install_mongo(archive, client, self.root / "licenses")

    def stage_installation(self) -> Path:
        key = "arm" if os.uname().machine == "aarch64" else "x64"
        arch = "arm64" if key == "arm" else "amd64"
        commands = windows_clients.get_requirements("linux", arch)
        releases = get_desktop(ROOT).releases
        tools = self.root / "bundle/assets/tools" / key
        for folder, names in commands.items():
            (tools / folder).mkdir(parents=True)
            for name in names:
                path = tools / folder / name
                if folder in {"mongodb/bin", "mysql/mysql-8.4/bin"}:
                    shutil.copy(ROOT / "assets/tools" / key / folder / name, path)
                    continue
                release = releases[path.parent.parent.name]
                output = {
                    "postgresql": f"{name} (PostgreSQL) {release}",
                    "mysql": f"{name} Ver {release}",
                    "mariadb": f"{name} {release}-MariaDB",
                }[folder.split("/")[0]]
                path.write_text(f"#!/bin/sh\necho '{output}'\n")
                path.chmod(0o755)
        subprocess.run(
            ["go", "-C", "backend", "build", "-o", self.root / "clients", "./tools/desktopclients"],
            cwd=ROOT,
            check=True,
        )
        self.reference = {
            "target": key,
            "libraries": {},
            "commands": commands,
            "mongo": releases["mongodb"],
        }
        self.check_clients()
        return tools

    def check_clients(self, *, update_hashes: bool = True) -> None:
        bundle = self.root / "bundle"
        if update_hashes:
            files = {
                path.relative_to(bundle).as_posix(): get_file_sha256(path)
                for path in bundle.rglob("*")
                if path.is_file()
            }
            (self.root / "manifest.json").write_text(json.dumps({**self.reference, "files": files}))
        relocate.check_installation(
            bundle, self.root, {"HOME": str(self.root), "PATH": str(self.root)}
        )

    def test_installation_rejects_wrong_or_unreadable_mongo_versions(self) -> None:
        tools = self.stage_installation()
        for name in ("mongodump", "mongorestore"):
            path = tools / "mongodb/bin" / name
            original = path.read_bytes()
            for report in (f"{name} version: 100.0.0", "unreadable"):
                with self.subTest(name=name, report=report):
                    path.write_text(f"#!/bin/sh\necho '{report}'\n")
                    with self.assertRaisesRegex(
                        ValueError,
                        rf"{name}: expected {self.reference['mongo']}, reported {report}",
                    ):
                        self.check_clients()
            path.write_bytes(original)

    def test_rejects_another_mysql_build_with_identical_version_output(self) -> None:
        tools = self.stage_installation()
        client = tools / "mysql/mysql-8.4/bin/mysql"
        version = subprocess.check_output([client, "--version"], text=True)
        self.assertRegex(version, r"Ver 8\.4\.\d+ ")
        with client.open("ab") as stream:
            stream.write(b"changed")
        self.assertEqual(subprocess.check_output([client, "--version"], text=True), version)
        with self.assertRaisesRegex(ValueError, "SHA256 mismatch: .*mysql"):
            self.check_clients(update_hashes=False)

        shutil.copy(ROOT / "assets/tools" / tools.name / "mysql/mysql-8.0/bin/mysql", client)
        with self.assertRaisesRegex(ValueError, r"8\.0\."):
            self.check_clients()

    def test_windows_assembly_requires_matching_openssl_materials_for_mysql_80(self) -> None:
        desktop = get_desktop(ROOT)
        tools = self.root / "assets/tools/windows-x64"
        folder = tools / "mysql/mysql-8.0/bin"
        folder.mkdir(parents=True)
        crypto = folder / "libcrypto-3-x64.dll"
        crypto.write_bytes(b"OpenSSL 3.5.5 ")
        (folder / "libssl-3-x64.dll").write_bytes("3.5.5\0".encode("utf-16-le"))
        archive = self.root / "mysql.zip"
        with ZipFile(archive, "w") as vendor:
            vendor.writestr("mysql/LICENSE", "MySQL license")
        digest = get_file_sha256(archive)
        archive.rename(self.root / digest)
        materials = self.root / "terms"
        materials.write_text("test terms")
        terms = get_file_sha256(materials)
        materials.rename(self.root / terms)
        runtime = tools / VISUAL_CPP_BIN
        runtime.mkdir(parents=True)
        for name in windows_clients.RUNTIME:
            (runtime / name).write_bytes(
                (desktop.windows_notices["visual-cpp"].version + "\0").encode("utf-16-le")
            )
        desktop = replace(
            desktop,
            windows={"mysql-8.0": replace(desktop.windows["mysql-8.0"], sha256=digest)},
            releases={"mysql-8.0": desktop.releases["mysql-8.0"]},
            openssl3={},
            windows_notices={
                key: replace(pin, sha256=terms) for key, pin in desktop.windows_notices.items()
            },
        )
        inputs = Inputs("windows-x64", self.root)
        licenses = self.root / "licenses"
        pin = License("https://example.invalid/LICENSE.txt", "a" * 64, "3.5.5")
        with self.assertRaisesRegex(ValueError, "mysql-8.0.*OpenSSL 3.5.5"):
            install_notices(inputs, desktop, licenses)
        desktop.openssl3["3.5.5"] = pin
        (self.root / pin.sha256).write_text("wrong license")
        shutil.rmtree(licenses)
        with self.assertRaisesRegex(ValueError, "mysql-8.0.*OpenSSL 3.5.5.*SHA-256"):
            install_notices(inputs, desktop, licenses)
        desktop.openssl3["3.5.5"] = replace(pin, sha256=terms)
        shutil.rmtree(licenses)
        install_notices(inputs, desktop, licenses)
        self.assertIn("mysql-8.0 OpenSSL 3.5.5", (licenses / "SOURCES.txt").read_text())
        self.assertIn("OpenSSL 3.5.5", (licenses / "OpenSSL-3.5.5-NOTICE.txt").read_text())
        self.assertEqual((licenses / "OpenSSL-3.5.5-LICENSE.txt").read_text(), "test terms")

    def test_private_openssl_rejects_a_license_for_another_release(self) -> None:
        for target, relative in (
            ("x64", "lib/private/libcrypto.so.3"),
            ("arm", "lib/private/libcrypto.so.3"),
            ("windows-x64", "bin/libcrypto-3-x64.dll"),
        ):
            with self.subTest(target=target):
                crypto = self.root / "assets/tools" / target / "mysql/mysql-26" / relative
                crypto.parent.mkdir(parents=True)
                crypto.write_bytes(b"OpenSSL 3.0.22 ")
                if target == "windows-x64":
                    crypto.with_name("libssl-3-x64.dll").write_bytes("3.0.22\0".encode("utf-16-le"))
                with self.assertRaisesRegex(ValueError, "libcrypto.*OpenSSL"):
                    install_openssl(
                        Inputs(target, self.root),
                        get_desktop(ROOT),
                        self.root / "licenses",
                    )

    def test_requires_private_openssl_and_transitive_dependencies(self) -> None:
        private = self.tools / "mysql/mysql-26/lib/private"
        private.mkdir(parents=True)
        source = ROOT / "assets/tools/x64/mysql/mysql-26/lib/private"
        shutil.copy(source / "libssl.so.3", private)
        common = self.tools / "lib"
        common.mkdir()

        with self.assertRaisesRegex(ValueError, "libssl.so.3.*missing library libcrypto.so.3"):
            set_paths(self.tools)
        shutil.copy(source / "libcrypto.so.3", private)
        dependencies = set_paths(self.tools)
        self.assertEqual(
            dependencies["mysql/mysql-26/lib/private/libssl.so.3"]["libcrypto.so.3"],
            "mysql/mysql-26/lib/private/libcrypto.so.3",
        )
        self.assertEqual(
            (private / "libssl.so.3").read_bytes(), (source / "libssl.so.3").read_bytes()
        )

    @unittest.skipUnless(shutil.which("patchelf"), "Desktop RUNPATH staging needs patchelf")
    def test_mysql_26_loader_prefers_private_openssl(self) -> None:
        key = "arm" if os.uname().machine == "aarch64" else "x64"
        tools = self.root / key
        folder = Path("mysql/mysql-26")
        shutil.copytree(ROOT / "assets/tools" / key / folder, tools / folder)
        common = tools / "lib"
        common.mkdir()
        triplet = os.uname().machine + "-linux-gnu"
        for name in ("libssl.so.3", "libcrypto.so.3", "libncurses.so.6", "libtinfo.so.6"):
            shutil.copy(Path("/usr/lib") / triplet / name, common)
        set_paths(tools)
        for binary in ("mysql", "mysqldump"):
            program = (folder / "bin" / binary).as_posix()
            required = {
                name: (folder / "lib/private" / name).as_posix()
                for name in ("libssl.so.3", "libcrypto.so.3")
            }
            relocate.check_libraries(
                tools, {program: required}, {"PATH": str(self.root), "HOME": str(self.root)}
            )
