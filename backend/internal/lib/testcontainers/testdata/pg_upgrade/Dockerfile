ARG POSTGRES_IMAGE
FROM ${POSTGRES_IMAGE}

# The base image limits the PGDG source to its own major version, so the source gains the 17 component.
RUN sed -i 's/ main 18$/ main 18 17/' /etc/apt/sources.list.d/pgdg.list \
 && grep -q ' main 18 17$' /etc/apt/sources.list.d/pgdg.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends postgresql-17 \
 && rm -rf /var/lib/apt/lists/*

COPY configure-cluster.sh /usr/local/bin/configure-cluster
COPY start.sh /usr/local/bin/start-postgres-17
COPY upgrade.sh /usr/local/bin/upgrade-to-postgres-18
RUN chmod 0755 /usr/local/bin/configure-cluster /usr/local/bin/start-postgres-17 /usr/local/bin/upgrade-to-postgres-18

# The tmpfs data volume needs ownership repair before the clusters exist; start.sh then drops to
# the postgres user with gosu.
# nosemgrep: dockerfile.security.missing-user-entrypoint.missing-user-entrypoint
ENTRYPOINT ["bash", "/usr/local/bin/start-postgres-17"]
