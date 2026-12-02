#!/usr/bin/env python3
"""Rewrites backend/test-shard-weights.txt from the arm64 test durations of one CI run.

Usage: shard_weights.py <run id>

Every backend check of the release workflow uploads the durations of its tests as
`backend-durations-<arch>-<group>`. This command downloads the arm64 ones of the given run,
requires one for every arm64 shard of every sharded group in the workflow and writes a weight for
every top-level test those shards ran. It writes nothing when a shard has no artifact.
"""

import math
import re
import subprocess
import sys
import tempfile
from dataclasses import dataclass
from pathlib import Path

from workflow_jobs import get_jobs

ROOT = Path(__file__).resolve().parents[1]
WORKFLOW_PATH = ROOT / ".github/workflows/ci-release.yml"
WEIGHTS_PATH = ROOT / "backend/test-shard-weights.txt"
ARTIFACT_PREFIX = "backend-durations-arm64-"
DURATIONS_FILE_NAME = "backend-durations.tsv"
SHARD_PATTERN = re.compile(r"^(?P<group>.+)-(?P<index>[0-9]+)-of-(?P<count>[0-9]+)$")
WEIGHTS_HEADER = """\
# Seconds each top-level test of a sharded backend group took on arm64 in one CI run, read by the
# backend:test-group-tests task in mise-tasks/. mise run backend:refresh-shard-weights <run id>
# rewrites this file from that run's backend-durations-arm64-* artifacts. For a test whose scenarios
# are subtests, the value is the sum of its direct subtests' durations, which leave out the wait for
# a -parallel slot; a test that runs in several packages sums them. A sharded group deals its slowest
# tests first so each lands on the least-loaded shard, and a test missing here counts as one second.
# The values only balance the shards: a stale one makes a shard slower, never skips a test.
"""


class MissingShardArtifactError(Exception):
    pass


@dataclass(frozen=True)
class TestDuration:
    package: str
    name: str
    elapsed_seconds: float


def get_arm64_shards(workflow: str) -> list[str]:
    job = get_jobs(workflow)["test-backend"]
    entries = re.findall(r"^ +- group: (\S+)\n +arch: (\S+)$", job, re.M)
    return sorted(
        {group for group, arch in entries if arch == "arm64" and SHARD_PATTERN.match(group)}
    )


def read_durations(durations_text: str) -> list[TestDuration]:
    durations: list[TestDuration] = []
    for line in durations_text.splitlines():
        fields = line.split("\t")
        if len(fields) != 4:
            continue
        package, name, _, elapsed = fields
        durations.append(TestDuration(package, name, float(elapsed)))
    return durations


def get_top_level_seconds(durations: list[TestDuration]) -> dict[str, float]:
    own_seconds: dict[tuple[str, str], float] = {}
    subtest_seconds: dict[tuple[str, str], float] = {}
    for duration in durations:
        top_level_name, separator, subtest_name = duration.name.partition("/")
        key = (duration.package, top_level_name)
        if not separator:
            own_seconds[key] = duration.elapsed_seconds
        elif "/" not in subtest_name:
            subtest_seconds[key] = subtest_seconds.get(key, 0.0) + duration.elapsed_seconds

    seconds_by_test: dict[str, float] = {}
    for key in own_seconds.keys() | subtest_seconds.keys():
        seconds = subtest_seconds.get(key, own_seconds.get(key, 0.0))
        seconds_by_test[key[1]] = seconds_by_test.get(key[1], 0.0) + seconds
    return seconds_by_test


def format_weights(seconds_by_test: dict[str, float]) -> str:
    weights = {name: max(1, math.ceil(seconds)) for name, seconds in seconds_by_test.items()}
    lines = [
        f"{weight} {name}"
        for name, weight in sorted(weights.items(), key=lambda item: (-item[1], item[0]))
    ]
    return WEIGHTS_HEADER + "".join(line + "\n" for line in lines)


def build_weights(artifacts_directory: Path, workflow: str) -> str:
    shards = get_arm64_shards(workflow)
    missing_shards = [
        shard
        for shard in shards
        if not (artifacts_directory / (ARTIFACT_PREFIX + shard) / DURATIONS_FILE_NAME).is_file()
    ]
    if missing_shards:
        raise MissingShardArtifactError(
            "no durations artifact for the arm64 shards: " + ", ".join(missing_shards)
        )

    durations: list[TestDuration] = []
    for shard in shards:
        durations_path = artifacts_directory / (ARTIFACT_PREFIX + shard) / DURATIONS_FILE_NAME
        durations.extend(read_durations(durations_path.read_text()))
    return format_weights(get_top_level_seconds(durations))


def download_artifacts(run_id: str, directory: Path) -> None:
    subprocess.run(
        [
            "gh",
            "run",
            "download",
            run_id,
            "--pattern",
            ARTIFACT_PREFIX + "*",
            "--dir",
            str(directory),
        ],
        cwd=ROOT,
        check=True,
    )


def main(arguments: list[str]) -> int:
    if len(arguments) != 1 or not arguments[0].isdigit():
        print(__doc__, file=sys.stderr)
        return 2

    with tempfile.TemporaryDirectory() as directory:
        artifacts_directory = Path(directory)
        try:
            download_artifacts(arguments[0], artifacts_directory)
        except subprocess.CalledProcessError:
            print(
                "shard weights unchanged: the run's artifacts could not be downloaded",
                file=sys.stderr,
            )
            return 1
        try:
            weights = build_weights(artifacts_directory, WORKFLOW_PATH.read_text())
        except MissingShardArtifactError as error:
            print(f"shard weights unchanged: {error}", file=sys.stderr)
            return 1

    WEIGHTS_PATH.write_text(weights)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
