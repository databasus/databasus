# ========= BUILD FRONTEND =========
FROM --platform=$BUILDPLATFORM docker.io/library/node:24.22.3-alpine@sha256:116b800c3754b440ee0aa3ed2f20f5bf3d99a554bfd9adeea09ea8017f6e85f5 AS frontend-build

WORKDIR /frontend

COPY tools/pnpm/package.json tools/pnpm/package-lock.json /opt/pnpm/
RUN npm --prefix /opt/pnpm ci --ignore-scripts --no-audit --no-fund \
    && node /opt/pnpm/node_modules/pnpm/install.js
ENV PATH="/opt/pnpm/node_modules/.bin:${PATH}"
COPY frontend/package.json frontend/pnpm-lock.yaml frontend/pnpm-workspace.yaml ./
RUN --mount=type=cache,target=/pnpm/store \
  pnpm install --frozen-lockfile --ignore-scripts --store-dir /pnpm/store
COPY frontend/ ./

# APP_VERSION changes with every commit and invalidates the build cache of every
# later instruction in its stage, so each stage declares it right before its use.
ARG APP_VERSION=dev
ENV VITE_APP_VERSION=$APP_VERSION
RUN pnpm build

# ========= BUILD BACKEND =========
# Backend build stage
FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27.5@sha256:69a66737734b5ce5a8fd0d5f4a6f2cfa052d4c5771d9617947b0603680551deb AS backend-build

# Set working directory
WORKDIR /app

# Create required directories for embedding
RUN mkdir -p /app/ui/build

# Copy frontend build output for embedding
COPY --from=frontend-build /frontend/dist /app/ui/build

# Copy the backend sources
COPY backend/ ./

RUN --mount=type=cache,target=/go/pkg/mod go mod tidy -diff

# Compile the backend
ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
RUN --mount=type=cache,target=/root/.cache/go-build \
  --mount=type=cache,target=/go/pkg/mod \
  CGO_ENABLED=0 \
  GOOS=$TARGETOS \
  GOARCH=$TARGETARCH \
  go build -mod=readonly -o /app/main ./cmd/databasus


# ========= BUILD VERIFICATION AGENT =========
FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27.5@sha256:69a66737734b5ce5a8fd0d5f4a6f2cfa052d4c5771d9617947b0603680551deb AS verification-agent-build

WORKDIR /app

COPY backend/ ./

RUN --mount=type=cache,target=/go/pkg/mod go mod tidy -diff

ARG APP_VERSION=dev

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -mod=readonly -ldflags "-X main.Version=${APP_VERSION}" \
    -o /verification-agent-binaries/databasus-verification-agent-linux-amd64 ./cmd/verification-agent

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
    go build -mod=readonly -ldflags "-X main.Version=${APP_VERSION}" \
    -o /verification-agent-binaries/databasus-verification-agent-linux-arm64 ./cmd/verification-agent


# ========= BUILD SQLITE READER =========
# Databasus delivers the SQLite reader over SSH to the server that holds a SQLite database, so the
# image carries a build for each architecture that server may have, whatever its own.
FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27.5@sha256:69a66737734b5ce5a8fd0d5f4a6f2cfa052d4c5771d9617947b0603680551deb AS sqlite-reader-build

WORKDIR /app

COPY backend/ ./

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -mod=readonly -trimpath -ldflags "-s -w" \
    -o /sqlite-reader-binaries/databasus-sqlite-reader-linux-amd64 ./cmd/sqlite-reader

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
    go build -mod=readonly -trimpath -ldflags "-s -w" \
    -o /sqlite-reader-binaries/databasus-sqlite-reader-linux-arm64 ./cmd/sqlite-reader


# ========= RUNTIME =========
# In this final image we ship only what the running app actually needs:
#   - Build-only tooling (compilers, codegen, key fetchers) stays in the earlier
#     stages above and never reaches here.
#   - Anything pulled in for a single build step is purged within the same layer.
#   - We keep this tight because every extra binary widens the attack surface and
#     adds another CVE to track.
FROM docker.io/library/debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e

# Set production mode for Docker containers
ENV DATABASUS_INSTALLATION=docker
ENV ENV_MODE=production

# ========= Install all apt packages in a single layer =========
# Base packages and PostgreSQL 17 share one RUN to minimise layer count
# and cache-export overhead.
#
#   - wget: build-only — fetches the repo signing keys, then purged at the end of
#     this RUN (see the "minimal attack surface" note on the runtime stage above).
#   - Repo keys: scoped signed-by keyrings, not the deprecated global apt-key trust
#     store, so a compromised repo key cannot vouch for any other repository.
#   - Codename: hardcoded "bookworm" (base image is pinned), so no lsb-release.
#   - Default cluster: the app runs its own cluster from /databasus-data/pgdata, so
#     the one the package creates at 17/main is never read. Dropped inside this RUN
#     so its data files never reach a layer; the server binaries under
#     /usr/lib/postgresql stay.
#   - Standalone sysusers/tmpfiles: postgresql-common accepts them in place of full
#     systemd, which would otherwise be pulled in and take GID 999 for systemd-journal
#     before the databasus user below can claim it.
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends \
      ca-certificates gosu \
      libncurses5 libncurses6 libmariadb3 libgnutls30 \
      wget; \
    wget -qO /usr/share/keyrings/pgdg.asc https://www.postgresql.org/media/keys/ACCC4CF8.asc; \
    echo "deb [signed-by=/usr/share/keyrings/pgdg.asc] http://apt.postgresql.org/pub/repos/apt bookworm-pgdg main" \
      > /etc/apt/sources.list.d/pgdg.list; \
    apt-get update; \
    apt-get install -y --no-install-recommends postgresql-17 \
      systemd-standalone-sysusers systemd-standalone-tmpfiles; \
    pg_dropcluster --stop 17 main; \
    apt-get purge -y --auto-remove wget; \
    rm -rf /var/lib/apt/lists/*

# ========= Pre-built DB client binaries (PG, MySQL, MariaDB, MongoDB) =========
# All client tools live under /app/assets/tools/<arch>/ — the backend resolves
# them at runtime via runtime.GOARCH. Use a bind mount so only the tree matching
# $TARGETARCH ends up in an image layer (the unused arch never materialises).
ARG TARGETARCH
RUN --mount=type=bind,source=assets/tools,target=/ctx/tools,readonly \
    mkdir -p /app/assets/tools && \
    if [ "$TARGETARCH" = "amd64" ]; then \
      cp -r /ctx/tools/x64 /app/assets/tools/x64; \
    elif [ "$TARGETARCH" = "arm64" ]; then \
      cp -r /ctx/tools/arm /app/assets/tools/arm; \
    fi && \
    chmod +x /app/assets/tools/*/postgresql/*/bin/* \
             /app/assets/tools/*/mysql/*/bin/* \
             /app/assets/tools/*/mariadb/*/bin/* \
             /app/assets/tools/*/mongodb/bin/*

RUN set -eux; \
    groupmod -g 999 postgres; \
    usermod -u 999 postgres; \
    groupmod -n databasus postgres; \
    usermod -l databasus -s /usr/sbin/nologin postgres; \
    chown -R databasus:databasus \
      /var/lib/postgresql /etc/postgresql /var/log/postgresql /run/postgresql; \
    mkdir -p /databasus-data; \
    chown databasus:databasus /databasus-data

WORKDIR /app

# Copy app binary
COPY --from=backend-build /app/main .
COPY --from=backend-build /app/api/openapi.yaml .

# Expose the binary as the `databasus` command on PATH (e.g. `databasus healthcheck`)
RUN ln -s /app/main /usr/local/bin/databasus

# Copy UI files
COPY --from=backend-build /app/ui/build ./ui/build

# Copy verification agent binaries (both architectures) — served by the backend
# at GET /api/v1/system/verification-agent?arch=amd64|arm64
RUN mkdir -p ./agent-binaries
COPY --from=verification-agent-build /verification-agent-binaries/* ./agent-binaries/

# The SQLite reader builds Databasus sends over SSH; internal/engines/sqlite names them
RUN mkdir -p ./sqlite-reader-binaries
COPY --from=sqlite-reader-build /sqlite-reader-binaries/* ./sqlite-reader-binaries/

# The image carries no .env file. Every setting comes from the operator (-e,
# compose, k8s) or from the default the backend defines in code, so nothing
# from a development environment can reach a running instance.

COPY --chmod=0755 docker/start.sh /app/start.sh

LABEL org.opencontainers.image.source="https://github.com/databasus/databasus"

ARG APP_VERSION=dev
LABEL org.opencontainers.image.version=$APP_VERSION
ENV APP_VERSION=$APP_VERSION

EXPOSE 4005

# Liveness probe: the runtime image ships no wget/curl, so the binary checks
# itself. Targets the dependency-free /system/version endpoint (not the deep
# /system/health) so a degraded-but-serving instance is never restarted.
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s --retries=3 \
  CMD ["databasus", "healthcheck"]

# Volume for PostgreSQL data
VOLUME ["/databasus-data"]

# start.sh starts as root to prepare the data volume, then re-executes itself as the databasus user through gosu.
# nosemgrep: dockerfile.security.missing-user-entrypoint.missing-user-entrypoint
ENTRYPOINT ["/app/start.sh"]
# nosemgrep: dockerfile.security.missing-user.missing-user
CMD []
