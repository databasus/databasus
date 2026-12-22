#!/usr/bin/env bash
set -euo pipefail

scripts_dir="$(cd "${BASH_SOURCE[0]%/*}" && pwd)"
root="${scripts_dir%/*}"

call_rpc() {
  local method=$1
  local payload=$2
  local output=""
  local attempt

  for attempt in 1 2 3 4 5; do
    if output=$(opencode api post "/api/rpc/review-gate/${method}" \
      -H "x-opencode-directory: ${root}" \
      -d "{\"input\":${payload}}" 2>&1); then
      printf '%s\n' "$output"
      return 0
    fi

    if [[ $attempt -lt 5 && "$output" == *"rpc.unavailable"* ]]; then
      sleep 0.3
      continue
    fi

    printf '%s\n' "$output" >&2
    return 1
  done

  return 1
}

run_doctor() {
  local failed=0
  local tool path

  for tool in git openspec opencode; do
    if path=$(command -v "$tool" 2>/dev/null); then
      printf '%s: %s\n' "$tool" "$path"
    else
      printf '%s: not found\n' "$tool"
      failed=1
    fi
  done

  if [[ $failed -ne 0 ]]; then
    return 1
  fi

  if opencode api get /api/info >/dev/null 2>&1; then
    printf 'opencode service: reachable\n'
  else
    printf 'opencode service: not reachable\n'
    return 1
  fi

  local doctor_json
  if ! doctor_json=$(call_rpc doctor '{}' 2>&1); then
    printf 'review-gate plugin: unreachable (%s)\n' "$doctor_json"
    return 1
  fi

  if ! printf '%s' "$doctor_json" | python3 -c '
import json, sys
data = json.load(sys.stdin)
out = data.get("output", data)
print("review-gate plugin: {} (ok={})".format(out.get("pluginID", "unknown"), out.get("ok")))
print("state dir: {} (writable={})".format(out.get("stateDir"), out.get("stateWritable")))
print("context cap: {} (models={}, over_limit={})".format(out.get("maxContextTokens"), out.get("modelsTotal"), out.get("modelsOverLimit")))
print("reviewer agent: {}, submit_review: {}, review_diff: {}, idle hook: {}".format(out.get("reviewerAgentPresent"), out.get("submitReviewToolPresent"), out.get("reviewDiffToolPresent"), out.get("idleHookRegistered")))
print("pinned python: {}".format(out.get("pythonPath") or "missing"))
print("pinned openspec: {}".format(out.get("openspecPath") or "missing"))
missing = out.get("missingAssets") or []
if missing:
    print("missing assets: " + ", ".join(missing))
sys.exit(0 if out.get("ok") else 1)
'; then
    failed=1
  fi

  local mcp_output
  if mcp_output=$(opencode mcp list 2>&1); then
    printf 'mcp servers:\n%s\n' "$mcp_output"
    local server
    for server in chrome-devtools host-browser; do
      if ! printf '%s\n' "$mcp_output" | grep -Eq "${server}[[:space:]]+connected"; then
        printf 'mcp server %s: not connected\n' "$server"
        failed=1
      fi
    done
  else
    printf 'mcp servers: failed to list (%s)\n' "$mcp_output"
    failed=1
  fi

  local models_output
  if models_output=$(opencode models 2>&1) && [[ -n "${models_output// }" ]]; then
    printf 'models: available\n'
  else
    printf 'models: none available\n'
    failed=1
  fi

  return "$failed"
}

run_review() {
  local change=""
  local model=""

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --model)
        if [[ $# -lt 2 ]]; then
          echo "Error: --model requires a value (<provider/model[#variant]>)" >&2
          return 2
        fi
        model=$2
        shift 2
        ;;
      *)
        if [[ -z "$change" ]]; then
          change=$1
        fi
        shift
        ;;
    esac
  done

  local payload
  payload=$(python3 -c '
import json, sys
data = {}
if sys.argv[1]:
    data["change"] = sys.argv[1]
if sys.argv[2]:
    data["model"] = sys.argv[2]
print(json.dumps(data))
' "$change" "$model")

  local response
  if ! response=$(call_rpc review "$payload"); then
    echo "Failed to reach review-gate plugin RPC." >&2
    return 1
  fi

  printf '%s' "$response" | python3 -c '
import json, sys
data = json.load(sys.stdin)
out = data.get("output", data)
if out.get("model"):
    print("Review model: " + str(out["model"]))
if out.get("report"):
    print(out["report"])
sys.exit(int(out.get("exitCode", 1)))
'
}

run_change_budget() {
  local change=${1:-}
  if [[ -z "$change" ]]; then
    echo "Usage: scripts/opencode-review.sh change-budget <change>" >&2
    return 2
  fi

  local payload
  payload=$(python3 -c 'import json, sys; print(json.dumps({"change": sys.argv[1]}))' "$change")

  local response
  if ! response=$(call_rpc change-budget "$payload"); then
    echo "Failed to reach review-gate plugin RPC." >&2
    return 1
  fi

  printf '%s' "$response" | python3 -c '
import json, sys
data = json.load(sys.stdin)
out = data.get("output", data)
print(out.get("report", ""))
sys.exit(0 if out.get("accepted") else 1)
'
}

action=${1:-}
shift || true

case "$action" in
  doctor)
    run_doctor "$@"
    ;;
  review)
    run_review "$@"
    ;;
  change-budget)
    run_change_budget "$@"
    ;;
  *)
    echo "Usage: scripts/opencode-review.sh <doctor|review|change-budget> [args...]" >&2
    exit 2
    ;;
esac
