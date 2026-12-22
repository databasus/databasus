#!/bin/sh
set -eu

if [ "${1:-}" = remove ] && [ -x /usr/share/databasus/stop-running.sh ]; then
    /usr/share/databasus/stop-running.sh
fi

profile=/etc/apparmor.d/databasus-desktop
source=/usr/share/databasus/apparmor

if [ "$(readlink "$profile")" != "$source" ]; then
    if [ -e "$profile" ] || [ -L "$profile" ]; then
        echo "Conflicting AppArmor policy at $profile" >&2
        [ "$1" != configure ] || exit 1
        exit 0
    fi

    [ "$1" = configure ] && [ -f /etc/apparmor.d/abi/4.0 ] || exit 0

    ln -sT "$source" "$profile"
fi

if [ "$1" = remove ]; then
    [ ! -e /sys/kernel/security/apparmor/profiles ] || apparmor_parser -R "$profile"
    rm "$profile"
elif [ "$1" = configure ] && [ -e /sys/kernel/security/apparmor/profiles ]; then
    apparmor_parser -r "$profile"
fi
