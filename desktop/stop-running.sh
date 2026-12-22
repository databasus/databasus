#!/bin/sh
set -eu

list_installed() {
    mode=${1:-all}
    for proc in /proc/[0-9]*; do
        pid=${proc#/proc/}
        [ -d "$proc" ] && [ "$pid" != "$$" ] || continue
        exe=$(readlink "$proc/exe" 2>/dev/null || true)
        [ -n "$exe" ] || exe=$({ tr '\0' ' ' < "$proc/cmdline"; } 2>/dev/null || true)
        case "$mode:${exe%% *}" in
            all:/opt/databasus/*) printf '%s\n' "$pid" ;;
            main:/opt/databasus/databasus-desktop)
                cmdline=$({ tr '\0' ' ' < "$proc/cmdline"; } 2>/dev/null || true)
                case " $cmdline " in
                    *" --type="*) ;;
                    *) printf '%s\n' "$pid" ;;
                esac
                ;;
        esac
    done
}

stop_phase() {
    sig=$1 mode=$2 remaining=$3
    for pid in $(list_installed "$mode"); do
        kill "-$sig" "$pid" 2>/dev/null || true
    done
    while [ "$remaining" -gt 0 ] && [ -n "$(list_installed)" ]; do
        sleep 1
        remaining=$((remaining - 1))
    done
    [ -z "$(list_installed)" ]
}

if [ -n "$(list_installed)" ]; then
    stop_phase TERM main 10 || stop_phase TERM all 5 || stop_phase KILL all 5 || {
        echo "Databasus processes under /opt/databasus are still running" >&2
        exit 1
    }
fi
