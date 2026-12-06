import re
from pathlib import Path

VECTORCHORD_MAJORS_BY_VERSION_ARGUMENT = {
    "VCHORD_VERSION_PG14": range(14, 15),
    "VCHORD_VERSION_PG15_PLUS": range(15, 20),
}


def verify_verification_extension_pins(root: Path) -> None:
    verification = (root / "backend/cmd/verification-agent/images/postgres/Dockerfile").read_text()

    filenames: set[str] = set()
    for argument, majors in VECTORCHORD_MAJORS_BY_VERSION_ARGUMENT.items():
        extension_version = re.search(rf"^ARG {argument}=([\d.]+)$", verification, re.M)
        if extension_version is None:
            raise ValueError(f"verification extension requires an exact version in {argument}")

        filenames |= {
            f"postgresql-{major}-vchord_{extension_version[1]}-1_{architecture}.deb"
            for major in majors
            for architecture in ("amd64", "arm64")
        }

    checksums = (
        (root / "backend/cmd/verification-agent/images/postgres/vectorchord.sha256")
        .read_text()
        .splitlines()
    )
    if (
        len(checksums) != len(filenames)
        or {line.split("  ")[1] for line in checksums if re.fullmatch(r"[a-f0-9]{64}  \S+", line)}
        != filenames
    ):
        raise ValueError("verification extension checksums require all major/architecture records")
