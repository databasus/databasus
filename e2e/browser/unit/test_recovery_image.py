import hashlib
import io
import json
import tarfile
from pathlib import Path

import pytest
from recovery_image import get_archived_image_id

SUITE_DIRECTORY = Path(__file__).parent.parent


@pytest.mark.parametrize("config_path", ["config.json", "blobs/sha256/image-config"])
def test_uses_the_config_digest_shared_by_legacy_and_containerd_engines(
    tmp_path: Path, config_path: str
) -> None:
    config = b'{"architecture":"arm64","os":"linux","rootfs":{"type":"layers","diff_ids":[]}}'
    manifest = json.dumps([{"Config": config_path, "RepoTags": None, "Layers": []}]).encode()
    archive_path = tmp_path / "postgres.tar"
    with tarfile.open(archive_path, "w") as archive:
        for filename, content in [("manifest.json", manifest), (config_path, config)]:
            member = tarfile.TarInfo(filename)
            member.size = len(content)
            archive.addfile(member, io.BytesIO(content))

    assert get_archived_image_id(archive_path) == f"sha256:{hashlib.sha256(config).hexdigest()}"


@pytest.mark.parametrize("manifest", [[], [{}, {}], [{"Config": 42}]])
def test_rejects_an_archive_without_one_unambiguous_image_config(
    tmp_path: Path, manifest: object
) -> None:
    archive_path = tmp_path / "postgres.tar"
    content = json.dumps(manifest).encode()
    with tarfile.open(archive_path, "w") as archive:
        member = tarfile.TarInfo("manifest.json")
        member.size = len(content)
        archive.addfile(member, io.BytesIO(content))

    with pytest.raises(ValueError, match="exactly one image config"):
        get_archived_image_id(archive_path)


def test_requires_the_loaded_image_before_signaling_readiness() -> None:
    script = (SUITE_DIRECTORY / "prepare_recovery.sh").read_bytes()
    assert b"\r" not in script
    lines = script.decode().splitlines()
    assert "set -eu" in lines[:3]
    assert [line for line in lines if line.startswith(("docker ", "touch "))] == [
        "docker info >/dev/null",
        "docker image load --input /postgres.tar",
        'docker image inspect "$E2E_POSTGRES_IMAGE" >/dev/null',
        "touch /tmp/recovery-ready",
    ]
