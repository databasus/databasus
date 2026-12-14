import json
import os
import shutil
import subprocess
from pathlib import Path


def install_wrapper(
    directory: Path,
    *,
    command: str = "docker",
    match: tuple[str, ...] = (),
    marker: Path | None = None,
    failure: str = "",
) -> str:
    executable = directory / (command + (".exe" if os.name == "nt" else ""))
    source = Path(__file__).parent / "testdata" / "command.go"
    subprocess.run(["go", "build", "-o", str(executable), str(source)], check=True)
    target = "mise" if command == "mise" else shutil.which(command)
    if not target:
        raise FileNotFoundError(command)
    (directory / "command.json").write_text(
        json.dumps(
            {
                "command": target,
                "match": match,
                "marker": str(marker) if marker else "",
                "failure": failure,
            }
        )
    )
    return os.pathsep.join((str(directory), os.environ["PATH"]))
