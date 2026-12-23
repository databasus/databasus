import json
import os
import shutil
import subprocess
from pathlib import Path

from testing.test_selection import ROOT


def get_environment(directory: Path) -> dict[str, str]:
    environment = os.environ.copy()
    for name in (
        "CI",
        "GITHUB_ACTIONS",
        "PYTHONPATH",
        "GIT_INDEX_FILE",
        "GIT_DIR",
        "GIT_WORK_TREE",
        "DATABASUS_IMAGE",
        "DATABASUS_DESKTOP_APP",
        "DATABASUS_DESKTOP_PACKAGES",
        "DATABASUS_TEST_RUN_ID",
    ):
        environment.pop(name, None)
    environment.update(
        TMPDIR=str(directory),
        TMP=str(directory),
        TEMP=str(directory),
        GOWORK="off",
        DOCKER_HOST="tcp://127.0.0.1:1",
    )
    return environment


def create_checkout(root: Path) -> None:
    shutil.copytree(
        ROOT / "scripts",
        root / "scripts",
        ignore=shutil.ignore_patterns("__pycache__", "*_test.py"),
    )
    environment = get_environment(root)
    subprocess.run(["git", "init", "-q"], cwd=root, env=environment, check=True)
    subprocess.run(
        [
            "git",
            "-c",
            "user.name=Test",
            "-c",
            "user.email=test@example.com",
            "-c",
            "commit.gpgsign=false",
            "commit",
            "--allow-empty",
            "-qm",
            "fixture",
        ],
        cwd=root,
        env=environment,
        check=True,
    )


def create_project(root: Path) -> Path:
    create_checkout(root)
    backend = root / "backend"
    for folder in ("tools/testplatform", "internal/lib/testplatform"):
        shutil.copytree(
            ROOT / "backend" / folder, backend / folder, ignore=shutil.ignore_patterns("*_test.go")
        )
    (backend / "go.mod").write_text("module databasus-backend\n\ngo 1.27\n")
    for file in ("test-slow-packages.txt", "test-shard-weights.txt"):
        (backend / file).touch()
    return backend


def exclude_suites(backend: Path) -> None:
    rules = backend / "internal/lib/testplatform/groups.json"
    groups = json.loads(rules.read_text())
    for group in groups:
        if group.get("suites"):
            group["platforms"] = ["windows/amd64" if os.name != "nt" else "linux/amd64"]
    rules.write_text(json.dumps(groups))


def use_repository_backend(backend: Path) -> None:
    shutil.rmtree(backend)
    shutil.copytree(
        ROOT / "backend",
        backend,
        ignore=shutil.ignore_patterns(
            ".env", "node_modules", "*.exe", "*.test", "temp", "coverage.*"
        ),
    )


def create_desktop_app(root: Path) -> Path:
    app = root / "Desktop build"
    (app / "resources/app/src").mkdir(parents=True)
    (app / "resources/app/package.json").write_text('{"main":"src/main.cjs"}')
    suffix = ".exe" if os.name == "nt" else ""
    for name in ("electron" + suffix, "resources/databasus" + suffix, "resources/app/src/main.cjs"):
        (app / name).touch()

    target = (
        "win32-x64" if suffix else "linux-arm64" if os.uname().machine == "aarch64" else "linux-x64"
    )
    revision = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True).strip()
    (app / "build.json").write_text(json.dumps({"target": target, "revision": revision}))
    return app
