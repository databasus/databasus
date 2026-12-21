"""External PostgreSQL and MinIO for the installed Desktop scenario."""

import secrets

from desktop.clients import ROOT
from desktop.debian import DesktopNetwork, docker, get_image


class Orders:
    def __init__(self, network: DesktopNetwork) -> None:
        self.password = secrets.token_hex()
        self.access = secrets.token_hex(10)
        self.secret = secrets.token_hex()

        postgres = docker("volume", "create", "--label", network.label).decode().strip()
        minio = docker("volume", "create", "--label", network.label).decode().strip()

        self.postgres = network.run(
            "--network-alias=postgres",
            "--env-file=/dev/stdin",
            f"--volume={postgres}:/var/lib/postgresql/data",
            get_image("postgres:17"),
            stdin=f"POSTGRES_PASSWORD={self.password}\n".encode(),
        )

        self.minio = network.run(
            "--network-alias=minio",
            "--env-file=/dev/stdin",
            f"--volume={minio}:/data",
            get_image("pgsty/minio:RELEASE.2026-08-04T00-00-00Z"),
            "server",
            "/data",
            stdin=f"MINIO_ROOT_USER={self.access}\nMINIO_ROOT_PASSWORD={self.secret}\n".encode(),
        )

        create_bucket = """
            curl -fs --retry 30 --retry-connrefused --retry-max-time 120 http://localhost:9000/minio/health/cluster
            mc alias set test http://localhost:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD"
            mc mb test/backups
        """
        docker("exec", self.minio, "sh", "-ec", create_bucket)

        create_databases = """
            timeout 120 bash -c 'until pg_isready -h 127.0.0.1 -U postgres; do sleep .2; done'
            for database in orders upgraded recovered; do createdb -U postgres "$database"; done
        """
        docker("exec", self.postgres, "bash", "-ec", create_databases)

        self.source = self.get_snapshot("orders")
        if not self.source:
            raise ValueError("empty source comparison")

    def get_snapshot(self, database: str) -> bytes:
        command = [
            "psql",
            "-XqAt",
            "-Upostgres",
            "-vON_ERROR_STOP=1",
            "-vseed=" + str(database == "orders"),
        ]
        query = (ROOT / "desktop/tests/orders.sql").read_bytes()
        return docker("exec", "-i", self.postgres, *command, database, stdin=query)

    def compare(self, database: str) -> None:
        if self.get_snapshot(database) != self.source:
            raise ValueError(f"{database} differs from source")
        print("Verified", database)

    def get_objects(self) -> set[bytes]:
        return set(
            docker(
                "exec", self.minio, "mc", "ls", "--recursive", "--json", "test/backups"
            ).splitlines()
        )
