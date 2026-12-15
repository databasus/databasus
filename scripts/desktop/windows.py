import os
import re
import subprocess
from pathlib import Path

import windows_clients
from dependencies.desktop import SERVER, Desktop

from desktop.inputs import Inputs, extract_zip
from desktop.linux import PG_PREFIX, server_resource

SYSTEM = set(
    """advapi32 bcrypt comctl32 comdlg32 crypt32 dbghelp dnsapi gdi32 hid iphlpapi kernel32 msimg32 msvcrt normaliz ole32 oleacc oleaut32 rpcrt4 secur32 setupapi shell32 shlwapi user32 uxtheme version winmm wldap32 ws2_32 wsock32 ntdll wintrust netapi32 userenv psapi cryptbase shcore""".split()
)


def install(
    inputs: Inputs, desktop: Desktop, tools: Path, commands: dict[str, list[str]]
) -> dict[str, dict[str, str]]:
    folders = windows_clients.get_folders(commands)
    for key, source in desktop.windows.items():
        archive = inputs.fetch(key, source)
        folder = folders[key]
        programs = list(commands[folder])
        if key == SERVER:
            programs.extend(["postgres.exe", "initdb.exe", "pg_ctl.exe"])

            def select(name: str) -> Path | None:
                if (
                    name in {"lib/plpgsql.dll", "lib/dict_snowball.dll"}
                    or name.startswith("share/")
                    and server_resource(name.removeprefix("share/"))
                ):
                    return tools / PG_PREFIX / name
                return None

            extract_zip(archive, select)
        windows_clients.copy_bundle(archive, tools / folder, programs)
    windows_clients.install_runtime(tools, commands)
    return check_imports(tools)


def check_imports(tools: Path) -> dict[str, dict[str, str]]:
    libraries: dict[str, dict[str, str]] = {}
    for folder in tools.glob("**/bin"):
        dlls = {
            path.name.lower(): path for path in folder.glob("*") if path.suffix.lower() == ".dll"
        }
        executables = list(folder.glob("*.exe"))
        imports: dict[Path, set[Path]] = {}
        pending = executables + list((folder.parent / "lib").glob("*.dll"))
        used: set[Path] = set()
        while pending:
            program = pending.pop()
            if program in used:
                continue
            used.add(program)
            imports[program] = set()
            listing = subprocess.check_output(
                ["objdump", "-p", program],
                text=True,
                errors="replace",
                env={**os.environ, "LC_ALL": "C"},
            )
            for name in re.findall(r"dll name: (\S+)", listing.lower()):
                if (
                    name.startswith("api-ms-win-")
                    or name.removesuffix(".dll") in SYSTEM
                    or name == "winspool.drv"
                ):
                    continue
                if name == "postgres.exe" and (folder / name).is_file():
                    continue
                if name not in dlls:
                    raise ValueError(f"{program}: missing local DLL {name}")
                imports[program].add(dlls[name])
                pending.append(dlls[name])
        for executable in executables:
            required: dict[str, str] = {}
            pending = list(imports[executable])
            while pending:
                dll = pending.pop()
                if dll.name.lower() not in required:
                    required[dll.name.lower()] = dll.relative_to(tools).as_posix()
                    pending.extend(imports[dll])
            libraries[executable.relative_to(tools).as_posix()] = required
        for path in dlls.values():
            if path not in used and path.name.lower() not in windows_clients.RUNTIME:
                path.unlink()
    return libraries
