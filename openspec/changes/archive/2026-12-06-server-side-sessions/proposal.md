# Proposal

## Why

A session is a signed token that lives for ten years in the browser's `localStorage`. Signing out only forgets it in that browser, and nobody can see or end the sessions of their own account. Keeping sessions on the server gives a sign-out that really ends the session, a list of the devices that are signed in, and one button that signs out everywhere.

## What Changes

- A sign-in creates a session record on the server. The browser receives an opaque random token in an `HttpOnly` cookie named `databasus_session`; the page's JavaScript never sees it, and nothing about the session is kept in `localStorage` apart from the user ID.
- A session has no time limit: a person who signed in keeps working until they sign out or an account change ends their sessions. The server renews the cookie while the browser uses it, because browsers keep a cookie for at most 400 days.
- Sign-out ends the current session on the server. A new "Sign out on all devices" action ends every session of the user, the current one included.
- Changing the password in the profile or from the host console, resetting it with an emailed code, deactivating a user and an administrator's or operator's reset of a user's authenticator app end every session of that user in the same transaction as the change. Recovering an instance from a Databasus backup deletes every session, as it ends them today.
- The profile gets a "Devices" block: one entry per active session with the kind of device, the sign-in date, the last activity and a "This device" mark. The block holds both ways of signing out: the existing button, renamed from "Logout" to "Sign out" and moved out of the information block, and a new "Sign out on all devices" button with a confirmation.
- A changing request (`POST`, `PUT`, `PATCH`, `DELETE`) to the user API is accepted only when the browser reports that it came from the application's own page. The sign-in operations follow the same rule.
- The frontend development server forwards `/api` to the backend, so the page and the API share one origin in development as they do in production.
- **BREAKING**: every session issued before the upgrade stops working, and each user signs in once more. There is no transition period. The release changelog, which the release workflow builds from commit subjects, says so through this change's commit subject.
- **BREAKING**: the user API no longer accepts a session in `Authorization: Bearer`. The responses of the sign-in operations identify the user only by `userId`: `token` and `email` are removed, while `outcome` in the password sign-in answer and `recoveryCodes` in the app-setup answer stay. The `sessionToken` security scheme is replaced by a cookie scheme. User scripts are not supported; the verification agent keeps its own contract and token.
- Deleted rather than kept: the signed session tokens and their `passwordVersion` claim, the backend's dependency on the master key for sign-in, the `github.com/golang-jwt/jwt/v5` and `github.com/gin-contrib/cors` dependencies, the development-only CORS middleware, the frontend's hard-coded development API port, the token in `localStorage` and the `Authorization` header in the frontend's API client, the password-version rotation that recovery used to end sessions, and every mention of users' scripts calling the API.

## Out of scope

- Ending one chosen session from the list.
- Asking for the password or the second factor again before sensitive actions.
- Time limits for sessions and settings for them.
- Storing or showing the browser, the operating system version, the IP address or the location of a session.
- Any change to the verification agent's API or token, the single-use download tokens or the master-key download token.
- Support for user scripts or automation against the user API.

## Capabilities

### New Capabilities

- `user-sessions`: how a session is created, carried by the cookie, kept alive and ended, which events end every session of a user, and how a user lists their sessions and signs out on one or all devices.

### Modified Capabilities

- `api-http-server`: a session is read only from the session cookie, and a changing request to the user API must come from the application's own page.
- `authenticator-app`: an administrator's reset of a user's app ends that user's sessions; the host reset follows because it has the same effect.
- `frontend-session`: the interface keeps no session credential, startup asks the server whether the session is alive, and sign-out ends the session on the server.
- `frontend-user-screens`: the profile shows the user's devices and offers signing out on all of them.
- `browser-e2e`: the sign-out scenario checks that the session cookie stops working instead of checking that a stored token is gone.

## Impact

- **Rules this change answers to**: the root `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md`.
- **Backend**: the users module (`signin`, `accounts`, `authenticator`, `passwordreset`, `instancerecovery`, `httpapi`), a new migration with the `users_sessions` table, `internal/lib/httpserver` (the origin check, the request facts for the cookie, removal of the CORS middleware), route wiring in `internal/app`, the `apptest` and shared API clients, the development seed and the upgrade test client.
- **API**: `backend/api/openapi.yaml` gets the cookie security scheme, `GET /sessions`, `POST /sign-outs` and `DELETE /sessions`, and sign-in responses without the token and the email.
- **Frontend**: `shared/auth`, `shared/api`, `shared/config`, `vite.config.ts`, the profile page, all seven interface dictionaries, and the screen and browser tests that seed a token.
- **End-to-end**: the Python browser suite stops reading a token from `localStorage`.
- **Documentation**: `docs/architecture.md`, `docs/glossary.md` and the `api-design` skill lose the session-token and users'-scripts wording, and the glossary defines the session device; the commit subject announces the one-time sign-in in the release changelog.
