FROM docker.io/library/debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e
RUN apt-get update \
    && apt-get install -y --no-install-recommends nfs-kernel-server rpcbind \
    && rm -rf /var/lib/apt/lists/*
COPY exports /etc/exports
COPY --chmod=0755 start.sh /usr/local/bin/start-nfs
EXPOSE 2049
# Kernel NFS configuration requires a privileged root process for the fixture's lifetime.
# nosemgrep: dockerfile.security.missing-user-entrypoint.missing-user-entrypoint
ENTRYPOINT ["/usr/local/bin/start-nfs"]
