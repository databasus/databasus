# Proposal

## Why

R2 can accept an upload but reject a read by version ID. Only a real bucket can show that the provider also reads, deletes and cancels uploads successfully.

## What Changes

- Verify both probes by content and ownership when version reads are unavailable. Preserve Object Lock and backup deletion safeguards.
- Default the R2 signing region and verify R2 inventory and bucket locks before catalog removal and cleanup.
- Run the shared Neon file cycle on real R2. Allow unconfigured local runs to skip R2. Require it in release CI on both architectures.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `storages` — Probe verification.
- `storage-file-cleanup` — Signing and safe removal.
- `managed-object-storage-tests` — Real R2 lifecycle.
- `ci-pipeline` — Required R2 result and secret isolation.

## Impact

Requires 01–03. Estimate 135 provider, 155 probe and inspection test, 145 shared cycle and test, 40 CI and workflow test and 25 guide and example lines. Size rationale: reuse Neon's cycle, settings and result checks and extend the existing inspection fixture. A lock on one part must preserve restore access. Dropping independent inventory could hide failed deletion. A passing parent could hide skipped coverage.

Follow root and backend/AGENTS.md. No application API or settings break. **BREAKING** Release CI requires four new R2 secrets.

**Out of scope**

- An R2 emulator, new storage types, protection bypass, account provisioning, cleanup diagnostics (05), and Supabase (06).
