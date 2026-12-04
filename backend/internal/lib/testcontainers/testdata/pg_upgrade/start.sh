#!/bin/bash
set -euo pipefail

: "${POSTGRES_USER:?}" "${POSTGRES_PASSWORD:?}" "${POSTGRES_DB:?}"

chown postgres:postgres /var/lib/postgresql
printf '%s\n' "$POSTGRES_PASSWORD" > /tmp/postgres-password
chown postgres:postgres /tmp/postgres-password
chmod 0600 /tmp/postgres-password

gosu postgres /usr/lib/postgresql/17/bin/initdb \
  --pgdata=/var/lib/postgresql/17/data \
  --username="$POSTGRES_USER" \
  --pwfile=/tmp/postgres-password \
  --auth-local=trust \
  --auth-host=scram-sha-256
gosu postgres configure-cluster /var/lib/postgresql/17/data
gosu postgres /usr/lib/postgresql/17/bin/pg_ctl start --wait \
  --pgdata=/var/lib/postgresql/17/data \
  --log=/var/lib/postgresql/17/server.log
gosu postgres createdb --username="$POSTGRES_USER" "$POSTGRES_DB"

echo "databasus-pg-upgrade: PostgreSQL 17 is ready"
exec sleep infinity
