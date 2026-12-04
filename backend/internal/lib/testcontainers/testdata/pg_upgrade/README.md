# PostgreSQL upgrade fixture

This fixture builds a local image that runs a PostgreSQL 17 cluster and can upgrade it in place
to PostgreSQL 18 with `pg_upgrade`. It publishes no images.

The base image is the pinned `postgres:18` selected through `internal/lib/testimages/images.json`.
The PostgreSQL 17 server comes from the PGDG repository that the base image already trusts.
That distribution package is not locked, so rebuilding the fixture does not promise identical
image bytes. Runtime test results must record the versions actually exercised.
