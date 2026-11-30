#!/usr/bin/env bash
# Starts the pinned Chrome DevTools MCP server registered for Claude Code in .mcp.json
# and for Codex in .codex/config.toml, in one of two modes:
#   local (the default)  drives the Chromium that Playwright installs in the VM. BROWSER_HEADLESS
#                        chooses a headless browser (true, the default) or a visible window
#                        (false); a value in the client's environment wins over .env. --isolated
#                        gives every session a temporary profile, so parallel sessions never share
#                        a lock.
#   host                 attaches to the developer's own Chrome, whose debugging port 9222 is
#                        forwarded from the host into the VM. Chrome started with remote debugging
#                        from chrome://inspect serves no /json endpoints, so the server takes the
#                        browser WebSocket directly. It connects on its first tool call, so it
#                        starts even while the port is not forwarded.
set -euo pipefail

# mise picks the pinned version from the mise.toml of the current directory, and the client may
# start this script from anywhere.
cd "$(dirname "$0")/.."

mode=${1:-local}

if [[ "$mode" == host ]]; then
    exec mise exec -- chrome-devtools-mcp --wsEndpoint ws://127.0.0.1:9222/devtools/browser
fi

if [[ "$mode" != local ]]; then
    echo "Browser server mode must be local or host, got '$mode'" >&2
    exit 1
fi

# .env holds quoted connection strings, so the value is read out of it instead of sourcing it.
read_env_file_value() {
    local name=$1
    [[ -f .env ]] || return 0
    sed -n "s/^${name}=//p" .env | tail -n 1 | tr -d "\"'\r"
}

headless=${BROWSER_HEADLESS:-$(read_env_file_value BROWSER_HEADLESS)}
headless=${headless:-true}

case "$headless" in
    true) headless_flags=(--headless) ;;
    false) headless_flags=() ;;
    *)
        echo "BROWSER_HEADLESS must be true or false, got '$headless'" >&2
        exit 1
        ;;
esac

# Playwright keeps one directory per Chromium revision; the newest one belongs to the
# Playwright version the frontend pins.
browsers_dir=${PLAYWRIGHT_BROWSERS_PATH:-$HOME/.cache/ms-playwright}
chromium=$(find "$browsers_dir" -path '*/chromium-*/chrome-linux*/chrome' -type f 2>/dev/null | sort -V | tail -n 1)

if [[ -z "$chromium" ]]; then
    echo "Playwright Chromium is not installed in $browsers_dir." >&2
    echo "Install it with: pnpm --dir frontend install && pnpm --dir frontend exec playwright install --with-deps --no-shell chromium" >&2
    exit 1
fi

exec mise exec -- chrome-devtools-mcp --executablePath "$chromium" --isolated --viewport 1440x900 "${headless_flags[@]}"
