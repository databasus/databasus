"""Verify Ubuntu 24.04 GNOME AppArmor, autostart and live tray inside the guest VM."""

import importlib
import os
import pwd
import subprocess
import sys
import time
from collections.abc import Callable
from pathlib import Path

USER = "tester"
APP_BINARY = "/opt/databasus/databasus-desktop"
DESKTOP_ENTRY = "/usr/share/applications/databasus.desktop"
AUTOSTART_ENTRY = Path(f"/home/{USER}/.config/autostart/databasus.desktop")


def wait_until[T](desc: str, pred: Callable[[], T | None], timeout: float = 90.0) -> T:
    deadline, err = time.monotonic() + timeout, ""
    while time.monotonic() < deadline:
        try:
            if (value := pred()) is not None:
                return value
        except Exception as exc:
            err = str(exc)
        time.sleep(0.5)
    raise RuntimeError(f"timed out waiting for {desc}" + (f" ({err})" if err else ""))


def check_apparmor(*, is_post_install: bool) -> None:
    sysctl = Path("/proc/sys/kernel/apparmor_restrict_unprivileged_userns").read_text().strip()
    if sysctl != "1":
        raise RuntimeError(f"expected apparmor_restrict_unprivileged_userns == 1, got {sysctl!r}")
    if is_post_install:
        profiles = Path("/sys/kernel/security/apparmor/profiles").read_text().splitlines()
        if not Path("/etc/apparmor.d/databasus-desktop").exists() or not any(
            line.startswith("databasus-desktop ") for line in profiles
        ):
            raise RuntimeError("databasus-desktop AppArmor profile is not loaded")


def databasus_pids(uid: int) -> dict[str, list[int]]:
    grouped: dict[str, list[int]] = {"electron": [], "renderer": [], "backend": [], "postgres": []}
    out = subprocess.run(
        ["ps", "-u", str(uid), "-o", "pid="], capture_output=True, text=True
    ).stdout
    for token in out.split():
        pid = int(token)
        try:
            exe = os.readlink(f"/proc/{pid}/exe")
            cmd = (
                Path(f"/proc/{pid}/cmdline")
                .read_bytes()
                .replace(b"\x00", b" ")
                .decode("utf-8", "replace")
            )
        except OSError:
            continue
        if exe == APP_BINARY:
            grouped["electron"].append(pid)
            if "--type=renderer" in cmd.split():
                grouped["renderer"].append(pid)
        elif Path(exe).name in ("databasus", "postgres"):
            grouped["backend" if Path(exe).name == "databasus" else "postgres"].append(pid)
    return grouped


def user_cmd(env: dict[str, str], cmd: list[str]) -> list[str]:
    keys = ("DISPLAY", "XAUTHORITY", "DBUS_SESSION_BUS_ADDRESS", "XDG_RUNTIME_DIR")
    pairs = [f"{k}={env[k]}" for k in keys if k in env]
    pairs += [f"HOME=/home/{USER}", "IS_DISABLE_ANONYMOUS_TELEMETRY=true"]
    return ["runuser", "-u", USER, "--", "env", "-u", "DATABASUS_DESKTOP_TEST", *pairs, *cmd]


def tray_cmd(env: dict[str, str], *args: str) -> str:
    cmd = [sys.executable, str(Path(__file__).resolve()), "--tray", *args]
    res = subprocess.run(user_cmd(env, cmd), capture_output=True, text=True)
    if res.returncode != 0:
        raise RuntimeError(res.stderr.strip() or res.stdout.strip() or "tray helper failed")
    return res.stdout.strip()


def wait_watcher(uid: int, prev_pid: int | None = None) -> tuple[int, dict[str, str]]:
    def ready() -> tuple[int, dict[str, str]] | None:
        pgrep = ["pgrep", "-u", str(uid), "-x", "gnome-shell"]
        for token in subprocess.run(pgrep, capture_output=True, text=True).stdout.split():
            pid = int(token)
            if pid == prev_pid:
                continue
            try:
                raw = Path(f"/proc/{pid}/environ").read_bytes().split(b"\x00")
            except OSError:
                continue
            env = dict(x.decode("utf-8", "replace").split("=", 1) for x in raw if b"=" in x)
            if env.get("DISPLAY") and env.get("DBUS_SESSION_BUS_ADDRESS"):
                if tray_cmd(env, "watcher") == str(pid):
                    return pid, env
        return None

    return wait_until("gnome-shell StatusNotifierWatcher", ready, 120.0)


def list_windows(env: dict[str, str]) -> dict[str, str]:
    listing = subprocess.run(
        user_cmd(env, ["wmctrl", "-lx"]), capture_output=True, text=True, check=True
    )
    return {
        fields[0]: fields[2].partition(".")[2]
        for line in listing.stdout.splitlines()
        if len(fields := line.split(None, 4)) == 5 and "databasus" in fields[4].lower()
    }


def check_window_class(windows: dict[str, str]) -> str:
    ((window_id, window_class),) = windows.items()
    launcher = Path(DESKTOP_ENTRY).read_text().splitlines()
    if not window_class or f"StartupWMClass={window_class}" not in launcher:
        raise RuntimeError(f"launcher does not declare StartupWMClass={window_class}")
    return window_id


def check_sandbox(uid: int) -> None:
    def sandboxed() -> int | None:
        for pid in databasus_pids(uid)["renderer"]:
            text = Path(f"/proc/{pid}/status").read_text()
            if "\nSeccomp:\t2\n" in text and any(
                ln.startswith("NSpid:") and len(ln.split()) > 2 for ln in text.splitlines()
            ):
                return pid
        return None

    wait_until("sandboxed Chromium renderer", sandboxed, 60.0)


def wait_tray(env: dict[str, str], uid: int, click: str = "") -> str:
    def ready() -> str | None:
        pids = ",".join(str(p) for p in databasus_pids(uid)["electron"])
        return tray_cmd(env, "tray", pids, *([click] if click else [])) if pids else None

    return wait_until(f"GNOME tray ({click or 'ready'})", ready).split()[0]


def wait_exit(uid: int) -> None:
    wait_until("Databasus exit", lambda: None if any(databasus_pids(uid).values()) else True, 60.0)


def collect_labels(node: object, labels: dict[str, int]) -> None:
    if not isinstance(node, (tuple, list)) or len(node) < 3:
        return
    if isinstance(node[1], dict) and node[1].get("label") is not None:
        labels[str(node[1]["label"]).replace("_", "")] = int(node[0])
    if isinstance(node[2], (tuple, list)):
        for child in node[2]:
            collect_labels(child, labels)


def run_tray_helper(args: list[str]) -> int:
    dbus = importlib.import_module("dbus")
    bus = dbus.SessionBus()
    iface = dbus.Interface(
        bus.get_object("org.freedesktop.DBus", "/org/freedesktop/DBus"), "org.freedesktop.DBus"
    )
    watcher = "org.kde.StatusNotifierWatcher"
    if args[0] == "watcher":
        print(int(iface.GetConnectionUnixProcessID(str(iface.GetNameOwner(watcher)))))
        return 0
    props = dbus.Interface(
        bus.get_object(watcher, "/StatusNotifierWatcher"), "org.freedesktop.DBus.Properties"
    )
    registered = [str(entry) for entry in props.Get(watcher, "RegisteredStatusNotifierItems")]
    if args[0] == "absent":
        svc = args[1]
        return 1 if any(e == svc or e.startswith((f"{svc}@", f"{svc}/")) for e in registered) else 0
    target_pids, click = {int(p) for p in args[1].split(",") if p}, args[2] if len(args) > 2 else ""
    for text in registered:
        svc, path = (
            text.split("@", 1)
            if "@" in text
            else (text.split("/", 1)[0], "/" + text.split("/", 1)[1])
            if "/" in text
            else (text, "/StatusNotifierItem")
        )
        try:
            if int(iface.GetConnectionUnixProcessID(svc)) not in target_pids:
                continue
            item = dbus.Interface(bus.get_object(svc, path), "org.freedesktop.DBus.Properties")
            mpath = str(item.Get("org.kde.StatusNotifierItem", "Menu"))
            menu = dbus.Interface(bus.get_object(svc, mpath), "com.canonical.dbusmenu")
            labels: dict[str, int] = {}
            collect_labels(menu.GetLayout(0, -1, ["label", "enabled", "visible"])[1], labels)
            if "Open Databasus" not in labels or "Quit" not in labels:
                continue
            if click:
                menu.Event(
                    dbus.Int32(labels[click]),
                    "clicked",
                    dbus.String(""),
                    dbus.UInt32(0),
                    ignore_reply=True,
                )
            print(f"{svc} {mpath}")
            return 0
        except Exception:
            continue
    return 1


def verify_session(deb_path: Path) -> None:
    uid = pwd.getpwnam(USER).pw_uid
    try:
        check_apparmor(is_post_install=False)
        apt_env = {**os.environ, "DEBIAN_FRONTEND": "noninteractive"}
        subprocess.run(
            ["apt-get", "install", "-y", "--no-install-recommends", str(deb_path)],
            env=apt_env,
            check=True,
        )
        check_apparmor(is_post_install=True)
        shell_pid, env = wait_watcher(uid)

        dn = subprocess.DEVNULL
        subprocess.run(
            user_cmd(env, ["gio", "launch", DESKTOP_ENTRY]),
            stdin=dn,
            stdout=dn,
            stderr=dn,
            check=True,
        )
        windows = wait_until("window after menu launch", lambda: list_windows(env) or None)
        check_window_class(windows)
        check_sandbox(uid)
        wait_until(
            "autostart",
            lambda: (
                AUTOSTART_ENTRY.exists() and "--autostart" in AUTOSTART_ENTRY.read_text() or None
            ),
            60.0,
        )
        wait_tray(env, uid, "Quit")
        wait_exit(uid)

        subprocess.run(["loginctl", "terminate-user", USER], check=False)
        subprocess.run(["systemctl", "stop", f"user@{uid}.service"], check=False)
        subprocess.run(["systemctl", "restart", "gdm3"], check=True)
        _, env = wait_watcher(uid, prev_pid=shell_pid)

        wait_tray(env, uid)
        backends = wait_until("backend", lambda: databasus_pids(uid)["backend"] or None, 60.0)
        if len(backends) != 1 or list_windows(env):
            raise RuntimeError(f"unexpected autostart: backends={backends}")
        backend_pid = backends[0]

        wait_tray(env, uid, "Open Databasus")
        windows = wait_until("window after Open", lambda: list_windows(env) or None, 60.0)
        window_id = check_window_class(windows)
        if databasus_pids(uid)["backend"] != [backend_pid]:
            raise RuntimeError("Open Databasus changed backend PID")

        subprocess.run(user_cmd(env, ["wmctrl", "-ic", window_id]), check=True)
        wait_until("window hide", lambda: None if list_windows(env) else True, 30.0)
        if databasus_pids(uid)["backend"] != [backend_pid]:
            raise RuntimeError("backend stopped after window close")
        wait_tray(env, uid)

        tray_svc = wait_tray(env, uid, "Quit")
        wait_exit(uid)
        wait_until("tray removal", lambda: tray_cmd(env, "absent", tray_svc), 30.0)
        print("Verified gnome-session", flush=True)
    except Exception:
        print(f"[gnome-session] user processes: {databasus_pids(uid)}", flush=True)
        print(
            subprocess.run(
                ["journalctl", "-b", "-n", "60", "--no-pager"], capture_output=True, text=True
            ).stdout,
            flush=True,
        )
        raise


def main(args: list[str]) -> int:
    if args and args[0] == "--tray":
        return run_tray_helper(args[1:])
    if len(args) == 1:
        verify_session(Path(args[0]))
        return 0
    print("Usage: gnome_session_check.py <deb_path>", file=sys.stderr)
    return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
