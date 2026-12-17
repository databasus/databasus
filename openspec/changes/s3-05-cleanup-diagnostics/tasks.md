# Tasks

## 1. Report cleanup separately

- [ ] 1.1 Extend StorageTestResult for both operations first. Run `mise run generate-api` and `mise run backend:lint`. In TestTestConnection preserve concurrent ownership and replacement checks. Distinguish complete discovery of replaceable probes from interruption internally while returning UNVERIFIED for both. Share read-only page retrieval and validation with backup cleanup. Use S3Bucket for paginated probe and backup cases. Filter entries by requested prefix before pagination and echo it. Preserve malformed responses. Keep probe deletion limited to verified writes and backup retry state separate. Verify with `go -C backend test -count=1 ./internal/modules/storages/internal/providers/s3`.
- [ ] 1.2 Share provider invocation and result mapping after each operation’s access checks. Extend TestTestStorageProtection with successful inventories and exact 403 results for ordinary DENIED and retained PROTECTED. For saved and draft tests check overriding denial and mixed outcomes. After 204 follow the continuation and require VERIFIED for absence or connected UNVERIFIED for surviving versions and contradictory pagination. Retain version, request count, unchanged settings and failure assertions. Document the inventory and ownership boundary in docs/architecture.md. Test omission, redaction, permissions and revision checks with `go -C backend test -count=1 ./internal/modules/storages -run 'TestS3|TestStorageFileCleanup|TestTestStorage'` and `mise run backend:lint`.

## 2. Show the outcome

- [ ] 2.1 Localize the saved and draft results in all seven dictionaries. Preserve approval and failure precedence. Check one localized success for VERIFIED, listing and deletion guidance for DENIED, stale responses and language changes with `pnpm --dir frontend test src/pages/storages/ui/StorageComponent.test.tsx src/features/edit-storage src/shared/i18n/dictionaries.test.ts src/app/ui/RequestLifecycle.test.tsx`.
- [ ] 2.2 Check warnings and primary actions at 320 CSS pixels with enlarged text and keyboard navigation. Run `pnpm --dir frontend test:browser --project=ui`, `mise run frontend:lint` and `pnpm --dir frontend build`.
