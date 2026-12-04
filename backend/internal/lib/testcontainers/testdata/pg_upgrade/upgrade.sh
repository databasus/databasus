#!/bin/bash
set -euo pipefail

: "${POSTGRES_USER:?}"

old_data=/var/lib/postgresql/17/data
new_data=/var/lib/postgresql/18/data

/usr/lib/postgresql/17/bin/pg_ctl stop --wait --mode=fast --pgdata="$old_data"

# pg_upgrade requires matching checksum settings. PostgreSQL 17 initdb leaves checksums off by
# default, and PostgreSQL 18 turns them on unless told otherwise.
/usr/lib/postgresql/18/bin/initdb \
  --pgdata="$new_data" \
  --username="$POSTGRES_USER" \
  --pwfile=/tmp/postgres-password \
  --auth-local=trust \
  --auth-host=scram-sha-256 \
  --no-data-checksums

cd /var/lib/postgresql
if ! /usr/lib/postgresql/18/bin/pg_upgrade \
  --old-bindir=/usr/lib/postgresql/17/bin \
  --new-bindir=/usr/lib/postgresql/18/bin \
  --old-datadir="$old_data" \
  --new-datadir="$new_data" \
  --username="$POSTGRES_USER"; then
  find "$new_data/pg_upgrade_output.d" -name '*.log' -exec tail -n 50 {} + || true
  exit 1
fi

configure-cluster "$new_data"
/usr/lib/postgresql/18/bin/pg_ctl start --wait \
  --pgdata="$new_data" \
  --log=/var/lib/postgresql/18/server.log
