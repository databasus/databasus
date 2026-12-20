# Tasks

## 1. Document account recovery

- [x] 1.1 Document direct Go commands in `desktop/README.md`. Check the packaged paths, compare the flags with `./resources/databasus --help` and verify the connection error with a stopped disposable profile.

## Verification

Ubuntu x64 built all three packages. The Linux x64 binary ran all five commands against disposable profiles with PostgreSQL running, both with and without the HTTP server. The old password failed and the new one signed in. With PostgreSQL stopped, listing administrators returned exit code 1 and a connection refusal. Linux arm64 and Windows x64 were inspected only.
