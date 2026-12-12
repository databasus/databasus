# Tasks

Apply after `simplify-recovery-locking`. Use the single-server recovery entry points and the existing journal format.

## 1. Filesystem operations

- [ ] 1.1 Implement private directory and file creation and safe reuse in `internal/lib/privatefiles`. Run `TestPrivateFileAccess` on Linux and NTFS. Check permissions at creation, ownership with an elevated Windows token, denial of access to a second account and refusal when private access cannot be established.
- [ ] 1.2 Implement same-directory replacement for first creation and overwrite. In `TestPrivateFileReplacement` stop the writer during a temporary write and just before and after replacement. Check exact destination bytes or absence, preservation on failure and successful retry on Linux and NTFS.
- [ ] 1.3 Use these primitives for recovery directories, staging, journal reads and replacement, and all recovery key copies. In the native NTFS replacement test keep a journal reader open through the production read path, replace the journal while it remains open and verify a fresh read returns the complete new bytes. Cover interrupted writes and private staging with the filesystem tests and `go -C backend test -count=1 ./internal/modules/instancebackups/internal/recovery` on Linux. Define the internal database by its contents in `docs/glossary.md` and scope its in-container placement in `docs/architecture.md` to Docker. Check both statements in the resulting documents.

## 2. Publication and restart

- [ ] 2.1 Once the command fixture builds, use `TestPortableRecovery` on Linux and NTFS to interrupt an accepted publication only after the database switch and before installing the staged key. Confirm the marker and original key, then restart and verify one completion, cleanup and a usable recovered credential. Check both configured inputs for collisions with the live key temporary location before removing or writing that file. Exercise key installation failure and the NTFS staging and temporary key cases in `tests.md` from that pending state. Only discard a private runtime-owned regular file with one hard link and no input conflict. For each unsafe entry, multiple hard links and each configured input collision, require a cause-specific diagnostic, no service and preservation of the entry and inputs. Keep the write interruption matrix in task 1.2.
- [ ] 2.2 On Linux run the existing interrupted `TestRecoveryCycle` and reuse its MinIO restore and row checks. On Windows start the real executable on an equivalent pending installation in `TestPortableServerRestart`. Verify normal tool discovery, validation and the saved webhook credential. Record the platform, filesystem, commands and results separately from the direct recovery tests.
