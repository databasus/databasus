# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Saved test and rename | StorageComponent | For both roles require one correction and disabled saved Test connection with no request on flagged read. Hold an initially unflagged saved test through its busy state. Refresh details with the flag before releasing HTTP 200 disconnected. Keep the updated details authoritative even if the old result is stale. Require exactly one correction, no generic provider failure or server diagnostic. Exercise stale revision refresh separately. Verify settings access after cancellation. Retain the name, block resubmission and cancel both before and after rejection. Check active name errors, ignore late field errors for both name and endpoint and apply an acknowledged rename after cancellation without reopening the editor. |
| Rename callers | StoragesComponent, RequestLifecycle and WorkspaceResources | Verify rename preserves saved settings and acknowledgement refreshes the list and keeps selection. |
| Saved credentials | Upgrade suite | Create a reachable MinIO storage under the previous image. Verify the upgraded saved connection with the current probe revision and original credentials. Preserve all original storage snapshots. |
| Rejected name | Storage API and dictionaries | Distinguish invalid_request for name and endpoint, leave unrelated errors unchanged and translate the name correction in all locales. |
| Narrow storage details and rename | storageProviderDetails browser journey | At 320 CSS pixels in a long translation check editor and viewer guidance and both inline rename errors. Verify wrapping without horizontal overflow or clipped actions and keyboard access to correction and cancellation. |

## Not selected

- Draft-specific checks run in 03.05. API correction tests run in 03.04. No engine behavior changes.

## Selection

```tests
frontend src/entities/storages/api/storageApi.test.ts
frontend src/shared/i18n/dictionaries.test.ts
frontend src/pages/storages/ui/StorageComponent.test.tsx
frontend src/pages/storages/ui/StoragesComponent.test.tsx
frontend src/app/ui/RequestLifecycle.test.tsx
frontend src/app/ui/WorkspaceResources.test.tsx
suite browser-ui
suite upgrade
```
