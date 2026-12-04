#!/bin/sh
set -eu

for user in owner member outsider; do
    mkdir -p "/home/$user/.ssh"
    cp /authorized_keys "/home/$user/.ssh/authorized_keys"
    chown -R "$user:$user" "/home/$user/.ssh"
    chmod 700 "/home/$user/.ssh"
    chmod 600 "/home/$user/.ssh/authorized_keys"
done

rm /authorized_keys
