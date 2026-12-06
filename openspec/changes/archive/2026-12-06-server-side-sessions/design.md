# Design

## Context

See proposal.md for the motivation. The current session is a signed token:

- `backend/internal/modules/users/internal/signin/session.go:17` sets a ten-year lifetime, and `session.go:36` signs the user ID, role and password version with the master key's secret. `signin/service.go:63` builds the signer from `Deps.MasterKey`.
- `signin/authentication_service.go:10` parses the token on every request, loads the user and compares the password version (`:29`). That comparison is what ends sessions today when a password changes, and the activity check ends them for a deactivated user.
- `users/internal/httpapi/access.go:63` reads the token from `Authorization`, and `:94` binds the request to the token's digest through `identity.WithSession` (`identity/session.go:13`). Identity proofs, such as the master-key export code, are bound to that digest.
- Recovery ends the recovered instance's sessions by rotating every password version (`users/internal/instancerecovery/state_repository.go:97`), and `instancebackups/internal/recovery/startup_test.go:51` checks the rotation.
- Every password replacement goes through `accounts.ReplacePassword` (`accounts/profile_service.go:121`): the profile change (`:116`), the host console (`accounts/console_service.go:142`) and the emailed reset (`passwordreset/service.go:189`).
- Deactivation is `accounts.DeactivateUser` (`accounts/administration_service.go:91`). Both app resets call `authenticator.DeleteApp` (`authenticator/reset_service.go:14`): the administrator's through `accounts/administration_service.go:141` and the host's through `reset_service.go:48`. Nothing else calls it.
- The user contract routes run behind the contract guard and the users access middleware (`internal/app/routes.go:54`); the agent contract has its own group. In development the router allows any origin (`internal/app/server.go:147`, `internal/lib/httpserver/allow_any_origin.go`) because the frontend calls `:4005` directly (`frontend/src/shared/config/deploymentConfig.ts:25`).
- The frontend keeps the token and the user ID in `localStorage` (`frontend/src/shared/auth/session.ts:13`), and the API client sets `Authorization` (`frontend/src/shared/api/apiClient.ts:17`). Startup already loads the stored user with `getUser` (`frontend/src/entities/users/api/userApi.ts:78`).
- Test and tool clients send `Authorization: Bearer`: `internal/lib/apiclient/apiclient.go:52` for every API test, `cmd/seed_dev/api_client.go:52`, `e2e/upgrade/api_client_test.go:58`, `e2e/browser/scenarios/navigation_api.py:18` and the Playwright fixture `frontend/browser/openAccount.ts:21`.

The change answers to the root `AGENTS.md`, `backend/AGENTS.md` (services own transactions, repositories change one column with one `UPDATE`, periodic work goes through `background.Runner`, time comes from the clock in `Deps`, migrations are created with goose and keep structural constraints) and `frontend/AGENTS.md` (shared API owns transport, copy lives in all seven dictionaries).

## Goals / Non-Goals

**Goals:**

- One way to carry a user session: the `databasus_session` cookie, checked against a stored digest on every request.
- Every account change that needs a new sign-in ends sessions in its own transaction, so a rolled-back change ends nothing.
- Delete the signed-token machinery and everything that existed only for it.

**Non-Goals:**

- A general session framework for other kinds of clients. The verification agent keeps its token.
- Keeping a session alive across instances. Recovery ends all sessions, as it does today.

## Decisions

### An opaque token with its digest in `users_sessions`

The token is 32 bytes from `crypto/rand`, encoded as unpadded base64url. The server stores its SHA-256 in hex, the same digest `identity.WithSession` already uses, so identity proofs keep working unchanged. The table:

| Column | Type | Notes |
|---|---|---|
| `id` | `UUID NOT NULL DEFAULT gen_random_uuid()` | primary key |
| `user_id` | `UUID NOT NULL` | `REFERENCES users (id) ON DELETE CASCADE` |
| `token_sha256` | `TEXT NOT NULL` | unique |
| `device` | `TEXT NOT NULL` | one of the `SessionDevice` values, validated in code |
| `created_at` | `TIMESTAMPTZ NOT NULL` | |
| `last_used_at` | `TIMESTAMPTZ NOT NULL` | |

Every column is `NOT NULL`, as "Data" in `docs/architecture.md` and "Migrations" in `backend/AGENTS.md` require. An index on `user_id` serves listing and ending a user's sessions. The migration is created with `goose -dir migrations create users_sessions sql` and its down step drops the table.

Rejected:

- Keeping the signed token and adding a deny list. Every request would still need a lookup, and the master key would still sign sessions.
- Short signed access tokens with a stored refresh token. Two kinds of tokens and a refresh flow for an application that already reads the user from the database on every request.

### Sessions get their own package below the services that end them

A new package `users/internal/sessions` owns the repository, token creation, the recording of uses and the device classification. It imports only `lib` and `identity`. `signin` creates and authenticates sessions; `accounts` and `authenticator` end them inside their own transactions. `passwordreset` ends them through `accounts.ReplacePassword`.

Rejected:

- Keeping sessions in `signin`. `signin` imports `accounts` (`signin/service.go:15`), so `accounts` could not end sessions without an import cycle.
- Putting sessions in `accounts`. Accounts would then own a sign-in concept, and `authenticator` would reach sessions through accounts.

### Sessions end at the single point each change passes through

- `accounts.ReplacePassword` ends every session of the user. It already runs inside the caller's transaction, so the profile change, the host console change and the emailed reset all end sessions, and the console path cannot be forgotten.
- `accounts.DeactivateUser` ends every session in its transaction. A later reactivation therefore brings no session back, which today happens because the old token starts passing the activity check again.
- `authenticator.DeleteApp` becomes `ResetApp`, deletes the app and ends every session only when an app was removed. Its two callers are exactly the two resets, so both follow the spec, and the new name states both effects.
- A sign-in that the password proved stores its session in a transaction that reads the user row `FOR SHARE` and compares its password version and status with the ones the proof saw. A password replacement or deactivation that committed in between refuses the sign-in. One that commits later waits for the row and then ends the new session with the others. The signed token carried the password version for the same reason.

Rejected:

- Ending sessions in each HTTP operation. The host console password change has no HTTP operation and would be missed.
- A database trigger on `users`. It hides a product rule from the service code and the tests that read it.

### A session has no time limit, and the last use is written at most every 5 minutes

A session that exists authorizes requests. Only a sign-out, a sign-out on all devices, an account change that ends every session and a recovery delete it. After a successful check, one `UPDATE users_sessions SET last_used_at = ? WHERE id = ? AND last_used_at <= ?` with `now` and `now - 5 minutes` records the use, and its affected row count tells the middleware whether the use was recorded. `last_used_at` feeds only the Devices block and its order. All times come from the clock in `Deps`, so tests move them with `apptest.App.Clock`.

Rejected:

- An idle limit and an absolute limit. A person who signed in would be sent back to the sign-in page while working, and the product decision is that they keep working until they sign out.
- Writing `last_used_at` on every request. Every read would become a write.
- Deleting old sessions in the cleanup job. With no limit, no session is ended by time, and "Sign out on all devices" clears forgotten ones.

### Authentication reads the session and then the user

`signin.Authenticate` takes the cookie's token, finds the session by digest, records the use, loads the user through `accounts` as today and refuses an inactive one. It returns the actor and the session's ID and digest. The password-version comparison and the master-key dependency of `signin` are deleted. `identity.WithSession` takes the session ID and the digest, so the list can mark the current session and sign-out can end it without another lookup.

Rejected: one SQL join of sessions and users. The users table belongs to `accounts`, and the module keeps one repository per table.

### The cookie

`databasus_session`, `HttpOnly`, `SameSite=Strict`, `Path=/api`, `Max-Age=34560000`, which is 400 days, the longest lifetime browsers keep a cookie. Deletion sends the same name and path with `Max-Age=0`. Each completing sign-in operation, `POST /sign-outs`, `DELETE /sessions` and `changeUserPassword` declares `Set-Cookie` as a response header in the contract. The strict handler fills it, so the cookie is documented and generated like any other header. The cookie is written by one unit in `users/internal/httpapi`.

Rejected:

- `SameSite=Lax`. Lax still sends the cookie with a top-level `GET` from another site. The page itself never needs the cookie because it is scoped to `/api`, so `Strict` costs nothing. After a return from GitHub or a link in an email, the page loads without the cookie and its own requests carry it.
- `Expires`. An absolute date depends on the server's and the browser's clocks agreeing; `Max-Age` does not.
- A Gin middleware that adds the header after the handler. The strict handler would not know the cookie exists, and the contract would not show it.
- A cookie without `Max-Age`. The browser would drop it when it closes, so a person would sign in again after every restart.

### The access middleware renews the cookie while the session is used

A cookie with no session limit still expires in the browser after 400 days. When `Authenticate` reports that it recorded a use, the access middleware sets the same cookie again with the same token and a fresh `Max-Age`, before the handler runs. A browser in use therefore never loses its cookie, and the renewal costs one header at most every 5 minutes per session. The generated strict handlers write `Set-Cookie` with `Header().Set`, so an operation that sets or deletes the cookie itself replaces the renewal. The security scheme of the contract describes the renewal, because it can happen on any operation that needs a session.

Rejected:

- Renewing on every request. A header on every response for no gain over once every 5 minutes.
- Renewing when the last use is older than a day. The last use of a session in daily use is never that old, so its cookie would never be renewed.
- A new token at each renewal. Two tabs sending requests at once would race, and one of them would hold a token that no longer exists.

### Secure follows what the browser reports

The cookie carries `Secure` when the request came over TLS, carries `X-Forwarded-Proto: https`, or carries an `Origin` that starts with `https://`. The existing middleware that records the client's IP (`internal/lib/httpserver/client_ip.go:13`) becomes `RememberClient`. It also records the User-Agent and whether the browser uses HTTPS, because a strict handler sees only the request context. The file is renamed with its unit to `client.go`, its test to `client_test.go`, and `GetClientIP` is joined by `GetClientUserAgent` and the predicate `IsClientUsingHTTPS`.

Rejected:

- A list of trusted proxies. The backend has no such setting, and Gin trusts every proxy by default. A value from the client only affects that client's own cookie, so trust adds nothing.
- `X-Forwarded-Proto` alone. nginx does not send it by default, and a proxied HTTPS instance would get a cookie without `Secure`.
- Always `Secure`. A browser on `http://192.168.x.x:4005` would drop the cookie.
- Declaring `User-Agent` as a parameter of every sign-in operation. Seven operations would gain a header parameter that no caller sets on purpose.

### The origin check is the standard library's `CrossOriginProtection`

`internal/lib/httpserver` wraps `net/http.CrossOriginProtection` (Go 1.25 and later; `backend/go.mod` pins 1.27) as Gin middleware. Its deny handler writes a `Problem` with 403 `permission_denied`. `internal/app/routes.go` mounts it on the user contract group between the contract guard and the users access middleware, so it runs before the session check and also covers public operations. The agent group does not get it.

Rejected:

- Our own implementation of the same rules. The standard library already implements them and is tested.
- Refusing a changing request that has neither `Sec-Fetch-Site` nor `Origin`. Browsers always send `Origin` with these methods, so the rule changes nothing for pages. It would break the development seed, the upgrade test and every API test client, which would have to send a fake `Origin`.
- A new error code. The application's own page never receives this answer, and a new code needs seven translations.
- Mounting the check on the whole router. It would also run on the agent API, which no browser calls.

### Three new operations, and sign-in answers lose the token and the email

| Operation | Path | Answer |
|---|---|---|
| `listSessions` | `GET /sessions?limit&after` | 200 page of `Session` items, newest `lastUsedAt` first |
| `signOut` | `POST /sign-outs` | 204, deletes the cookie |
| `signOutEverywhere` | `DELETE /sessions` | 204, deletes the cookie |

`Session` is `{id, device, createdAt, lastUsedAt, isCurrent}` with the enum `SessionDevice`. Three sign-in response schemas carry the token and the email today, and each loses both:

- `Session` (`backend/api/openapi.yaml:5011`), returned by sign-up, GitHub, Google and the emailed code, becomes `SignedInUser { userId }`. The name `Session` moves to the list item.
- `SignInCompleted` (`openapi.yaml:5055`), the completed branch of `SignInOutcome`, keeps `{ outcome, userId }`.
- `AuthenticatorAppSetupSession` (`openapi.yaml:5131`) keeps `{ userId, recoveryCodes }`, because the codes are shown only in that answer.

The frontend never reads `email` (`frontend/src/shared/auth/session.ts:72`). The `sessionToken` bearer scheme (`openapi.yaml:4587`) becomes `sessionCookie`: `type: apiKey`, `in: cookie`, `name: databasus_session`. The frontend needs no new operation to learn whether the session is alive, because `getUser` with the stored ID already answers 401 without one.

Rejected:

- `GET /users/me`. Startup already makes the `getUser` call, and the ID is stored next to it.
- A list without paging. The contract rule pages every list, and the frontend's complete-listing helper reads all pages.
- `DELETE /sessions/current`. The literal `current` would stand where the api-design path rule puts an entity ID, and no other path uses such an alias. `POST /sign-outs` follows the action-resource style the contract already uses, such as `POST /password-resets` and `POST /password-reset-completions`.
- `DELETE /sessions/{sessionId}` limited to the current session. The frontend would first have to list sessions to learn its own ID.
- `POST /sign-outs` with a flag for every device. `DELETE /sessions` reads as what it does: it deletes the user's whole collection.

### Device classification is an ordered match on the User-Agent

`sessions` maps the User-Agent once at sign-in: `iPhone`, then `iPad`, then `Android`, then `Windows`, then `Mac OS X`, then `Linux`, otherwise `OTHER`. Android comes before Linux because Android browsers also name Linux.

Rejected: a User-Agent parsing library. A new dependency for seven buckets. The cost is that iPadOS in its default desktop mode reports itself as a Mac and is listed as `MACOS`.

The glossary names this value the session device: the kind of device a session was signed in from. It is not an identity of a physical device. The profile's Devices block shows one entry per session, so one Mac signed in twice appears as two "macOS" entries, and the API field `device`, the `SessionDevice` enum and the block's copy all use the word in that sense.

### Recovery deletes sessions instead of rotating password versions

`endSessionsAndCodes` adds `DELETE FROM users_sessions` and drops `UPDATE users SET password_version = gen_random_uuid()`. The rotation existed only to end signed sessions. The pending sign-ins that also read the password version are deleted by the same list. The recovery startup test checks that no session survives instead of checking the rotation. The password version stays for pending sign-ins (`signin/two_factor_verification_service.go:196`).

### Frontend

- `shared/auth/session.ts` keeps a snapshot of `{userId, generation}`. The token key is removed from storage on every transition, so a browser upgraded from an earlier release does not keep the old token. `invalidateSession` tests for a user ID instead of a token. The generation logic stays.
- `shared/api/apiClient.ts` stops setting `Authorization`. It still remembers which session snapshot a request started under, so a late 401 ends only that session.
- `getApplicationServer` returns the page's own origin in every mode. `vite.config.ts` gets `server.proxy` for `/api` to `http://localhost:4005`. The development CORS middleware and the `github.com/gin-contrib/cors` dependency are deleted.
- The profile's sign-out calls `signOut` and then ends the local session whatever the result. "Sign out on all devices" ends the local session only after the server confirms it.
- The Devices block lives in `pages/profile` and reads every page of `listSessions` with the shared complete-listing helper.

### Test and tool clients send the cookie explicitly

`apiclient.WithSessionToken` becomes `WithSessionCookie`, which sends `Cookie: databasus_session=<token>`. `apptest` reads the token from the `Set-Cookie` header of the sign-up or sign-in response, and `apptest.Session` keeps it. The development seed and the upgrade test's current-release client do the same. The upgrade test's previous-release client keeps `Authorization`, because the old release only understands that. After the upgrade it checks that the old token gets 401. The Python browser suite calls the API from the page with the browser's own cookie. The Playwright fixture stores only the user ID.

Rejected: a cookie jar per client. A client that signs out would lose the cookie, so a test could not then show that the old token is refused, and which session a client uses would be hidden in the jar.

### Dependencies and wording that go away

`github.com/golang-jwt/jwt/v5` is used only by `signin/session.go` and two test files, so it leaves `go.mod`. The test that forged a token signed with the master key is replaced by two checks: a token that names no session gets 401, and the upgrade test's real token from the earlier release gets 401. `docs/architecture.md:246` and the `api-design` skill stop saying that users' scripts call the API. `docs/architecture.md:571` and `:609`, the glossary entries "Session" and "Password version" (`docs/glossary.md:52`), a new glossary entry "Session device", the access paragraph (`docs/architecture.md:259`) and the `api-design` rules about returning a session token once and about a link that cannot carry the session header describe the cookie.

## Screens

The profile already has the information block, the authenticator app block and the password block. The Devices block sits after the authenticator app block. The existing "Logout" button moves from the information block into the Devices block and becomes "Sign out", so both ways of ending sessions sit in one place and use one verb. Neither action is the screen's main action or a destructive one: a user can sign in again. Both buttons therefore use the ordinary outline style instead of the red one.

```
+--------------------------------------------------+
| Devices                                          |
|                                                  |
| macOS                                This device |
| Signed in on Nov 12, 2026                        |
| Active now                                       |
|                                                  |
| iPhone                                           |
| Signed in on Dec 3, 2026                         |
| Active 2 hours ago                               |
|                                                  |
| [ Sign out ]  [ Sign out on all devices ]        |
+--------------------------------------------------+
```

- The kinds of device read "iPhone", "iPad", "Android", "Windows", "macOS", "Linux" and "Other device".
- The sign-in date and the last activity sit on separate lines, because an absolute date and a relative one break badly on one line at 320 pixels.
- "This device" is plain muted text: the user has nothing to do about it.
- A failed load shows the existing load-failure message with a retry inside the block.

```
+--------------------------------------------------+
| Sign out on all devices?                     [x] |
|                                                  |
| You will need to sign in again on every device,  |
| including this one.                              |
|                                                  |
|            [ Cancel ]  [ Sign out on all devices ] |
+--------------------------------------------------+
```

- The action is not irreversible, but it also signs out the devices the user is not holding, so the dialog names that consequence. The confirming button repeats the action instead of saying "OK".
- A failure shows the translated error inside the dialog and keeps the user signed in.

## Risks / Trade-offs

- [Everyone signs in again after the upgrade] → The commit subject, which becomes the release changelog entry, says so, and the frontend removes the old token key on its first session transition.
- [A browser that blocks cookies cannot sign in] → Such a browser already cannot use most web applications; the cookie is first-party and needs no third-party permission.
- [`SameSite=Strict` might seem to break the GitHub or Google return] → Browsers withhold a `Strict` cookie only from the cross-site navigation itself. The return page needs no cookie, and its own call to the sign-in operation is same-site, so its `Set-Cookie` is stored and later requests carry it.
- [iPads in desktop mode show as macOS] → Accepted; the label only helps the user orient.
- [A proxy that rewrites `Host` would make the `Origin` fallback refuse the application's own page] → Every current browser sends `Sec-Fetch-Site`, which the check reads first and which does not depend on `Host`. Only a browser too old to send it falls back to comparing `Origin` with `Host`.
- [Session lookups add a query per request] → The query hits a unique index, and the user lookup already ran on every request.

## Migration Plan

1. The new migration creates `users_sessions` at startup. Nothing reads the old tokens any more, so every earlier session gets 401 at its next request and the interface shows the sign-in screen.
2. Rolling back to the previous release leaves `users_sessions` unused, because that release only runs its own migrations. It issues signed tokens again, and everyone signs in once more.
3. The commit subject announces the one-time sign-in, because the release workflow builds the changelog from commit subjects only (`.github/workflows/ci-release.yml:1610`).
