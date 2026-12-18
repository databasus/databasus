# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| Entry, packaged assets, markers, architecture and launch instructions | desktop:build and test:window | The launcher could use the wrong resources or pass the wrong package marker |
| Window, tray, services and session | test:window and test:backend | Reopening, exit and browser isolation depend on actual processes |

Run `mise run desktop:build`, `pnpm --dir desktop test:backend` and `pnpm --dir desktop test:window` separately. Run the package as an ordinary Linux x64 user with a read-only installation, outbound network denied and a disposable profile. Record those restrictions.

Start the package with the profile's `browser` directory symlinked to a directory containing a sentinel file. Monitor the target through exit. Require startup refusal before any write and unchanged contents. Remove the symlink and launch normally. Verify the window's actual persistent session path resolves inside the prepared `browser` directory.

Relaunch during startup and while hidden. Reopen from the tray. Require one focused window and the same backend process. Register, compare the completed nonempty key download, create two workspaces and select the second. Require its ID after a port change.

Sign in as the same user from a separate client. Pause Desktop requests and call `DELETE /sessions` from that client. Require 204. Quit with Desktop's cookie and local identity intact. Reopen on another port and verify the backend rejects the persisted session with 401 and the window requires sign-in before workspace access.

Check sandbox isolation. Await a renderer fetch to a foreign listener, then attempt navigation and a popup to that listener. After each attempt settles, require zero connections, no external launch and unchanged page and window count.

Follow an internal link within Desktop. Capture system browser launches offline. Click a documentation link and an HTTPS link on an unrelated test domain. Require each exact URL once and no change to the Desktop window. Require no launch or navigation for a scripted click on the same HTTPS link or real clicks on HTTP and custom scheme links.

On Quit check backend exit before database shutdown. On child loss verify page revocation and closure of an established connection before the dialog. Check safe startup and exit errors and the available log path.

Check that Electron passes `DATABASUS_INSTALLATION_METHOD=deb` to the backend for an installed package and suppresses the same marker in development.

Once the packaged journey proves startup, remove any earlier duplicate happy path. Keep lower-level coverage only for a distinct failure or safety boundary that would otherwise be lost.

## Not selected

Desktop checks run separately. Go tests supply their own markers and cover unchanged installation types, API responses and telemetry. They cannot detect launcher forwarding errors. ApplicationStartup.test.tsx covers an unavailable remembered workspace. Server browser suites cannot exercise the native window.

## Selection

```tests
none
```
