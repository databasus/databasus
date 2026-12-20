# Tasks

## 1. S3 deletion with restricted credentials

- [ ] 1.1 Reproduce #988 before the fix. Add B2_RESTRICTED to TestCloudObjectStorage and validate raw denials before redaction in the existing gateway tests. Extend TestDeleteLogicalBackup, TestLogicalBackupRetention and TestApplyInstanceBackupRetention with restricted reads.
- [ ] 1.2 Apply the shared rule to preflight and cleanup. Preserve the original lock request during cloud teardown. Verify 1.1 passes and TestObjectStorageGatewayRefusals observes no delete after denied inspection of a failed COMPLIANCE run. Extend TestCheckDeletion and TestDeleteFileRequiresProtectionEvidence for ordinary and explicitly protected writes, readable locks and invalid responses. Document the restore risk in docs/architecture.md and docs/glossary.md.
- [ ] 1.3 Require the additional passing child on both architectures. Update docs/testing.md for the required configuration. Verify isolation, invalid settings and exact selection with NeonSecretsTest, TestDecideObjectStorageRun and `mise run lint-workflows`.
