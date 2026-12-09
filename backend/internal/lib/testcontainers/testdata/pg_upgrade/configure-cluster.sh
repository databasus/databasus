#!/bin/bash
# Mirrors the physical PostgreSQL source other tests start, so both majors serve the same settings.
set -euo pipefail

data_directory="$1"

cat >> "$data_directory/postgresql.conf" <<'CONF'
listen_addresses = '*'
port = 5432
fsync = off
full_page_writes = off
synchronous_commit = off
wal_level = logical
max_wal_senders = 10
max_replication_slots = 10
wal_keep_size = 512MB
summarize_wal = on
max_slot_wal_keep_size = 10GB
CONF

cat >> "$data_directory/pg_hba.conf" <<'HBA'
host all all all scram-sha-256
host replication all all scram-sha-256
HBA
