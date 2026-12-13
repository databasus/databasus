# syntax=docker.io/docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# Databasus verification image: the official Postgres image plus a curated set of
# common extensions, so a dump's CREATE EXTENSION statements succeed when the
# agent restores a backup for verification. Built per PG major and published as
# databasus/verification-postgres:<major>.<minor>, the tag the agent restores
# into, and as :<major> and :<major>-v<Databasus version> for manual use.
#
ARG PG_MAJOR=16

FROM docker.io/library/postgres:12@sha256:2f2a8c2a7d10862e7fba2602e304523554f9df8244c632dafe2628ccb398fb5c AS postgres-12
FROM docker.io/library/postgres:13@sha256:4689940c683801b4ab839ab3b0a0a3555a5fe425371422310944e89eca7d8068 AS postgres-13
FROM docker.io/library/postgres:14@sha256:c0e9c0e9bac7e4c1834b698217a03ee5c708de30d313c84a506972de0e24b059 AS postgres-14
FROM docker.io/library/postgres:15@sha256:868b5ee219026c0f34c99d696d4494ccb3705cf1a18bed1e0b9de64d9c011ccd AS postgres-15
FROM docker.io/library/postgres:16@sha256:ce81150802644ddfac1db4da9e63be6f2a3818aa6ee98a7a28838aeea65dc37a AS postgres-16
FROM docker.io/library/postgres:17@sha256:97fb53376be3e4fb1a8a61421daa69dcc3bf2fa39bda3259f5245f9a455af1a9 AS postgres-17
FROM docker.io/library/postgres:18@sha256:64c8b0d31e4ab6ea665e8426ea406a94bf52de3c05b3a4a8bf713704eefa9328 AS postgres-18
FROM docker.io/library/postgres:19@sha256:4ea94de574c17f0372722806c949757050fbb1cd7648410fe45d6bba275cc00e AS postgres-19

FROM postgres-${PG_MAJOR}

# ARGs declared before FROM are not visible in the build stage, so redeclare it.
ARG PG_MAJOR
# The exact server version this image is published under, such as 18.7. The
# release reads it from the agent's pinned PostgreSQL versions.
ARG PG_SERVER_VERSION
ARG TARGETARCH
# VectorChord (vchord) is not in PGDG apt, so it comes from GitHub release packages
# checked against vectorchord.sha256. The original project has published nothing
# after 1.1.1 and never built for 19, so 15 and newer use the Pigsty fork, which
# Immich installs too. The fork does not build for 14, which keeps the original
# 1.1.1. A dump restores into its own VectorChord version or a newer one, so the
# image must not be older than what common sources run.
ARG VCHORD_VERSION_PG15_PLUS=1.5.0
ARG VCHORD_RELEASES_URL_PG15_PLUS=https://github.com/pgsty/vchord/releases/download
ARG VCHORD_VERSION_PG14=1.1.1
ARG VCHORD_RELEASES_URL_PG14=https://github.com/tensorchord/VectorChord/releases/download
COPY vectorchord.sha256 /opt/vectorchord.sha256

# Extensions whose CREATE EXTENSION works once the files are present, plus the
# Tier-2 monitoring extensions that additionally need shared_preload_libraries
# (set below). The official image already configures the apt.postgresql.org repo
# these packages come from. Every entry must be installable from PGDG apt for
# every major the image builds. The conditions below add the packages PGDG builds
# only for some majors: pg_uuidv7 from 13, DocumentDB for 15-18, and rum,
# mysql_fdw and tds_fdw up to 18, which PGDG has not built for 19 yet. A dump
# that uses an extension its major lacks here still fails to restore it. A
# missing package fails the build because the agent tolerates missing extensions
# at restore time and could otherwise verify an incomplete restore.
#
# Intentionally NOT bundled: topn (Citus), pg_hashids, anonymizer
# (postgresql_anonymizer) and pg_stat_monitor (Percona). PGDG apt does not
# package these. They need source builds or Percona's own repo. Add them via
# that route (not this list) if verification coverage for them is ever required.
ARG EXTENSION_PACKAGES="\
postgresql-${PG_MAJOR}-postgis-3 \
postgresql-${PG_MAJOR}-pgrouting \
postgresql-${PG_MAJOR}-h3 \
postgresql-${PG_MAJOR}-pgvector \
postgresql-${PG_MAJOR}-partman \
postgresql-${PG_MAJOR}-repack \
postgresql-${PG_MAJOR}-hypopg \
postgresql-${PG_MAJOR}-hll \
postgresql-${PG_MAJOR}-cron \
postgresql-${PG_MAJOR}-set-user \
postgresql-${PG_MAJOR}-pgaudit \
postgresql-${PG_MAJOR}-ip4r \
postgresql-${PG_MAJOR}-semver \
postgresql-${PG_MAJOR}-http \
postgresql-${PG_MAJOR}-pg-stat-kcache \
postgresql-${PG_MAJOR}-pg-qualstats \
postgresql-${PG_MAJOR}-pg-wait-sampling \
postgresql-plpython3-${PG_MAJOR} \
postgresql-plperl-${PG_MAJOR} \
postgresql-pltcl-${PG_MAJOR}"

# Tier-2 extensions refuse to CREATE unless their library is preloaded. This list
# must match the packages installed above: a name whose library is absent makes
# Postgres refuse to start. Appending to the initdb sample means every fresh
# PGDATA (the verification container is ephemeral) inherits it; the agent does not
# pass -c shared_preload_libraries, so this value stands at runtime.
ARG PRELOAD_LIBRARIES="pg_stat_statements,pg_cron,pg_stat_kcache,pg_qualstats,pg_wait_sampling,pgaudit,set_user"

# zstd decompresses the backups and WAL of a physical verification set, which the
# recovery script unpacks inside the container.
#
# The build installs packages as root, the base image's user. At runtime the agent
# starts the container as the postgres user, so nothing in it runs as root.
RUN set -eux; \
    version_specific_extension_packages=""; \
    version_specific_preload_libraries=""; \
    if [ "${PG_MAJOR}" -ge 13 ]; then \
        version_specific_extension_packages="postgresql-${PG_MAJOR}-pg-uuidv7"; \
    fi; \
    if [ "${PG_MAJOR}" -le 18 ]; then \
        version_specific_extension_packages="${version_specific_extension_packages} postgresql-${PG_MAJOR}-rum postgresql-${PG_MAJOR}-mysql-fdw postgresql-${PG_MAJOR}-tds-fdw"; \
    fi; \
    if [ "${PG_MAJOR}" -ge 15 ] && [ "${PG_MAJOR}" -le 18 ]; then \
        version_specific_extension_packages="${version_specific_extension_packages} postgresql-${PG_MAJOR}-documentdb"; \
        version_specific_preload_libraries=",pg_documentdb_core,pg_documentdb"; \
    fi; \
    apt-get update; \
    apt-get install -y --no-install-recommends \
        zstd ${EXTENSION_PACKAGES} ${version_specific_extension_packages}; \
    vchord_version=""; \
    if [ "${PG_MAJOR}" -eq 14 ]; then \
        vchord_version="${VCHORD_VERSION_PG14}"; \
        vchord_releases_url="${VCHORD_RELEASES_URL_PG14}"; \
    elif [ "${PG_MAJOR}" -ge 15 ] && [ "${PG_MAJOR}" -le 19 ]; then \
        vchord_version="${VCHORD_VERSION_PG15_PLUS}"; \
        vchord_releases_url="${VCHORD_RELEASES_URL_PG15_PLUS}"; \
    fi; \
    if [ -n "${vchord_version}" ]; then \
        apt-get install -y --no-install-recommends ca-certificates curl; \
        vchord_file="postgresql-${PG_MAJOR}-vchord_${vchord_version}-1_${TARGETARCH}.deb"; \
        curl --fail --location --silent --show-error \
            --output /tmp/vchord.deb \
            "${vchord_releases_url}/${vchord_version}/${vchord_file}"; \
        vchord_sha256="$(awk -v name="${vchord_file}" '$2 == name { print $1 }' /opt/vectorchord.sha256)"; \
        test "${#vchord_sha256}" -eq 64; \
        printf '%s  %s\n' "${vchord_sha256}" /tmp/vchord.deb | sha256sum --check --strict; \
        apt-get install -y --no-install-recommends /tmp/vchord.deb; \
        rm /tmp/vchord.deb; \
        version_specific_preload_libraries="${version_specific_preload_libraries},vchord"; \
    fi; \
    rm -rf /var/lib/apt/lists/*; \
    printf "shared_preload_libraries = '%s'\n" \
        "${PRELOAD_LIBRARIES}${version_specific_preload_libraries}" \
        >> "/usr/share/postgresql/${PG_MAJOR}/postgresql.conf.sample"

# The agent restores into the tag's exact server version, and installing the
# extensions above can upgrade the server past the base image. Refuse an image
# whose base or installed server is another version than the one it is
# published under.
RUN set -eu; \
    if [ -z "${PG_SERVER_VERSION:-}" ]; then \
        echo "PG_SERVER_VERSION is required" >&2; \
        exit 1; \
    fi; \
    base_version="${PG_VERSION%%-*}"; \
    installed_version="$(postgres --version | awk '{ print $3 }')"; \
    if [ "${base_version}" != "${PG_SERVER_VERSION}" ] || [ "${installed_version}" != "${PG_SERVER_VERSION}" ]; then \
        echo "verification image for PostgreSQL ${PG_SERVER_VERSION}: base image is ${base_version}, installed server is ${installed_version}" >&2; \
        exit 1; \
    fi
