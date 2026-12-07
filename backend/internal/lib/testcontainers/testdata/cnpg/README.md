# CloudNativePG fixture dependencies

The k3s/CloudNativePG (CNPG) fixture applies the operator release manifest in
this directory. It publishes no images. The k3s, k3s system, CNPG operator and
CNPG PostgreSQL images are selected through
`internal/lib/testimages/images.json` and imported into k3s from the host's
Docker; k3s never pulls from a registry.

| Component | Version | Official publication evidence checked on 2026-12-07 |
| --- | --- | --- |
| CNPG release manifest | 1.30.2 | [GitHub release](https://github.com/cloudnative-pg/cloudnative-pg/releases/tag/v1.30.2), 2026-11-17 11:31:47 UTC; [`cnpg-1.30.2.yaml`](https://github.com/cloudnative-pg/cloudnative-pg/releases/download/v1.30.2/cnpg-1.30.2.yaml), SHA-256 `ea4cc355b394e10661d30c6b409cefb19029dd973bccb76b1ed8c789985bc68c` |
| CNPG operator image | 1.30.2 | Named by the release manifest above; index `sha256:f96f6be3d81ec93819b443c665c575c609342fca840df90d4d87dae314a5b913` |
| CNPG PostgreSQL 17 image | 17.12-202611201711-standard-trixie | [CNPG image catalog](https://github.com/cloudnative-pg/artifacts/blob/dff2f872e2/image-catalogs/catalog-standard-trixie.yaml), commit of 2026-11-20 17:29:55 UTC; index `sha256:48478b54981de2a4f38d20ed1ef85fc9b3e1f3920aa16ed37ca6d2e78b6defd1` |
| CNPG PostgreSQL 18 image | 18.7-202611201711-standard-trixie | The same catalog commit; index `sha256:5827829071060876c4029650c04183e4ee562da3ebb9e88c914d67c8dc8669d6` |
| k3s | v1.36.6+k3s1 | [GitHub release](https://github.com/k3s-io/k3s/releases/tag/v1.36.6%2Bk3s1), 2026-11-03 17:31:32 UTC; [Docker Hub tag](https://hub.docker.com/v2/repositories/rancher/k3s/tags/v1.36.6-k3s1), 2026-11-03 17:32:18 UTC |
| pause | 3.10.2 | [Docker Hub tag](https://hub.docker.com/v2/repositories/rancher/mirrored-pause/tags/3.10.2), 2026-07-09 18:04:44 UTC |
| CoreDNS | 1.14.7 | [Docker Hub tag](https://hub.docker.com/v2/repositories/rancher/mirrored-coredns-coredns/tags/1.14.7), 2026-08-20 00:00:56 UTC |
| local-path provisioner | v0.0.37 | [Docker Hub tag](https://hub.docker.com/v2/repositories/rancher/local-path-provisioner/tags/v0.0.37), 2026-08-05 03:06:19 UTC |
| busybox, the local-path provisioner's volume helper | 1.37.0 | [Docker Hub tag](https://hub.docker.com/v2/repositories/rancher/mirrored-library-busybox/tags/1.37.0), 2025-03-21 18:58:15 UTC |

The release's checksum file does not list the manifest, so its SHA-256 above was
computed from the downloaded asset. The k3s system image versions are the ones
the k3s release lists in its
[`k3s-images.txt`](https://github.com/k3s-io/k3s/releases/download/v1.36.6%2Bk3s1/k3s-images.txt);
the fixture disables Traefik, the service load balancer, metrics-server and the
Helm controller, so their images are not recorded.

CNPG 1.30 supports Kubernetes 1.34 to 1.36 according to its
[supported releases](https://github.com/cloudnative-pg/cloudnative-pg/blob/v1.30.2/docs/src/supported_releases.md).
The CNPG PostgreSQL images are built on Debian trixie, like the official
`postgres:17` (17.12) and `postgres:18` (18.7) images that boot recovered
clusters, so both use the same C library collations.

Every selected release was published at least fourteen complete days before the
check date. The fixture changes one line of the manifest when it applies it: the
operator's `imagePullPolicy: Always` becomes `IfNotPresent`, because k3s has no
registry to pull from and uses the imported image.
