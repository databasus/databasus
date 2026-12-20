# Tasks

## 1. Remove console recovery checks

- [x] 1.1 Delete the console check and its wrappers, the journal matrix in `TestBinary` and the console case in `TestServerLifecycle`. Remove only console assertions and their setup from the Desktop and publisher journeys. Document operator responsibility in `docs/architecture.md`. Run `go -C backend test -count=1 -timeout 60m ./cmd/databasus -run '^TestDesktopProfile$/^(resumes_only_a_confirmed_recovery|isolates_the_default_and_explicit_profiles_across_restarts_and_console_commands|refuses_a_failed_profile_connection)$'` and `mise run backend:lint`.
