# Proposal

## Why

R2 can accept an upload but reject a read by version ID. Only a real bucket can show that the provider also reads, deletes and cancels uploads successfully.

## What Changes

- Verify both probes by content and ownership when version reads are unavailable. Preserve Object Lock and backup deletion safeguards.
- Reuse S3 region discovery and verify R2 inventory before catalog removal and cleanup. Handle native R2 bucket locks as deletion errors.
- Run the shared file cycle on a dedicated unversioned R2 bucket when configured.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Probe verification.
- `storage-file-cleanup` — R2 inventory and safe removal.
- `managed-object-storage-tests` — Real R2 lifecycle.

## Impact

Requires 01–03. Estimate 100 provider, 120 probe and inspection test, 105 shared cycle and test and 20 guide and example lines. Size rationale: reuse Neon's cycle and the inspection fixture. Local cases cover ambiguous responses. An independent client must see the files before deletion to rule out checking an empty prefix.

An R2 bucket lock can leave some or all objects pending cleanup after the backup disappears from the catalog.

Follow root and backend/AGENTS.md. No breaking changes.

**Out of scope**

- An R2 emulator, new storage types, protection bypass, account provisioning, versioned R2 test buckets, cleanup diagnostics (05), Supabase (06) and release CI (07).
