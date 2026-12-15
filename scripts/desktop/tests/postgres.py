import shutil
from pathlib import Path

from desktop.inventory import INITDB_RESOURCES

ROOT = Path(__file__).resolve().parents[3]


def stage_server(prefix: Path) -> None:
    server = prefix / "lib/postgresql/17"
    for name in (
        "bin/postgres",
        "bin/pg_ctl",
        "bin/initdb",
        "lib/plpgsql.so",
        "lib/dict_snowball.so",
    ):
        path = server / name
        path.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy(ROOT / "assets/tools/x64/postgresql/postgresql-17/bin/psql", path)
    for name in INITDB_RESOURCES:
        path = prefix / "share/postgresql/17" / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text("test data")
