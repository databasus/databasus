FROM docker.io/library/debian:bookworm-slim@sha256:734a72b3d6142a71993b4bc580ca01d8ca687f77a2c422d96a961d3376b179bc
RUN apt-get update \
    && apt-get install -y --no-install-recommends nfs-kernel-server rpcbind \
    && rm -rf /var/lib/apt/lists/*
COPY exports /etc/exports
COPY --chmod=0755 start.sh /usr/local/bin/start-nfs
EXPOSE 2049
# Kernel NFS configuration requires a privileged root process for the fixture's lifetime.
# nosemgrep: dockerfile.security.missing-user-entrypoint.missing-user-entrypoint
ENTRYPOINT ["/usr/local/bin/start-nfs"]
