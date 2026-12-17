# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Profile selection, settings, glossary and storage guide | test:profile, TestDesktopSettings | Launcher output must remain readable by the existing Go loader |
| Port selection | test:profile | A real occupant must not receive a connection |

Run `pnpm --dir desktop test:profile` separately. On a fresh home with .env, check both free loopback ports against 47300–47499. Independently decode the published desktop.json using Go’s documented field names, types and values. Compare the password as a boolean. With one port occupied, verify no contact, retention of the free port and a distinct free replacement in range. With one or both occupied, compare the original bytes until authorization and the same password after atomic publication.

Reuse that home. Check redirection and permissive existing storage, preserving destination bytes and permissions. For duplicate and mis-cased fields require a settings diagnostic without the sentinel password or file changes. While locked, a competing preparation leaves temporary secrets untouched. After release the next owner cleans stale secrets before reporting damaged settings. Check exhaustion once in isolation with the full range reserved.

## Not selected

No services or browser yet. Retain the Go settings integration check for the shared format. No engine behavior changes.

## Selection

```tests
backend ./internal/lib/config -run '^TestDesktopSettings$'
```
