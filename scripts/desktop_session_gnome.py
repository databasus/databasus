"""Run the Ubuntu 24.04 GNOME KVM graphical-session check under the shared test runner."""

import fcntl
import hashlib
import os
import shutil
import subprocess
import sys
import threading
from pathlib import Path

from desktop_build import get_revision
from desktop_package import package
from release.artifact_download import download_verified_artifact
from test_plan import DISTRIBUTIONS

from desktop.clients import ROOT
from desktop.release_baseline import (
    PackageVersions,
    get_asset_name,
    get_candidate_version,
    load_or_discover_baseline,
    read_versions,
    write_versions,
)

CLOUD_IMAGE_URL = (
    "https://cloud-images.ubuntu.com/releases/noble/release-20261213/"
    "ubuntu-24.04-server-cloudimg-amd64.img"
)
CLOUD_IMAGE_SHA256 = "ce8aacfc51dca2628edf87901336f21d0443bb9961d8523e727f33d76c2c77e2"
GUEST_CHECK_SCRIPT = ROOT / "scripts/desktop/gnome_session_check.py"
GNOME_PACKAGES = (
    "gnome-shell gnome-session gdm3 gnome-shell-extension-appindicator "
    "xorg xserver-xorg-video-dummy dbus-x11 wmctrl python3-dbus "
    "libglib2.0-bin libgl1-mesa-dri libglx-mesa0 fonts-dejavu-core libgtk-3-0 libnss3 "
    "libasound2t64 libgbm1 libx11-xcb1 libcups2 libxkbcommon0 libnotify4 libgssapi-krb5-2"
)
PROVISION_USER_DATA = f"""#cloud-config
users:
  - {{name: tester, shell: /bin/bash, lock_passwd: true, sudo: null}}
power_state: {{mode: poweroff, condition: true}}
runcmd:
  - |
    set -eux
    export DEBIAN_FRONTEND=noninteractive
    printf 'Acquire::Retries "5";\\n' > /etc/apt/apt.conf.d/80-databasus-retries
    mkdir -p /etc/X11/xorg.conf.d /etc/dconf/profile /etc/dconf/db/local.d
    printf 'Section "Device"\\n  Identifier "DummyDevice"\\n  Driver "dummy"\\n  VideoRam 65536\\nEndSection\\nSection "Screen"\\n  Identifier "DummyScreen"\\n  Device "DummyDevice"\\n  DefaultDepth 24\\n  SubSection "Display"\\n    Depth 24\\n    Modes "1280x800"\\n  EndSubSection\\nEndSection\\n' > /etc/X11/xorg.conf.d/10-dummy.conf
    printf 'user-db:user\\nsystem-db:local\\n' > /etc/dconf/profile/user
    printf "[org/gnome/desktop/session]\\nidle-delay=uint32 0\\n[org/gnome/desktop/screensaver]\\nlock-enabled=false\\n[org/gnome/shell]\\nenabled-extensions=['ubuntu-appindicators@ubuntu.com']\\nwelcome-dialog-last-shown-version='99.0'\\n" > /etc/dconf/db/local.d/00-databasus-session
    apt-get update -qq && apt-get install -y --no-install-recommends {GNOME_PACKAGES}
    printf '[daemon]\\nWaylandEnable=false\\nAutomaticLoginEnable=true\\nAutomaticLogin=tester\\n' > /etc/gdm3/custom.conf
    install -d -m 0700 -o tester -g tester /home/tester/.config /home/tester/.config/environment.d
    printf 'IS_DISABLE_ANONYMOUS_TELEMETRY=true\\n' > /home/tester/.config/environment.d/databasus.conf
    chown tester:tester /home/tester/.config/environment.d/databasus.conf
    dconf update && systemctl set-default graphical.target
    apt-get clean && cloud-init clean --logs && echo "Prepared gnome-base" && sync
"""
SESSION_USER_DATA = """#cloud-config
power_state: {mode: poweroff, condition: true}
runcmd:
  - |
    set -u
    mkdir -p /mnt/cidata && mount -o ro /dev/disk/by-label/cidata /mnt/cidata
    python3 -u /mnt/cidata/gnome_session_check.py /mnt/cidata/databasus-desktop.deb
    echo "gnome-session-exit=$?" && sync
"""


def ensure_cloud_image(cache_dir: Path) -> Path:
    image = cache_dir / f"ubuntu-24.04-cloudimg-{CLOUD_IMAGE_SHA256[:12]}.img"
    if (
        image.exists()
        and hashlib.file_digest(image.open("rb"), "sha256").hexdigest() == CLOUD_IMAGE_SHA256
    ):
        return image
    tmp = cache_dir / f"{image.name}.{os.getpid()}.tmp"
    download_verified_artifact(CLOUD_IMAGE_URL, tmp, CLOUD_IMAGE_SHA256)
    tmp.replace(image)
    return image


def run_vm(cache: Path, work: Path, spec: tuple[str, str, str, int, str], *, is_ro: bool) -> None:
    if not Path("/dev/kvm").exists():
        raise ValueError("missing /dev/kvm for Ubuntu GNOME KVM session check")
    backing, disk, cidata, timeout, marker = spec
    name = f"databasus-gnome-{cidata}-{os.getpid()}"
    script = (
        "export DEBIAN_FRONTEND=noninteractive\n"
        "apt-get update -qq && apt-get install -y -qq --no-install-recommends "
        "qemu-system-x86 qemu-utils genisoimage\n"
        f"cd /cache && rm -f {disk} && qemu-img create -f qcow2 -F qcow2 -b {backing} {disk} 16G\n"
        f"genisoimage -quiet -V cidata -r -J -o /work/{cidata}.iso /work/{cidata}\n"
        f"timeout -k 15 {timeout - 60} qemu-system-x86_64 -accel kvm -cpu host -smp 4 -m 4G -display none "
        "-vga std -serial stdio -monitor none -netdev user,id=net0 -device virtio-net-pci,netdev=net0 "
        f"-drive file={disk},if=virtio,format=qcow2 "
        f"-drive file=/work/{cidata}.iso,if=virtio,media=cdrom,readonly=on -no-reboot\n"
    )
    run_id, root_id = os.environ["DATABASUS_TEST_RUN_ID"], os.environ["DATABASUS_TEST_ROOT_RUN_ID"]
    mount = f"{cache}:/cache" + (":ro" if is_ro else "")
    cmd = [
        *"docker run --rm --init --platform=linux/amd64 --device=/dev/kvm".split(),
        f"--name={name}",
        f"--label=databasus.test-run={run_id}",
        f"--label=databasus.test-root-run={root_id}",
        f"--volume={mount}",
        f"--volume={work}:/work",
        DISTRIBUTIONS["desktop-e2e-ubuntu-24-04"].image,
        *"bash -euo pipefail -c".split(),
        script,
    ]
    proc = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    assert proc.stdout is not None
    timed_out = threading.Event()

    def stop_container() -> None:
        subprocess.run(["docker", "rm", "-f", name], capture_output=True)

    timer = threading.Timer(timeout, lambda: (timed_out.set(), stop_container()))
    timer.start()
    has_marker, has_panic = False, False
    try:
        for line in proc.stdout:
            print(line, end="", flush=True)
            has_marker = has_marker or marker in line
            has_panic = has_panic or "Kernel panic" in line
        exit_code = proc.wait(timeout=30)
    except BaseException:
        stop_container()
        proc.kill()
        proc.wait()
        raise
    finally:
        timer.cancel()
    if timed_out.is_set():
        raise ValueError(f"QEMU session timed out after {timeout}s")
    if has_panic or exit_code != 0 or not has_marker:
        raise ValueError(f"QEMU failed: panic={has_panic} exit={exit_code} marker={has_marker}")


def write_cidata(directory: Path, instance_id: str, user_data: str) -> None:
    directory.mkdir(parents=True, exist_ok=True)
    (directory / "user-data").write_text(user_data, encoding="utf-8")
    meta = f"instance-id: {instance_id}\nlocal-hostname: databasus-gnome\n"
    (directory / "meta-data").write_text(meta, encoding="utf-8")


def ensure_gnome_base(cache_dir: Path, work: Path) -> Path:
    spec_hash = hashlib.sha256(f"{CLOUD_IMAGE_SHA256}\n{PROVISION_USER_DATA}".encode()).hexdigest()[
        :16
    ]
    prepared = cache_dir / f"ubuntu-24.04-gnome-{spec_hash}.qcow2"
    if prepared.exists():
        return prepared
    with (cache_dir / "prepare.lock").open("a+", encoding="utf-8") as lock_file:
        fcntl.flock(lock_file.fileno(), fcntl.LOCK_EX)
        if prepared.exists():
            return prepared
        cloud = ensure_cloud_image(cache_dir)
        write_cidata(work / "provision", f"gnome-base-{spec_hash}", PROVISION_USER_DATA)
        tmp = cache_dir / f"{prepared.name}.{os.getpid()}.tmp"
        try:
            run_vm(
                cache_dir,
                work,
                (cloud.name, tmp.name, "provision", 900, "Prepared gnome-base"),
                is_ro=False,
            )
            tmp.replace(prepared)
        except Exception:
            tmp.unlink(missing_ok=True)
            raise
    return prepared


def find_candidate_deb(packages: Path) -> Path:
    versions = read_versions(packages)
    candidate = packages / get_asset_name("linux-x64", "deb", versions.candidate_version)
    if not candidate.is_file():
        raise ValueError(f"missing candidate Debian package: {candidate}")
    return candidate


def run_session_check(work: Path, packages: Path) -> None:
    candidate = find_candidate_deb(packages)
    cache_dir = Path(
        os.getenv("DATABASUS_VM_CACHE") or Path.home() / ".cache/databasus-desktop-session"
    )
    cache_dir.mkdir(parents=True, exist_ok=True)
    base = ensure_gnome_base(cache_dir, work)
    cidata = work / "session"
    write_cidata(cidata, f"gnome-session-{os.getpid()}", SESSION_USER_DATA)
    shutil.copyfile(candidate, cidata / "databasus-desktop.deb")
    shutil.copyfile(GUEST_CHECK_SCRIPT, cidata / "gnome_session_check.py")
    spec = (f"/cache/{base.name}", "/work/run.qcow2", "session", 600, "Verified gnome-session")
    run_vm(cache_dir, work, spec, is_ro=True)
    print("Verified gnome-session", flush=True)


def main(args: list[str]) -> int:
    if len(args) == 3 and args[0] == "package":
        output = Path(args[1])
        dest = output / "deb-amd64"
        dest.mkdir(parents=True, exist_ok=True)
        revision = get_revision()
        baseline = load_or_discover_baseline(output)
        pkg = package(
            Path(args[2]),
            destination=dest,
            target="linux-x64",
            method="deb",
            revision=revision,
        )
        write_versions(
            dest,
            PackageVersions(
                baseline_version=baseline.version,
                baseline_revision=baseline.revision,
                candidate_version=get_candidate_version(baseline.version),
                candidate_revision=revision,
            ),
        )
        print(pkg)
        return 0
    if len(args) == 2:
        run_session_check(Path(args[0]), Path(args[1]))
        return 0
    print(
        "Usage: desktop_session_gnome.py <work> <packages> | package <output> <app>",
        file=sys.stderr,
    )
    return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
