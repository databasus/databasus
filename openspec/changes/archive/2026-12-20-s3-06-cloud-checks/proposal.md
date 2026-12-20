# Proposal

## Why

Release CI required only Neon. A skipped cloud cycle or a permission error mistaken for retention could let a release through without evidence.

## What Changes

- Verify the nine cycles and four protection results together before enabling the release checks.
- Require all thirteen exact children on native amd64 and arm64. Verify the runner with real Go processes.
- **BREAKING** CI uses `TEST_IS_CLOUD_S3_REQUIRED` and 24 additional repository secrets. Remove the Neon storage flag from the workflow. Document rotation and manual recovery.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ci-pipeline` requires every result and isolates credentials.

## Impact

Follow AGENTS.md and backend/AGENTS.md. Part 06.04 retains the original change name. Build [06.01](../2026-12-20-s3-06-01-cloud-compatibility/proposal.md), [06.02](../2026-12-20-s3-06-02-cloud-cycles/proposal.md) and [06.03](../2026-12-20-s3-06-03-cloud-protection/proposal.md) first. Allow 192 additions for CI, runner tests and guidance.

**Out of scope**

No policy automation, new release triggers, automatic crash recovery or changes to application cleanup scheduling. Automatic cloud deletion of test data after retention ends is outside all four parts.

Change baseline: f0290b85fd8878331ded0e8be553f8f00b93cc13

Owned paths:
- .github/workflows/ci-release.yml
- docs/testing.md
- openspec/changes/s3-06-cloud-checks/design.md
- openspec/changes/s3-06-cloud-checks/proposal.md
- openspec/changes/s3-06-cloud-checks/specs/managed-object-storage-tests/spec.md
- openspec/changes/s3-06-cloud-checks/tasks.md
- openspec/changes/s3-06-cloud-checks/tests.md
- scripts/ci/tests/backend_ci_execution_test.py
- scripts/ci/tests/neon_secret_test.py
- scripts/testing/tests/native_runner_selection_test.py
