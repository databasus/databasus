# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Docker runtime and installation check | `upgrade` and `e2e-browser` | Both suites start the candidate image. Extend the existing installation scenario to read `/app/openapi.yaml` and compare it with the build's user document. This catches an omitted or stale copy even if HTTP works. |
| Application router | `TestRouter`, `TestHandleUnknownPath`, `TestRequireContractOperation` | Fetch the document before sign-in in production and development. Check status, YAML media type, exact bytes and no cookie. Keep legacy Swagger and guessed child paths unavailable. Ensure unknown paths and uncontracted operations still fail separately. |
| Shared credential check | `TestRouter`, `TestPersonalAPITokens` | A request with both credentials must still fail before public or protected handling, including on the document. The token tests exercise the normal access path as well. |
| Embedded user contract and regenerated Go clients | `TestResponseContract`, `TestCode` and the one-time structure comparison | Check response validation and error declarations. Compare the parsed contract with the baseline to catch any change outside the documentation annotations listed in `design.md`. |
| Generated frontend types | Type check and generation lint | Stale generated comments or accidental type changes can escape a successful server request. |
| Scalar page and Go asset dependency | `TestRouter`, `TestUrlNavigation` in `e2e-browser` | Check local HTML and script delivery and a rendered curl example. Before sign-in, send the health request from Scalar and verify HTTP 200 from GET `/api/v1/system/health` on this instance. |
| Architecture, backend guide and API design skill | Review against `TestRouter`, `TestRequireContractOperation` and the image check | Confirm the guidance names only the three documentation resources as exceptions, preserves the contract guard elsewhere and gives the tested addresses. |

## Not selected

- Storage, backup, verification and other domain tests, including engine variants and installation labels: the structure comparison must confirm that only documentation changed in the contract. Read existing cases for key reuse, S3 probes, storage reassignment and verification targets alongside the UI hints to check the prose. Running those cases cannot detect a misleading description.
- Verification-agent end-to-end tests: its contract, authentication and binaries are unchanged. Exact comparison with the user document covers accidental publication of the other contract.
- Frontend component tests and native packaging suites: regenerated annotations change no frontend runtime or platform-specific code. The HTTP handler is shared across installations; the extra image file is Docker-specific.
- Review hooks and scripts: no tooling or workflow changes.

## Selection

```tests
suite upgrade
suite e2e-browser
backend ./internal/app -run ^TestRouter$
backend ./internal/lib/httpserver -run ^Test(HandleUnknownPath|RequireContractOperation)$
backend ./internal/modules/users -run ^TestPersonalAPITokens$
backend ./internal/lib/contracttest -run ^TestResponseContract$
backend ./internal/lib/apierror -run ^TestCode$
```
