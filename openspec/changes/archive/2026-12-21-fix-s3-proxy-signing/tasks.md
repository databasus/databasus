# Tasks

## 1. Reproduce the signature rejection

- [x] 1.1 Add a local proxy to TestGarageObjectStorage. Verify the direct cycle succeeds and the proxied cycle fails. Confirm HTTP 403 Invalid signature for signed location and versioning reads through the local proxy and a temporary Quick Tunnel using a Go test overlay.
- [x] 1.2 Update TestBucketAddressing to require signed host and date and no outgoing or signed Accept-Encoding. Verify the regression on non-Google endpoints.

## 2. Fix S3 signing

- [x] 2.1 Omit Accept-Encoding for all endpoints. Run TestBucketAddressing, TestGCSSigning and TestGarageObjectStorage and verify direct and proxied file cycles complete.
- [x] 2.2 Repeat the same Go overlay checks through both routes, verify Garage returns 200, and remove temporary resources.
