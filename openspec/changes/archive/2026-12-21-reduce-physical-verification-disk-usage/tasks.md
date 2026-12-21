# Tasks

## 1. Validate agent input

- [x] 1.1 Add the agent entry to the shared script. Reuse TAR extraction and the numbered backup walk. Compare the complete local checksum list with the server's once. Exercise truncation, missing or incomplete lists, damaged bytes, unsafe paths and links and unchanged manual inputs with `TestRecoveryScriptVerifiesBackups`. Run `shellcheck backend/internal/engines/postgresql/physical/recoveryscript/recovery_script.sh`.

## 2. Bound simultaneous copies and preserve recovery

- [x] 2.1 Verify and release each archive in order. Retain all verified, unpacked backup directories until native incremental assembly succeeds, then remove them before preparing WAL. Remove staged WAL after preparation. In `TestRecoveryScriptVerifiesBackups` check stage contents, codec failures, bad manifests and preservation of user files.
- [x] 2.2 Validate a lone FULL and rename it within the measured filesystem. Retain target guards, configuration cleanup and permissions. Compare recovery with and without later WAL in `TestRecoveryScriptVerifiesBackups`. Check that both the existing copy path and the new rename path reject a mismatched system identifier and an incremental supplied as a FULL before startup. Prove matching recovery outcomes and absence of a second copy before advertising support.
- [x] 2.3 Check the script with `shellcheck backend/internal/engines/postgresql/physical/recoveryscript/recovery_script.sh`, run `go -C backend build ./cmd/verification-agent` and verify manual recovery with `TestRestorePhysicalBackupChain` and `TestRestorePhysicalBackupOnHost` on PostgreSQL 17 and 19.
