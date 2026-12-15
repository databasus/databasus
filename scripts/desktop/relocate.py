"""Verify an independently transferred Desktop tool bundle with Python 3.9+."""

from __future__ import annotations

import hashlib
import json
import os
import re
import secrets
import socket
import struct
import subprocess
import sys
from pathlib import Path
from tempfile import TemporaryDirectory, TemporaryFile

HERE = Path(__file__).resolve().parent


def check_files(root: Path, files: dict[str, str]) -> None:
    actual = set()
    for path in root.rglob("*"):
        if path.is_symlink():
            raise ValueError(f"unexpected link {path}")
        if path.is_file():
            actual.add(path.relative_to(root).as_posix())
    if missing := files.keys() - actual:
        raise ValueError(f"missing bundle files: {sorted(missing)}")
    if extra := actual - files.keys():
        raise ValueError(f"unexpected bundle files: {sorted(extra)}")
    for name, digest in files.items():
        path = root / name
        checksum = hashlib.sha256()
        with path.open("rb") as stream:
            while chunk := stream.read(1024 * 1024):
                checksum.update(chunk)
        if digest != checksum.hexdigest():
            raise ValueError(f"SHA256 mismatch: {path}")
        if (
            os.name != "nt"
            and ("bin" in Path(name).parts or name.startswith("sqlite-reader-binaries/"))
            and not os.access(path, os.X_OK)
        ):
            raise ValueError(f"not executable: {path}")


def run(command: Path, *args: str, env: dict[str, str], timeout: int = 90) -> str:
    # On Windows postgres inherits pg_ctl's output handle, so a pipe stays open until shutdown.
    with TemporaryFile(mode="w+b", dir=env["HOME"]) as output:
        execution = subprocess.run(
            [str(command), *args],
            cwd=env["HOME"],
            env=env,
            stdin=subprocess.DEVNULL,
            stdout=output,
            stderr=subprocess.STDOUT,
            timeout=timeout,
        )
        output.seek(0)
        message = output.read().decode(errors="replace").strip()
    if execution.returncode:
        raise ValueError(f"{command} exited {execution.returncode}: {message}")
    return message


def check_mongo(program: Path, release: str, env: dict[str, str]) -> None:
    output = run(program, "--version", env=env)
    match = re.search(r"^" + re.escape(program.stem) + r" version:\s*(\S+)", output, re.MULTILINE)
    if not match or match[1] != release:
        raise ValueError(f"{program}: expected {release}, reported {output}")


def get_loaded_dlls(program: Path, env: dict[str, str]) -> set[Path]:
    # The x64 DEBUG_EVENT union starts at byte 16. LOAD_DLL and CREATE_PROCESS
    # supply a file handle there. Short-lived --version probes exit too fast for polling.
    import ctypes
    import time
    from ctypes import wintypes

    if sys.platform != "win32" or ctypes.sizeof(ctypes.c_void_p) != 8:
        raise ValueError("DLL verification requires x64 Windows Python")
    debug_only_this_process = 0x2
    exception_event, create_process_event, exit_process_event, load_dll_event = 1, 3, 5, 6
    breakpoint_exception = 0x80000003
    debug_continue, exception_not_handled = 0x10002, 0x80010001
    kernel = ctypes.WinDLL("kernel32", use_last_error=True)
    event = ctypes.create_string_buffer(176)
    paths: set[Path] = set()
    deadline = time.monotonic() + 60
    with subprocess.Popen(
        [str(program), "--version"],
        env=env,
        cwd=env["HOME"],
        creationflags=debug_only_this_process,
        stdin=subprocess.DEVNULL,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    ) as process:
        try:
            while True:
                if time.monotonic() > deadline or not kernel.WaitForDebugEvent(event, 10000):
                    raise ValueError(f"{program}: timed out waiting for Windows loader")
                code, pid, thread = struct.unpack_from("<III", event)
                status = debug_continue
                if code in (create_process_event, load_dll_event):
                    handle = wintypes.HANDLE.from_buffer_copy(event, 16)
                    if handle.value:
                        try:
                            if code == load_dll_event:
                                path = ctypes.create_unicode_buffer(32768)
                                size = kernel.GetFinalPathNameByHandleW(handle, path, len(path), 0)
                                if not 0 < size < len(path):
                                    raise ValueError(f"{program}: cannot resolve loaded DLL")
                                paths.add(Path(path.value.removeprefix("\\\\?\\")))
                        finally:
                            kernel.CloseHandle(handle)
                elif (
                    code == exception_event
                    and struct.unpack_from("<I", event, 16)[0] != breakpoint_exception
                ):
                    status = exception_not_handled
                if not kernel.ContinueDebugEvent(pid, thread, status):
                    raise ValueError(f"{program}: cannot continue Windows loader check")
                if code == exit_process_event:
                    break
            if process.wait(timeout=10):
                raise ValueError(f"{program}: Windows loader probe failed")
        finally:
            if process.poll() is None:
                kernel.DebugActiveProcessStop(process.pid)
                process.kill()
    return paths


def check_dll_paths(program: Path, required: dict[str, Path], paths: set[Path]) -> None:
    for path in paths:
        candidate = required.get(path.name.lower())
        if candidate and candidate != path:
            raise ValueError(f"{program}: expected {candidate}, loaded {path}")
    for dll in required.values():
        if dll not in paths:
            raise ValueError(f"{program}: missing loaded DLL {dll}")


def check_windows_libraries(
    tools: Path, libraries: dict[str, dict[str, str]], env: dict[str, str]
) -> None:
    for name, imports in libraries.items():
        program = tools / name
        paths = get_loaded_dlls(program, env)
        required = {name: tools / relative for name, relative in imports.items()}
        for path in paths:
            local = program.parent / path.name
            if local.is_file():
                required.setdefault(path.name.lower(), local)
        check_dll_paths(program, required, paths)


def get_required_libraries(program: str, libraries: dict[str, dict[str, str]]) -> dict[str, str]:
    required: dict[str, str] = {}
    pending = [program]
    while pending:
        for name, path in libraries.get(pending.pop(), {}).items():
            if name in required:
                if required[name] != path:
                    raise ValueError(
                        f"{program}: conflicting paths for {name}: {required[name]} and {path}"
                    )
                continue
            required[name] = path
            pending.append(path)
    return required


def check_libraries(tools: Path, libraries: dict[str, dict[str, str]], env: dict[str, str]) -> None:
    loader = Path(
        "/lib64/ld-linux-x86-64.so.2" if tools.name == "x64" else "/lib/ld-linux-aarch64.so.1"
    )
    for program in libraries:
        required = get_required_libraries(program, libraries)
        listing = run(loader, "--list", str(tools / program), env=env)
        loaded = {
            name: Path(path).resolve()
            for name, path in re.findall(r"^\s*(\S+) => (.+?) \(0x", listing, re.MULTILINE)
        }
        for name, relative in required.items():
            if loaded.get(name) != tools / relative:
                raise ValueError(f"{program}: expected {relative}, loaded {loaded.get(name)}")


def check_cluster(tools: Path, env: dict[str, str]) -> None:
    windows = tools.name == "windows-x64"
    suffix = ".exe" if windows else ""
    client = tools / "postgresql/postgresql-17/bin"
    server = client if windows else client.parent / "lib/postgresql/17/bin"
    control = server / ("pg_ctl" + suffix)
    with TemporaryDirectory(dir=env["HOME"]) as directory:
        work = Path(directory)
        cluster = work / "cluster"
        log = work / "server.log"
        password = secrets.token_urlsafe(32)
        password_file = work / "password"
        with password_file.open("x") as stream:
            password_file.chmod(0o600)
            stream.write(password + "\n")
        run(
            server / ("initdb" + suffix),
            "-D",
            str(cluster),
            "-U",
            "postgres",
            "--no-locale",
            "-E",
            "UTF8",
            "-A",
            "scram-sha-256",
            "--pwfile=" + str(password_file),
            env=env,
        )
        password_file.unlink()
        with socket.socket() as listener:
            listener.bind(("127.0.0.1", 0))
            port = str(listener.getsockname()[1])
        with (cluster / "postgresql.conf").open("a") as settings:
            settings.write(
                "\nlisten_addresses = '127.0.0.1'\nunix_socket_directories = ''\njit = off\nport = "
                + port
                + "\n"
            )

        def query(sql: str) -> str:
            return run(
                client / ("psql" + suffix),
                "-XAtq",
                "-v",
                "ON_ERROR_STOP=1",
                "-h",
                "127.0.0.1",
                "-p",
                port,
                "-U",
                "postgres",
                "-d",
                "postgres",
                "-c",
                sql,
                env={**env, "PGPASSWORD": password},
            )

        for attempt in range(2):
            try:
                run(control, "-D", str(cluster), "-l", str(log), "-t", "60", "-w", "start", env=env)
                if query("SHOW server_version_num")[:2] != "17":
                    raise ValueError("expected PostgreSQL 17")
                if not attempt:
                    query(
                        "CREATE TABLE probe(value text); DO $$ BEGIN INSERT INTO probe VALUES ('persisted'); END $$ LANGUAGE plpgsql;"
                    )
                if query("SELECT value FROM probe") != "persisted":
                    raise ValueError("PostgreSQL probe row missing")
            except (ValueError, subprocess.TimeoutExpired) as error:
                details = log.read_text(errors="replace")[-2000:] if log.exists() else ""
                raise ValueError(
                    f"PostgreSQL startup or query failed: {error} {details}"
                ) from error
            finally:
                if (cluster / "postmaster.pid").exists():
                    try:
                        run(
                            control,
                            "-D",
                            str(cluster),
                            "-m",
                            "fast",
                            "-t",
                            "30",
                            "-w",
                            "stop",
                            env=env,
                            timeout=40,
                        )
                    except (ValueError, subprocess.TimeoutExpired) as stop_error:
                        run(
                            control,
                            "-D",
                            str(cluster),
                            "-m",
                            "immediate",
                            "-t",
                            "15",
                            "-w",
                            "stop",
                            env=env,
                            timeout=25,
                        )
                        raise stop_error


def check_installation(root: Path, reference: Path, env: dict[str, str]) -> tuple[Path, int]:
    manifest = json.loads((reference / "manifest.json").read_text())
    target = manifest["target"]
    tools = root / "assets/tools" / target
    windows = target == "windows-x64"
    suffix = ".exe" if windows else ""
    check_files(root, manifest["files"])
    if windows:
        check_windows_libraries(tools, manifest["libraries"], env)
    else:
        check_libraries(tools, manifest["libraries"], env)
    run(reference / ("clients" + suffix), "--check", str(root), env=env, timeout=480)
    for command in ("mongodump", "mongorestore"):
        check_mongo(tools / "mongodb/bin" / (command + suffix), manifest["mongo"], env)
    return tools, sum(map(len, manifest["commands"].values()))


def check(root: Path) -> None:
    with TemporaryDirectory() as work:
        env = {"HOME": work, "TEMP": work, "TMP": work, "LC_ALL": "C", "PATH": work}
        if os.name == "nt":
            env.update({key: os.environ[key] for key in ("SystemRoot", "COMSPEC", "WINDIR")})
            env["PATH"] = str(Path(env["SystemRoot"]) / "System32")
            env["USERPROFILE"] = work
        tools, count = check_installation(root, HERE, env)
        check_cluster(tools, env)
    print(
        f"{tools.name}: hashes, local dependencies, {count} clients, both readers and PostgreSQL 17 restart passed"
    )


if __name__ == "__main__":
    try:
        check(Path(sys.argv[1]).resolve(strict=True))
    except (OSError, ValueError, subprocess.SubprocessError) as error:
        sys.exit(str(error))
