---
name: run-app
description: Start, reuse and stop the local Databasus app, and check its pages in the browser through the chrome-devtools MCP server, or the user's own browser through host-browser on request. Use when a task needs to see or click through the web interface, to check a UI change, or to launch the app locally.
---

# Run the app and check it in the browser

Two browser servers are registered for Claude Code and Codex:

- **`chrome-devtools`** is the agent's own browser, the Chromium that Playwright installs in the VM. Use it for every check of your own work. It opens a fresh browser profile in every session, so sign in at the start of each one. Whether the browser is headless or visible is the developer's choice in `.env`; leave `BROWSER_HEADLESS` as it is.
- **`host-browser`** is the user's own Chrome, reached through port 9222 forwarded from the host. Use it only when the user asks. It shares the user's tabs and sign-ins, so open your own tab and leave theirs alone. When it cannot connect, tell the user to turn on remote debugging in Chrome and forward the port as [the VM guide](../../../docs/how-to-setup-vm.md#letting-an-agent-use-your-own-browser) describes.

When `chrome-devtools` is unavailable and `~/.cache/ms-playwright` holds no `chromium-*` directory, install the browser yourself with the commands in [Browser for coding agents](../../../docs/how-to-setup-vm.md#browser-for-coding-agents). Leave the AppArmor step to the user if `sudo` asks for a password, and say that the browser check was skipped. The client starts the browser server with the session, so a newly installed browser serves the next session.

The backend and frontend ports to check and open are the ones the `links` process prints in [`process-compose.yaml`](../../../process-compose.yaml). It also prints the website address. The account, the seeded databases and their sources are listed in the package comment of the [seed command](../../../backend/cmd/seed_dev/doc.go).

## Before opening a page

Check both ports first, and act on what you find:

- **Both answer, and the app is from your worktree:** use it and leave it running when you hand the task over. The app is yours when the process listening on the backend port has its working directory inside your worktree; read it with `ss -ltnp` and `/proc/<pid>/cwd`.
- **Both answer, and the app is from another worktree:** leave it running, skip the browser check and tell the user it was skipped because the running app serves another worktree's code.
- **Only one answers:** start nothing, skip the browser check and tell the user which port is held.
- **Neither answers:** start `mise run run -t=false` at the repository root in the background, and wait until the backend port accepts connections and the seed process has finished.

## Working with the app

- Sign in with the seeded account.
- When the app of your worktree lacks the seeded account or a seeded database, run `go run ./cmd/seed_dev` in `backend/` instead of creating them by hand. It creates only what is missing.
- A browser check adds to the tests the task names and never replaces them.

## When you are done

Stop a run you started yourself before handing the task over. Send SIGINT to the `process-compose` process whose working directory is your worktree root, wait for it to exit, and confirm that the ports of all processes started by that run are free. A run killed with SIGKILL leaves processes and containers behind, so never use it. If a port stays held, tell the user which one.
