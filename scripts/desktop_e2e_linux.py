"""Run the installed Linux journey under the shared test runner."""

import json
import os
import shutil
import subprocess
import sys
from pathlib import Path
from tempfile import TemporaryDirectory

import desktop_build as build
from desktop_build import BASELINE_REVISION, BASELINE_VERSION, CANDIDATE_VERSION, get_revision
from desktop_package import LINUX_METHODS, package
from desktop_tools import ARCHES, TOOL_DIRECTORIES

from desktop.clients import ROOT
from desktop.installation import DesktopNetwork, Installation, docker, prepare_display
from desktop.orders import Orders


def build_baseline(source: Path, targets: list[str]) -> None:
    if subprocess.run(["git", "cat-file", "-e", BASELINE_REVISION]).returncode:
        subprocess.run(["git", "fetch", "--depth=1", "origin", BASELINE_REVISION], check=True)

    export = """
        git archive "$1" backend frontend desktop scripts \
            assets/logo-square.png "${@:3}" | tar -xf - -C "$2"
    """
    arches = [TOOL_DIRECTORIES[target] for target in targets]
    dirs = [f"assets/{kind}/{arch}" for arch in arches for kind in ("desktop", "tools")]
    subprocess.run(
        ["bash", "-o", "pipefail", "-c", export, "--", BASELINE_REVISION, source, *dirs], check=True
    )

    for file in ("build.js", "version.cjs"):
        shutil.copyfile(ROOT / "desktop" / file, source / "desktop" / file)

    environment = {**os.environ, "VITE_APP_VERSION": BASELINE_VERSION}
    for command in build.get_build_commands(targets, source, revision=BASELINE_REVISION).values():
        subprocess.run(command, cwd=source, env=environment, check=True)


def build_pairs(output: Path, methods: dict[str, tuple[str, ...]], app: Path | None = None) -> None:
    revision = get_revision()
    if revision == BASELINE_REVISION:
        raise ValueError("the candidate must differ from the pinned baseline")

    with TemporaryDirectory(dir=output) as work:
        build_baseline(Path(work), list(methods))
        for name, formats in methods.items():
            baseline = Path(work) / "desktop" / name
            candidate = app or output / name
            for method in formats:
                directory = output / f"{method}-{ARCHES[TOOL_DIRECTORIES[name]]}"
                directory.mkdir()
                for path, rev in ((baseline, BASELINE_REVISION), (candidate, revision)):
                    package(path, destination=directory, target=name, method=method, revision=rev)


def main(work: Path, pair: Path) -> None:
    baseline, candidate = sorted(pair.iterdir())
    prepare_display(work)
    network = DesktopNetwork(work)
    orders = Orders(network)
    first = Installation(network, {BASELINE_VERSION: baseline, CANDIDATE_VERSION: candidate})
    first.launch("register", password=orders.password, access=orders.access, secret=orders.secret)

    docker("cp", first.container + ":/tmp/key", str(work))
    catalog = json.loads(first.admin("cat /tmp/catalog"))
    backup = catalog["backupId"].encode()
    if not any(backup in entry for entry in orders.get_objects()):
        raise ValueError("scheduled backup missing in MinIO")

    with first.running_desktop():
        first.install(CANDIDATE_VERSION)
    first.launch("upgrade", password=orders.password, catalog=catalog)
    orders.compare("upgraded")

    docker("cp", first.container + ":/tmp/archive", str(work))
    remote = orders.get_objects()

    print("Removing Desktop while running and checking retained files")
    first.admin(r"""
        cd /home/tester/.local/share/databasus
        test -s desktop.json
        test -s databasus-data/secret.key
        local=$(find databasus-data/backups -name '*.dbbackup' -exec cmp -s '{}' /tmp/archive \; -print)
        test -n "$local"
        echo untouched > "$(dirname "$local")/neighbor"
        mkdir -p /tmp/retained-data
        cp -a desktop.json databasus-data/secret.key databasus-data/backups /tmp/retained-data/
    """)
    with first.running_desktop():
        first.admin(f"""
            {first.remove} databasus-desktop
            test ! -e /opt/databasus/databasus-desktop
            test ! -e /usr/share/applications/databasus.desktop
        """)
    first.admin(r"""
        cd /home/tester/.local/share/databasus
        cmp -s /tmp/retained-data/desktop.json desktop.json
        cmp -s /tmp/retained-data/secret.key databasus-data/secret.key
        diff -qr /tmp/retained-data/backups databasus-data/backups
        cp -a . /tmp/retained
    """)
    if not remote or not remote.issubset(orders.get_objects()):
        raise ValueError("remote objects changed on removal")

    first.install(CANDIDATE_VERSION)
    first.admin("diff -qr /tmp/retained /home/tester/.local/share/databasus")
    first.launch("reinstall", catalog=catalog)
    if not remote.issubset(orders.get_objects()):
        raise ValueError("remote objects changed on reinstall")

    docker("rm", "-f", first.container)

    second = Installation(network, {CANDIDATE_VERSION: candidate})
    second.copy(work / "key", "/tmp/key")
    second.copy(work / "archive", "/tmp/archive")
    second.admin("chown tester /tmp/key /tmp/archive")
    second.launch("recover", password=orders.password, catalog=catalog)
    orders.compare("recovered")


if __name__ == "__main__":
    if sys.argv[1] != "package":
        main(Path(sys.argv[1]), Path(sys.argv[2]))
    elif len(sys.argv) == 3:
        build_pairs(Path(sys.argv[2]), LINUX_METHODS)
    else:
        output, app, target, *formats = sys.argv[2:]
        build_pairs(Path(output), {target: tuple(formats)}, Path(app))
