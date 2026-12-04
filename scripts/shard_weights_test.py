import tempfile
import unittest
from pathlib import Path

from shard_weights import (
    ARTIFACT_PREFIX,
    DURATIONS_FILE_NAME,
    WEIGHTS_HEADER,
    MissingShardArtifactError,
    build_weights,
)

WORKFLOW = """\
name: CI and Release

jobs:
  test-backend:
    strategy:
      matrix:
        include:
          - group: logical
            arch: arm64
            runner: namespace-profile-8vcpu-16ram-ubuntu-22-arm
          - group: physical-1-of-2
            arch: arm64
            runner: namespace-profile-4vcpu-8ram-ubuntu-22-arm
          - group: physical-2-of-2
            arch: arm64
            runner: namespace-profile-4vcpu-8ram-ubuntu-22-arm
          - group: physical-1-of-2
            arch: amd64
            runner: namespace-profile-4vcpu-8ram-ubuntu-22-x64
          - group: physical-2-of-2
            arch: amd64
            runner: namespace-profile-4vcpu-8ram-ubuntu-22-x64

  build-image:
    runs-on: namespace-profile-2vcpu-4ram-ubuntu-26-x64
"""
PG17 = "databasus-backend/internal/modules/backups/e2e/postgresqlphysical/pg17"
PG18 = "databasus-backend/internal/modules/backups/e2e/postgresqlphysical/pg18"


def write_artifact(directory: Path, shard: str, lines: list[str]) -> None:
    artifact = directory / (ARTIFACT_PREFIX + shard)
    artifact.mkdir()
    (artifact / DURATIONS_FILE_NAME).write_text("".join(line + "\n" for line in lines))


class ShardWeightsTest(unittest.TestCase):
    def test_sums_direct_subtests_across_packages_and_orders_by_weight(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            artifacts = Path(directory)
            write_artifact(
                artifacts,
                "physical-1-of-2",
                [
                    f"{PG17}\tTestRestore/full\tpass\t30.20",
                    f"{PG17}\tTestRestore/full/check\tpass\t29.00",
                    f"{PG17}\tTestRestore/incremental\tpass\t40.10",
                    f"{PG17}\tTestRestore\tpass\t71.00",
                    f"{PG18}\tTestRestore/full\tpass\t10.00",
                    f"{PG18}\tTestRestore\tfail\t10.50",
                ],
            )
            write_artifact(
                artifacts,
                "physical-2-of-2",
                [
                    f"{PG17}\tTestArchive\tpass\t80.40",
                    f"{PG17}\tTestQuick\tpass\t0.10",
                    f"{PG17}\tTestBravo\tskip\t5.00",
                    f"{PG17}\tTestAlpha\tpass\t5.00",
                ],
            )

            weights = build_weights(artifacts, WORKFLOW)

        self.assertEqual(
            weights,
            WEIGHTS_HEADER
            + "81 TestArchive\n81 TestRestore\n5 TestAlpha\n5 TestBravo\n1 TestQuick\n",
        )

    def test_produces_the_same_weights_for_the_same_artifacts(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            artifacts = Path(directory)
            write_artifact(
                artifacts,
                "physical-1-of-2",
                [f"{PG17}\tTestB\tpass\t2.00", f"{PG17}\tTestA\tpass\t2.00"],
            )
            write_artifact(artifacts, "physical-2-of-2", [f"{PG18}\tTestC\tpass\t3.00"])

            first_weights = build_weights(artifacts, WORKFLOW)
            second_weights = build_weights(artifacts, WORKFLOW)

        self.assertEqual(first_weights, second_weights)
        self.assertTrue(first_weights.endswith("3 TestC\n2 TestA\n2 TestB\n"))

    def test_fails_and_names_the_arm64_shard_without_an_artifact(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            artifacts = Path(directory)
            write_artifact(artifacts, "physical-1-of-2", [f"{PG17}\tTestA\tpass\t2.00"])

            with self.assertRaises(MissingShardArtifactError) as raised:
                build_weights(artifacts, WORKFLOW)

        self.assertIn("physical-2-of-2", str(raised.exception))
        self.assertNotIn("physical-1-of-2", str(raised.exception))

    def test_reads_only_the_shards_of_the_workflow_file(self) -> None:
        workflow = (
            Path(__file__).resolve().parents[1] / ".github/workflows/ci-release.yml"
        ).read_text()
        with tempfile.TemporaryDirectory() as directory:
            with self.assertRaises(MissingShardArtifactError) as raised:
                build_weights(Path(directory), workflow)

        named_shards = str(raised.exception).split(": ", 1)[1].split(", ")
        self.assertIn("cnpg-1-of-5", named_shards)
        self.assertIn("other-3-of-3", named_shards)
        self.assertNotIn("logical", named_shards)
        self.assertNotIn("storage-providers", named_shards)


if __name__ == "__main__":
    unittest.main()
