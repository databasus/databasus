"""Run the installed Debian journey under the shared test runner."""

import json
import os
import shutil
import subprocess
import sys
from pathlib import Path

from desktop_build import get_build_commands, get_revision
from desktop_package import package

from desktop.clients import ROOT
from desktop.debian import Debian, DesktopNetwork, docker, prepare_display
from desktop.orders import Orders

BASELINE_REVISION = "ccc02560c1b6b6370fb15815dc5c53eeacbbf44c"
BASELINE_VERSION = "0.0.1"
CANDIDATE_VERSION = "0.0.2"


def build_baseline(work: Path) -> Path:
    source = work / "baseline"
    source.mkdir()
    if subprocess.run(["git", "cat-file", "-e", BASELINE_REVISION]).returncode:
        subprocess.run(["git", "fetch", "--depth=1", "origin", BASELINE_REVISION], check=True)

    export = """
        git archive "$1" backend frontend desktop scripts \
            assets/desktop/x64 assets/tools/x64 assets/logo-square.png | tar -xf - -C "$2"
    """
    subprocess.run(
        ["bash", "-o", "pipefail", "-c", export, "export", BASELINE_REVISION, source], check=True
    )

    for file in ("build.js", "version.cjs"):
        shutil.copyfile(ROOT / "desktop" / file, source / "desktop" / file)

    environment = {**os.environ, "VITE_APP_VERSION": BASELINE_VERSION}
    for command in get_build_commands("linux-x64", source, revision=BASELINE_REVISION).values():
        subprocess.run(command, cwd=source, env=environment, check=True)

    return package(source / "desktop/linux-x64", destination=work, revision=BASELINE_REVISION)


def main(work: Path, app: Path) -> None:
    revision = get_revision()
    if revision == BASELINE_REVISION:
        raise ValueError("the candidate must differ from the pinned baseline")

    print("Packaging candidate", CANDIDATE_VERSION, revision)
    candidate = package(app, destination=work, revision=revision)
    print("Building", BASELINE_VERSION, "from", BASELINE_REVISION)
    baseline = build_baseline(work)

    prepare_display(work)
    network = DesktopNetwork(work)
    orders = Orders(network)
    first = Debian(network, baseline, BASELINE_VERSION)
    first.launch("register", password=orders.password, access=orders.access, secret=orders.secret)

    docker("cp", first.container + ":/tmp/key", str(work))
    catalog = json.loads(first.admin("cat /tmp/catalog"))
    backup = catalog["backupId"].encode()
    if not any(backup in entry for entry in orders.get_objects()):
        raise ValueError("scheduled backup missing in MinIO")

    first.install(candidate, CANDIDATE_VERSION)
    first.launch("upgrade", password=orders.password, catalog=catalog)
    orders.compare("upgraded")

    docker("cp", first.container + ":/tmp/archive", str(work))
    remote = orders.get_objects()

    print("Removing Desktop and checking retained files")
    first.admin(r"""
        cd /home/tester/.local/share/databasus
        test -s desktop.json
        test -s databasus-data/secret.key
        local=$(find databasus-data/backups -name '*.dbbackup' -exec cmp -s '{}' /tmp/archive \; -print)
        test -n "$local"
        echo untouched > "$(dirname "$local")/neighbor"
        cp -a . /tmp/retained
        apt-get remove -y databasus-desktop
        test ! -e /opt/databasus/databasus-desktop
        test ! -e /usr/share/applications/databasus.desktop
        diff -qr /tmp/retained .
    """)
    if not remote or not remote.issubset(orders.get_objects()):
        raise ValueError("remote objects changed on removal")

    first.install(candidate, CANDIDATE_VERSION)
    first.admin("diff -qr /tmp/retained /home/tester/.local/share/databasus")
    first.launch("reinstall", catalog=catalog)
    if not remote.issubset(orders.get_objects()):
        raise ValueError("remote objects changed on reinstall")

    docker("rm", "-f", first.container)

    second = Debian(network, candidate, CANDIDATE_VERSION)
    second.copy(work / "key", "/tmp/key")
    second.copy(work / "archive", "/tmp/archive")
    second.admin("chown tester /tmp/key /tmp/archive")
    second.launch("recover", password=orders.password, catalog=catalog)
    orders.compare("recovered")


if __name__ == "__main__":
    main(Path(sys.argv[1]), Path(sys.argv[2]))
