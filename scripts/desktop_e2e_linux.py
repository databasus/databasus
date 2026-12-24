"""Run the installed Linux journey under the shared test runner."""

import json
import shutil
import sys
from pathlib import Path

from ci.ci_selection import native_platform
from desktop_build import get_revision
from desktop_package import LINUX_METHODS, package
from desktop_tools import ARCHES, TOOL_DIRECTORIES
from test_plan import DISTRIBUTIONS

from desktop.installation import DesktopNetwork, Installation, docker, prepare_display
from desktop.orders import Orders
from desktop.release_baseline import (
    PackageVersions,
    download_release_asset,
    get_asset_name,
    get_candidate_version,
    load_or_discover_baseline,
    read_versions,
    write_versions,
)


def build_pairs(output: Path, methods: dict[str, tuple[str, ...]], app: Path | None = None) -> None:
    revision = get_revision()
    baseline = load_or_discover_baseline(output)
    if revision == baseline.revision:
        raise ValueError("the candidate must differ from the baseline release")

    versions = PackageVersions(
        baseline_version=baseline.version,
        baseline_revision=baseline.revision,
        candidate_version=get_candidate_version(baseline.version),
        candidate_revision=revision,
    )

    for name, formats in methods.items():
        candidate = app or output / name
        for method in formats:
            directory = output / f"{method}-{ARCHES[TOOL_DIRECTORIES[name]]}"
            if directory.exists():
                shutil.rmtree(directory)
            directory.mkdir(parents=True)
            download_release_asset(baseline, name, method, directory)
            package(candidate, destination=directory, target=name, method=method, revision=revision)
            write_versions(directory, versions)


def main(work: Path, pair: Path) -> None:
    versions = read_versions(pair)
    arch = native_platform().split("/")[1]
    target = "linux-x64" if arch == "amd64" else "linux-arm64"
    method = DISTRIBUTIONS[work.name].method
    baseline = pair / get_asset_name(target, method, versions.baseline_version)
    candidate = pair / get_asset_name(target, method, versions.candidate_version)
    if not baseline.is_file():
        raise ValueError(f"missing baseline package: {baseline}")
    if not candidate.is_file():
        raise ValueError(f"missing candidate package: {candidate}")

    prepare_display(work)
    network = DesktopNetwork(work)
    orders = Orders(network)
    first = Installation(
        network,
        versions,
        {versions.baseline_version: baseline, versions.candidate_version: candidate},
        initial_version=versions.baseline_version,
    )
    first.launch("register", password=orders.password, access=orders.access, secret=orders.secret)

    docker("cp", first.container + ":/tmp/key", str(work))
    catalog = json.loads(first.admin("cat /tmp/catalog"))
    backup = catalog["backupId"].encode()
    if not any(backup in entry for entry in orders.get_objects()):
        raise ValueError("scheduled backup missing in MinIO")

    with first.running_desktop():
        first.install(versions.candidate_version)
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

    first.install(versions.candidate_version)
    first.admin("diff -qr /tmp/retained /home/tester/.local/share/databasus")
    first.launch("reinstall", catalog=catalog)
    if not remote.issubset(orders.get_objects()):
        raise ValueError("remote objects changed on reinstall")

    docker("rm", "-f", first.container)

    second = Installation(
        network,
        versions,
        {versions.candidate_version: candidate},
        initial_version=versions.candidate_version,
    )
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
