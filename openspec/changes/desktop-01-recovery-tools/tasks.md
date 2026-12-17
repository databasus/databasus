# Tasks

## 1. Ship pg_resetwal with the internal server

- [ ] 1.1 Add an extra physical backup program to the existing vendor archive fixture. Require successful refresh with the matching reset tool, no extra program and intact notices and checksums. In the offline fixture add a checksummed second pg_resetwal under licenses. Require exclusion or refusal preserving the last good bundle and legitimate server copy. Verify with the existing scripts/desktop/tests assembly scenarios.
- [ ] 1.2 Add only pg_resetwal from the pinned server sources for all targets. Update extraction, inventory, relocation and the upgrade guide. Run `python3 scripts/desktop_tools.py all --refresh`, `mise run verify-deps`, `mise run python:lint` and `GOPROXY=off python3 scripts/desktop_tools.py all --out temp/desktop-offline`. Compare manifests and run the native relocation checks in tests.md for Linux x64, Linux arm64 and Windows x64.
