"""Disposable Linux Desktop installations on a run-private Docker network."""

import json
import os
import signal
import subprocess
import time
from collections.abc import Generator
from contextlib import contextmanager
from pathlib import Path

from ci.ci_selection import native_platform
from release.artifact_download import download_verified_artifact
from test_plan import DISTRIBUTIONS

from desktop.clients import ROOT
from desktop.release_baseline import PackageVersions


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
        from e2e.browser.network_subnet import start_with_free_subnet

        run = os.environ["DATABASUS_TEST_RUN_ID"]
        self.name = "desktop-" + run
        self.labels = [
            "--label=databasus.test-run=" + run,
            "--label=databasus.test-root-run=" + os.environ["DATABASUS_TEST_ROOT_RUN_ID"],
        ]
        self.work = work

        def create(subnet: str) -> tuple[int, list[str]]:
            command = ["docker", "network", "create", *self.labels, "--subnet", subnet, self.name]
            created = subprocess.run(command, capture_output=True, text=True, timeout=60)
            print(created.stderr, end="")
            return created.returncode, created.stderr.splitlines()

        if start_with_free_subnet(create):
            raise ValueError(f"cannot create {self.name}")

    def run(self, *args: str, stdin: bytes | None = None) -> str:
        options = ["run", "-d", *self.labels, f"--network={self.name}"]
        return docker(*options, *args, stdin=stdin).decode().strip()


class Installation:
    def __init__(
        self,
        network: DesktopNetwork,
        versions: PackageVersions,
        packages: dict[str, Path],
        *,
        initial_version: str,
    ) -> None:
        work = network.work
        self.versions = versions
        self.distribution = DISTRIBUTIONS[work.name]
        method = self.distribution.method
        self.suffix = "pkg.tar.zst" if method == "pacman" else method
        mounts = [f"--volume={file}:/tmp/{key}.{self.suffix}:ro" for key, file in packages.items()]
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
            *mounts,
            "--platform=" + native_platform(),
            self.distribution.image,
            "sleep",
            "infinity",
        )

        manager = self.distribution.manager
        if manager == "apt":
            self.admin("apt-get update -qq")
            install, self.remove = "apt-get install -y --no-install-recommends", "apt-get remove -y"
            tools = install + " dbus-daemon"
        elif manager == "pacman":
            self.admin("pacman -Syu --noconfirm")
            install, self.remove = "pacman -U --noconfirm", "pacman -R --noconfirm"
            tools = "pacman -S --needed --noconfirm dbus"
        elif manager == "dnf":
            install = "dnf -y --setopt=install_weak_deps=False install"
            self.remove, tools = "dnf -y remove", "dnf -y install dbus-daemon shadow-utils"
        else:
            install = "zypper -n install -r repo-oss --no-recommends --allow-unsigned-rpm"
            self.remove = "zypper -n remove -r repo-oss"
            tools = "zypper -n install -r repo-oss dbus-1-daemon shadow"

        self.install_command = install
        self.install(initial_version)

        self.admin(tools + " diffutils findutils && useradd -m tester && mkdir /driver")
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

    def install(self, version: str) -> None:
        print("Installing", version)
        arch = native_platform().split("/")[1]
        native = "x86_64" if arch == "amd64" else "aarch64"
        method = self.distribution.method
        identity = f"{version} {arch}" if method == "deb" else f"{version}-1 {native}"
        query = {
            "deb": "dpkg-query -W -f='${Version} ${Architecture}' databasus-desktop",
            "pacman": "pacman -Qi databasus-desktop | awk '/^(Version|Architecture) / {print $NF}' | xargs",
            "rpm": "rpm -q --qf '%{VERSION}-%{RELEASE} %{ARCH}' databasus-desktop",
        }[method]

        self.admin(f"""
            {self.install_command} /tmp/{version}.{self.suffix}
            test "$({query})" = '{identity}'
            menu=/usr/share/applications/databasus.desktop
            app=/opt/databasus
            grep -Fx "Exec=$app/databasus-desktop" "$menu"
            grep -Fx "Icon=$app/resources/icon.png" "$menu"
            test -s "$app/resources/icon.png"
            if command -v psql pg_dump pg_restore mysql mariadb mongodump; then exit 1; fi
        """)

        record = json.loads(self.admin("cat /opt/databasus/build.json"))
        revision = (
            self.versions.baseline_revision
            if version == self.versions.baseline_version
            else self.versions.candidate_revision
        )
        target = "linux-x64" if arch == "amd64" else "linux-arm64"
        if record != {"target": target, "revision": revision, "version": version}:
            raise ValueError(f"expected installed Desktop {target} {version} at {revision}")

    def launch(self, stage: str, **inputs: object) -> None:
        print("Opening", stage)
        payload = {
            "baselineVersion": self.versions.baseline_version,
            "candidateVersion": self.versions.candidate_version,
            **inputs,
        }
        args = ["exec", "-i", "-u", "tester", "-w", "/home/tester", self.container]
        driver = ["dbus-run-session", "--", "/driver/node", "/driver/installed.mjs", stage]
        driver.append(self.distribution.method)
        output = docker(*args, *driver, stdin=json.dumps(payload).encode())
        if ("Completed " + stage).encode() not in output.splitlines():
            raise ValueError(f"{stage} did not finish")
        print("Completed", stage)

    def get_installed_processes(self) -> list[str]:
        script = (
            'for p in /proc/[0-9]*; do [ -d "$p" ] || continue;'
            ' exe=$(readlink "$p/exe" 2>/dev/null || true);'
            ' [ -n "$exe" ] || exe=$({ tr "\\0" " " < "$p/cmdline"; } 2>/dev/null || true);'
            ' case "${exe%% *}" in /opt/databasus/*) printf "%s\\n" "${exe%% *}";; esac; done'
        )
        return self.admin(script).decode().splitlines()

    def is_backend_ready(self) -> bool:
        probe = (
            "const { backendPort } = JSON.parse(require('node:fs')"
            ".readFileSync('/home/tester/.local/share/databasus/desktop.json', 'utf8'));"
            "fetch(`http://127.0.0.1:${backendPort}/api/v1/system/version`)"
            ".then((r) => process.exit(r.ok ? 0 : 1)).catch(() => process.exit(1));"
        )
        command = ["docker", "exec", "-u", "tester", self.container, "/driver/node", "-e", probe]
        return subprocess.run(command, capture_output=True, timeout=15).returncode == 0

    @contextmanager
    def running_desktop(self) -> Generator[None]:
        decoy_cmd = (
            "mkdir -p /tmp/decoy && cp /driver/node /tmp/decoy/postgres"
            ' && echo $$ > /tmp/decoy/pid && exec /tmp/decoy/postgres -e "setTimeout(() => {}, 300000)"'
        )
        decoy = subprocess.Popen(["docker", "exec", self.container, "bash", "-ec", decoy_cmd])
        user = ["docker", "exec", "-u", "tester", "-w", "/home/tester", self.container]
        app = ["dbus-run-session", "--", "/opt/databasus/databasus-desktop", "--autostart"]
        desktop = subprocess.Popen([*user, *app])
        try:
            deadline = time.monotonic() + 90
            while time.monotonic() < deadline:
                if desktop.poll() is not None or decoy.poll() is not None:
                    raise ValueError(
                        f"background process exited early ({desktop.returncode}, {decoy.returncode})"
                    )

                running = self.get_installed_processes()
                if (
                    "/opt/databasus/databasus-desktop" in running
                    and "/opt/databasus/resources/databasus" in running
                    and any(exe.endswith("/bin/postgres") for exe in running)
                    and self.is_backend_ready()
                ):
                    break
                time.sleep(0.5)
            else:
                raise ValueError(f"running Desktop did not finish starting ({running!r})")

            yield

            if desktop.wait(timeout=30) != 0 or self.get_installed_processes():
                raise ValueError(f"running Desktop did not stop cleanly ({desktop.returncode})")
            if decoy.poll() is not None:
                raise ValueError("unrelated postgres process outside /opt/databasus was stopped")
        finally:
            self.admin(
                'if [ -f /tmp/decoy/pid ]; then kill -9 "$(cat /tmp/decoy/pid)" 2>/dev/null || true; fi;'
                ' for p in /proc/[0-9]*; do [ -d "$p" ] || continue;'
                ' exe=$(readlink "$p/exe" 2>/dev/null || true);'
                ' [ -n "$exe" ] || exe=$({ tr "\\0" " " < "$p/cmdline"; } 2>/dev/null || true);'
                ' case "${exe%% *}" in /tmp/decoy/postgres|/opt/databasus/*)'
                ' kill -9 "${p#/proc/}" 2>/dev/null || true;; esac; done; rm -rf /tmp/decoy'
            )
            decoy.wait(timeout=10)
            desktop.wait(timeout=10)
