"""Disposable Debian Desktop installations on a run-private Docker network."""

import json
import os
import signal
import subprocess
from pathlib import Path

from release.artifact_download import download_verified_artifact

from desktop.clients import ROOT


def docker(*args: str, stdin: bytes | None = None) -> bytes:
    return subprocess.check_output(["docker", *args], input=stdin, timeout=360)


def get_image(name: str) -> str:
    pins = json.loads((ROOT / "backend/internal/lib/testimages/images.json").read_text())["images"]
    return next(str(pin["reference"]) for key, pin in pins.items() if key.split("@")[0] == name)


def prepare_display(work: Path) -> None:
    profile = work / "sandbox.json"
    download_verified_artifact(
        "https://raw.githubusercontent.com/moby/profiles/seccomp/v0.3.0/seccomp/default.json",
        profile,
        "6416b47770785a41ac59073cdc77d9fe98517df2799dc83ef207e622de3053f6",
    )

    policy = json.loads(profile.read_bytes())
    user, pid, network = 0x10000000, 0x20000000, 0x40000000
    for call, flags in (
        ("unshare", user),
        ("clone", user | signal.SIGCHLD),
        ("clone", user | pid | network | signal.SIGCHLD),
        ("clone", pid | signal.SIGCHLD),
    ):
        policy["syscalls"].append(
            {
                "names": [call],
                "action": "SCMP_ACT_ALLOW",
                "args": [{"index": 0, "op": "SCMP_CMP_EQ", "value": flags}],
            }
        )

    profile.write_text(json.dumps(policy))

    cookie = work / "cookie"
    cookie.touch()
    entry = subprocess.check_output(["xauth", "nlist", os.environ["DISPLAY"]])
    subprocess.run(["xauth", "-f", cookie, "nmerge", "-"], input=b"ffff" + entry[4:], check=True)
    cookie.chmod(0o444)


class DesktopNetwork:
    def __init__(self, work: Path) -> None:
        run = os.environ["DATABASUS_TEST_RUN_ID"]
        self.name = "desktop-" + run
        self.label = "databasus.test-run=" + run
        self.work = work
        docker("network", "create", "--label", self.label, self.name)

    def run(self, *args: str, stdin: bytes | None = None) -> str:
        options = ["run", "-d", f"--label={self.label}", f"--network={self.name}"]
        return docker(*options, *args, stdin=stdin).decode().strip()


class Debian:
    def __init__(self, network: DesktopNetwork, package: Path, version: str) -> None:
        work = network.work
        socket = "/tmp/.X11-unix/X" + os.environ["DISPLAY"].lstrip(":")
        self.container = network.run(
            "--init",
            "--security-opt=no-new-privileges",
            f"--security-opt=seccomp={work}/sandbox.json",
            "--shm-size=512m",
            "--env=DISPLAY",
            "--env=XAUTHORITY=/run/xauth",
            "--env=LANG=C.UTF-8",
            "--env=DEBIAN_FRONTEND=noninteractive",
            "--env=IS_DISABLE_ANONYMOUS_TELEMETRY=true",
            f"--volume={work}/cookie:/run/xauth:ro",
            f"--volume={socket}:{socket}:ro",
            get_image("debian:bookworm-slim"),
            "sleep",
            "infinity",
        )
        self.admin("apt-get update -qq && useradd -m tester")

        self.install(package, version)

        self.admin("apt-get install -y --no-install-recommends dbus-daemon && mkdir /driver")
        self.copy(
            Path(subprocess.check_output(["node", "-p", "process.execPath"], text=True).strip()),
            "/driver/node",
        )
        modules = ROOT / "frontend/node_modules/.pnpm"
        self.copy(
            next(modules.glob("playwright-core@*/node_modules/playwright-core")),
            "/driver/playwright-core",
        )
        for script in ("installed.mjs", "workspace.mjs"):
            self.copy(ROOT / "desktop/tests" / script, "/driver/" + script)

    def admin(self, command: str) -> bytes:
        return docker("exec", self.container, "bash", "-ec", command)

    def copy(self, source: Path, target: str) -> None:
        docker("cp", str(source), f"{self.container}:{target}")

    def install(self, package: Path, version: str) -> None:
        print("Installing", version)
        self.copy(package, "/tmp/app.deb")
        self.admin(f"""
            apt-get install -y --no-install-recommends /tmp/app.deb
            test "$(dpkg-query -W -f='${{Version}} ${{Architecture}}' databasus-desktop)" = '{version} amd64'
            menu=/usr/share/applications/databasus.desktop
            app=/opt/databasus
            grep -Fx "Exec=$app/databasus-desktop" "$menu"
            grep -Fx "Icon=$app/resources/icon.png" "$menu"
            test -s "$app/resources/icon.png"
            if command -v psql pg_dump pg_restore mysql mariadb mongodump; then exit 1; fi
        """)

    def launch(self, stage: str, **inputs: object) -> None:
        print("Opening", stage)
        args = ["exec", "-i", "-u", "tester", "-w", "/home/tester", self.container]
        driver = ["dbus-run-session", "--", "/driver/node", "/driver/installed.mjs", stage]
        output = docker(*args, *driver, stdin=json.dumps(inputs).encode())
        if ("Completed " + stage).encode() not in output.splitlines():
            raise ValueError(f"{stage} did not finish")
        print("Completed", stage)
