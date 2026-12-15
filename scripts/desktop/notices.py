import os
import re
import shutil
import subprocess
from pathlib import Path
from zipfile import ZipFile

from dependencies.desktop import (
    VISUAL_CPP_BIN,
    VISUAL_CPP_PROVIDER,
    Archive,
    Desktop,
)
from windows_clients import RUNTIME

from desktop.inputs import Inputs, extract_deb, extract_zip

VENDORS = {
    "mysql": ("LICENSE",),
    "mariadb": ("COPYING", "CREDITS", "THIRDPARTY"),
    "mongodb": ("LICENSE.md", "THIRD-PARTY-NOTICES"),
    "postgresql": ("server_license.txt", "commandlinetools_3rd_party_licenses.txt"),
}


EDB_LIBRARIES = {
    "libiconv": (
        "iconv.h",
        "_LIBICONV_VERSION",
        {0x010F: ("libiconv-2.dll", "1.15"), 0x0113: ("libiconv-2.dll", "1.19")},
    ),
    "gettext": (
        "libintl.h",
        "LIBINTL_VERSION",
        {0x001308: ("libintl-9.dll", "0.19.8"), 0x010000: ("libintl-8.dll", "1.0")},
    ),
}


def get_edb_sources(archive: Path, bundle: str, bin_dir: Path) -> dict[Path, str]:
    entries: dict[Path, str] = {}
    with ZipFile(archive) as source:
        for component, (header, macro, releases) in EDB_LIBRARIES.items():
            text = source.read("pgsql/include/" + header).decode(errors="replace")
            match = re.search(rf"^#define\s+{macro}\s+(0x[0-9a-fA-F]+)\b", text, re.MULTILINE)
            if not match or int(match[1], 16) not in releases:
                raise ValueError(
                    f"{bundle}: missing source information for {component} in {header}"
                )
            filename, version = releases[int(match[1], 16)]
            path = bin_dir / filename
            if not path.is_file():
                raise ValueError(f"{bundle}: missing {filename} for {component} {version}")
            entries[path] = (
                f"{bundle} {filename} {component} {version} https://ftp.gnu.org/gnu/{component}/{component}-{version}.tar.gz"
            )
    return entries


def check_edb_sources(root: Path, entries: dict[Path, str]) -> None:
    lines = set((root / "licenses/SOURCES.txt").read_text().splitlines())
    for path in (root / "assets/tools/windows-x64/postgresql").glob("*/bin/*.dll"):
        if (
            path.name.lower().startswith(("libiconv-", "libintl-"))
            and entries.get(path) not in lines
        ):
            raise ValueError(
                f"{path.parent.parent.name}: missing {path.name} source in SOURCES.txt"
            )


def require_notice(path: Path) -> None:
    if not path.is_file() or not path.stat().st_size:
        raise ValueError(f"missing notice: {path}")


def install_openssl(inputs: Inputs, desktop: Desktop, root: Path) -> list[str]:
    tools = root.parent / "assets/tools" / inputs.target
    windows = inputs.target == "windows-x64"
    libraries = (
        sorted(tools.rglob("libcrypto*.dll", case_sensitive=False))
        if windows
        else [tools / "mysql/mysql-26/lib/private/libcrypto.so.3"]
    )
    sources = []
    clients: dict[str, list[str]] = {}
    licenses: dict[str, Path] = {}
    for crypto in libraries:
        bundle = crypto.parent.parent.name if windows else "mysql-26"
        match = re.search(rb"OpenSSL ([0-9.]+[a-z]*) ", crypto.read_bytes())
        if not match:
            raise ValueError(f"{crypto}: unknown OpenSSL version")
        version = match[1].decode()
        if windows:
            ssl = crypto.with_name(crypto.name.lower().replace("libcrypto", "libssl"))
            legacy = version.startswith("1.1.1")
            marker = (
                f"OpenSSL {version} ".encode() if legacy else (version + "\0").encode("utf-16-le")
            )
            if marker not in ssl.read_bytes():
                raise ValueError(f"{ssl}: expected OpenSSL {version}")
            if legacy:
                require_notice(root / "openssl-1.1.1-LICENSE")
                sources.append(f"{bundle} OpenSSL {version} See openssl-1.1.1-LICENSE")
                continue
        if version not in desktop.openssl3:
            raise ValueError(f"{crypto}: missing license for OpenSSL {version}")
        clients.setdefault(version, []).append(bundle)

    for version, bundles in clients.items():
        pin = desktop.openssl3[version]
        if pin.sha256 not in licenses:
            path = root / f"OpenSSL-{version}-LICENSE.txt"
            shutil.copyfile(inputs.fetch(f"{bundles[0]} OpenSSL {version}", pin), path)
            require_notice(path)
            licenses[pin.sha256] = path
        license_path = licenses[pin.sha256]
        source = f"https://github.com/openssl/openssl/tree/openssl-{version}"
        notice = root / f"OpenSSL-{version}-NOTICE.txt"
        notice.write_text(
            f"OpenSSL {version} (libcrypto and libssl)\n"
            "Copyright (c) 1998-2026 The OpenSSL Project Authors\n"
            "Copyright (c) 1995-1998 Eric A. Young, Tim J. Hudson\n"
            f"Apache License 2.0. See {license_path.name}.\n{source}\n"
        )
        require_notice(notice)
        sources.extend(
            f"{bundle} OpenSSL {version} {source} See {notice.name}" for bundle in bundles
        )
    return sources


def install_notices(inputs: Inputs, desktop: Desktop, root: Path) -> None:
    root.mkdir(exist_ok=True)
    windows = inputs.target == "windows-x64"
    key = "x64" if windows else inputs.target
    sources = []
    edb_sources: dict[Path, str] = {}
    for bundle, version in desktop.releases.items():
        if bundle == "mysql-5.7" and key == "arm":
            continue
        engine = bundle.split("-")[0]
        folder = root / bundle
        notices = VENDORS[engine]
        if engine == "postgresql" and (not windows or bundle in {"postgresql-12", "postgresql-13"}):
            package = "postgresql-client-" + bundle.split("-")[1]
            client = next(
                item
                for item in desktop.clients
                if item.bundle == bundle
                and item.architecture == key
                and any(file.path.endswith("/pg_dump") for file in item.files)
            )
            archive = inputs.fetch(bundle, Archive(client.url, client.sha256))
            notices = ("copyright",)
            extract_deb(archive, {f"usr/share/doc/{package}/copyright": folder / "copyright"}.get)
        elif engine != "mongodb" or windows:
            archive = inputs.fetch(bundle, desktop.windows[bundle])
            extract_zip(archive, {name: folder / name for name in notices}.get)
        if windows and engine == "postgresql":
            binaries = root.parent / "assets/tools/windows-x64/postgresql" / bundle / "bin"
            edb_sources.update(
                get_edb_sources(inputs.fetch(bundle, desktop.windows[bundle]), bundle, binaries)
            )
        for notice in notices:
            require_notice(folder / notice)
        source = {
            "postgresql": f"https://www.postgresql.org/ftp/source/v{version}/",
            "mariadb": f"https://archive.mariadb.org/mariadb-{version}/source/",
            "mysql": f"https://cdn.mysql.com/{'archives/mysql' if bundle == 'mysql-5.7' else 'Downloads/MySQL'}-{'.'.join(version.split('.')[:2])}/mysql-{version}.tar.gz",
            "mongodb": f"https://github.com/mongodb/mongo-tools/tree/{version}",
        }[engine]
        sources.append(f"{bundle} {version} {source}")
    if windows:
        for component, record in desktop.windows_notices.items():
            path = root / f"{component}-LICENSE"
            if component == "visual-cpp":
                path = path.with_suffix(".docx")
            shutil.copyfile(inputs.fetch(component, record), path)
            require_notice(path)
            sources.append(f"{component} license text {record.url}")
        sources.extend(edb_sources.values())
        runtime_version = desktop.windows_notices["visual-cpp"].version
        install_runtime_notice(root, runtime_version)
        sources.append(
            f"Microsoft Visual C++ runtime {runtime_version} (x64). See visual-cpp-NOTICE.txt and visual-cpp-LICENSE.docx."
        )
    else:
        for name, package_record in desktop.runtime[key].items():
            require_notice(root / name / "copyright")
            sources.append(f"{name} {package_record.version} {package_record.source}")
    sources.extend(install_openssl(inputs, desktop, root))
    (root / "SOURCES.txt").write_text("\n".join(sorted(sources)) + "\n")

    if windows:
        check_edb_sources(root.parent, edb_sources)


def install_runtime_notice(root: Path, runtime_version: str) -> None:
    require_notice(root / "visual-cpp-LICENSE.docx")
    binaries = root.parent / "assets/tools/windows-x64" / VISUAL_CPP_BIN
    for name in RUNTIME:
        if (runtime_version + "\0").encode("utf-16-le") not in (binaries / name).read_bytes():
            raise ValueError(f"{name}: expected Visual C++ runtime {runtime_version}")
    (root / "visual-cpp-NOTICE.txt").write_text(
        f"Microsoft Visual C++ 2015-2022 Runtime {runtime_version} (x64)\n"
        "Copyright (c) Microsoft Corporation. All rights reserved.\n"
        f"Files from the {VISUAL_CPP_PROVIDER} Windows archive: {', '.join(RUNTIME)}.\n"
        "Microsoft runtime terms: visual-cpp-LICENSE.docx (https://visualstudio.microsoft.com/vs2022-cruntime/).\n"
        "Redistribution requires an applicable Visual Studio license. Check the Visual C++ Runtime Files section of "
        "https://learn.microsoft.com/en-us/visualstudio/releases/2022/redistribution#visual-c-runtime-files "
        "and the Distributable Code terms for the licensed edition before distribution.\n"
    )


def install_reader_notices(backend: Path, root: Path) -> None:
    modules: set[str] = set()
    for arch in ("amd64", "arm64"):
        listing = subprocess.check_output(
            [
                "go",
                "list",
                "-mod=readonly",
                "-deps",
                "-f",
                "{{with .Module}}{{if .Version}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}",
                "./cmd/sqlite-reader",
            ],
            cwd=backend,
            env={**os.environ, "GOOS": "linux", "GOARCH": arch, "CGO_ENABLED": "0"},
            text=True,
        )
        modules.update(listing.splitlines())
    toolchain = Path(
        subprocess.check_output(["go", "env", "GOROOT"], cwd=backend, text=True).strip()
    )
    root.mkdir(parents=True)
    shutil.copyfile(toolchain / "LICENSE", root / "Go-LICENSE")
    for module in sorted(modules):
        name, version, directory = module.split(" ", 2)
        target = root / f"{name}@{version}"
        target.mkdir(parents=True)
        for path in Path(directory).iterdir():
            if (
                path.name.upper().startswith(("LICENSE", "LICENCE", "NOTICE", "COPYING", "PATENTS"))
                and path.is_file()
            ):
                shutil.copyfile(path, target / path.name)
        if not any(target.iterdir()):
            raise ValueError(f"{name}: missing license")
