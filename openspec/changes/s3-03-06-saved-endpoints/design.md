# Design

## Context

The saved probe revision depends on the storage ID and settings (s3/settings.go:31–35).

## Goals / Non-Goals

Prove that valid saved credentials still work after an upgrade. Keep production behavior unchanged.

## Decisions

Follow backend/AGENTS.md and the storage boundary in docs/architecture.md. Create a path-style MinIO storage on the upgrade network with the previous image. Compare encrypted S3 and SFTP values privately across the upgrade because a successful probe cannot detect re-encryption or SFTP key loss. Snapshot comparisons alone cannot show whether the provider accepts the stored keys. Use the upgraded list response for the current probe revision and test the saved storage without submitting credentials.

## Risks / Trade-offs

Keep the revision out of upgrade and retirement snapshots because it can change independently of the stored credentials.

## Migration Plan

Run the upgrade suite before S3 04. No data migration is needed.
